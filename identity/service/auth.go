package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/gosaz-dev/gosaz/identity/backends"
	"github.com/gosaz-dev/gosaz/identity/config"
	"github.com/gosaz-dev/gosaz/identity/models"
	"github.com/gosaz-dev/gosaz/identity/repository"
)

var (
	ErrInvalidCredentials = fmt.Errorf("invalid credentials")
	ErrRateLimited        = fmt.Errorf("too many login attempts")
)

// RateLimitError wraps ErrRateLimited with the duration until the rate-limit window resets.
type RateLimitError struct {
	RetryAfter time.Duration
}

// Error returns the rate-limit message.
func (e *RateLimitError) Error() string {
	return ErrRateLimited.Error()
}

// Unwrap returns ErrRateLimited so errors.Is(err, ErrRateLimited) matches.
func (e *RateLimitError) Unwrap() error {
	return ErrRateLimited
}

// authService implements AuthService interface
type authService struct {
	userRepo                 repository.UserRepository
	sessionRepo              repository.SessionRepository
	backendRegistry          backends.BackendRegistry
	requireEmailVerification bool
	lockout                  config.LockoutConfig
	loginLimiter             *slidingWindowLimiter
	sessionTimeout           time.Duration
	rememberMeDuration       time.Duration
	now                      func() time.Time
}

// AuthServiceOption configures an AuthService instance.
type AuthServiceOption func(*authService)

// WithEmailVerificationRequired configures whether email verification is required for authentication.
func WithEmailVerificationRequired(required bool) AuthServiceOption {
	return func(s *authService) {
		s.requireEmailVerification = required
	}
}

// WithLockoutConfig configures failed-login account lockout enforcement.
func WithLockoutConfig(cfg config.LockoutConfig) AuthServiceOption {
	return func(s *authService) {
		s.lockout = cfg
	}
}

// WithLoginRateLimit configures per-IP and per-identifier login rate limiting.
func WithLoginRateLimit(limit config.RateLimit) AuthServiceOption {
	return func(s *authService) {
		s.loginLimiter = newSlidingWindowLimiter(limit.Limit, limit.Window)
	}
}

// WithSessionTimeouts configures default session and remember-me durations.
func WithSessionTimeouts(sessionTimeout, rememberMeDuration time.Duration) AuthServiceOption {
	return func(s *authService) {
		s.sessionTimeout = sessionTimeout
		s.rememberMeDuration = rememberMeDuration
	}
}

// NewAuthService creates a new authentication service
func NewAuthService(
	userRepo repository.UserRepository,
	sessionRepo repository.SessionRepository,
	backendRegistry backends.BackendRegistry,
	opts ...AuthServiceOption,
) AuthService {
	svc := &authService{
		userRepo:        userRepo,
		sessionRepo:     sessionRepo,
		backendRegistry: backendRegistry,
		now:             time.Now,
	}
	for _, opt := range opts {
		opt(svc)
	}
	return svc
}

// NewAuthServiceWithConfig creates a new authentication service with identity configuration.
func NewAuthServiceWithConfig(
	userRepo repository.UserRepository,
	sessionRepo repository.SessionRepository,
	backendRegistry backends.BackendRegistry,
	cfg *config.IdentityConfig,
) AuthService {
	var opts []AuthServiceOption
	if cfg != nil {
		if cfg.EmailVerificationRequired {
			opts = append(opts, WithEmailVerificationRequired(true))
		}
		opts = append(opts,
			WithLockoutConfig(cfg.LockoutConfig),
			WithLoginRateLimit(cfg.RateLimitConfig.Login),
			WithSessionTimeouts(cfg.SessionTimeout, cfg.RememberMeDuration),
		)
	}
	return NewAuthService(userRepo, sessionRepo, backendRegistry, opts...)
}

func (s *authService) currentTime() time.Time {
	if s.now != nil {
		return s.now()
	}
	return time.Now()
}

// Authenticate authenticates a user with credentials using the backend registry
func (s *authService) Authenticate(ctx context.Context, req *AuthenticateRequest) (*models.User, error) {
	now := s.currentTime()

	// Enforce login rate limit before touching password hashing or account state.
	if s.loginLimiter != nil {
		var keys []string
		if ip := normalizeClientIP(req.IPAddress); ip != "" {
			keys = append(keys, "ip:"+ip)
		}
		if id := strings.ToLower(strings.TrimSpace(req.UsernameOrEmail)); id != "" {
			keys = append(keys, "user:"+id)
		}
		if allowed, retryAfter := s.loginLimiter.AllowWithRetry(now, keys...); !allowed {
			return nil, &RateLimitError{RetryAfter: retryAfter}
		}
	}

	// Lift expired temporary lockouts before credential verification.
	// Active lockouts are intentionally NOT returned before password verification
	// so wrong passwords always run bcrypt and return ErrInvalidCredentials
	// (preventing username enumeration and timing leaks).
	candidate := s.lookupUserByIdentifier(ctx, req.UsernameOrEmail)
	if candidate != nil && candidate.IsLocked && s.shouldAutoUnlock(candidate, now) {
		if err := s.unlockUser(ctx, candidate); err != nil {
			return nil, fmt.Errorf("failed to unlock expired account lock: %w", err)
		}
	}

	// Build credentials map - password backend checks for "username" or "email" key
	// It will determine if the value is an email or username internally
	credentials := map[string]string{
		"username": req.UsernameOrEmail, // Backend will check if it's email or username
		"password": req.Password,
	}

	// Try authentication with backend registry
	user, err := s.backendRegistry.Authenticate(ctx, credentials)
	if err != nil {
		if errors.Is(err, models.ErrUserLocked) {
			return nil, ErrUserLocked
		}
		if errors.Is(err, models.ErrUserInactive) {
			return nil, ErrUserInactive
		}
		if candidate != nil && s.lockout.MaxFailedAttempts > 0 {
			if recErr := s.recordFailedLogin(ctx, candidate, now); recErr != nil {
				return nil, fmt.Errorf("failed to record login attempt: %w", recErr)
			}
		}
		return nil, ErrInvalidCredentials
	}

	if user == nil {
		if candidate != nil && s.lockout.MaxFailedAttempts > 0 {
			if recErr := s.recordFailedLogin(ctx, candidate, now); recErr != nil {
				return nil, fmt.Errorf("failed to record login attempt: %w", recErr)
			}
		}
		return nil, ErrInvalidCredentials
	}

	if err := user.AccountStateError(); err != nil {
		return nil, err
	}

	if s.requireEmailVerification && !user.EmailVerified {
		return nil, ErrEmailNotVerified
	}

	// Update last login and clear any prior failed login counters.
	if err := s.recordSuccessfulLogin(ctx, user, now); err != nil {
		return nil, fmt.Errorf("failed to update last login: %w", err)
	}

	return user, nil
}

func (s *authService) lookupUserByIdentifier(ctx context.Context, identifier string) *models.User {
	if s.userRepo == nil {
		return nil
	}
	id := strings.TrimSpace(identifier)
	if id == "" {
		return nil
	}
	if strings.Contains(id, "@") {
		if user, err := s.userRepo.GetByEmail(ctx, id); err == nil && user != nil {
			return user
		}
		if user, err := s.userRepo.GetByUsername(ctx, id); err == nil && user != nil {
			return user
		}
		return nil
	}
	if user, err := s.userRepo.GetByUsername(ctx, id); err == nil && user != nil {
		return user
	}
	if user, err := s.userRepo.GetByEmail(ctx, id); err == nil && user != nil {
		return user
	}
	return nil
}

func (s *authService) shouldAutoUnlock(user *models.User, now time.Time) bool {
	if user == nil || !user.IsLocked {
		return false
	}
	if s.lockout.PermanentLockout || s.lockout.LockoutDuration <= 0 || user.LockedAt == nil {
		return false
	}
	return !now.Before(user.LockedAt.Add(s.lockout.LockoutDuration))
}

func (s *authService) unlockUser(ctx context.Context, user *models.User) error {
	if mutations, ok := s.userRepo.(repository.UserMutations); ok {
		if err := mutations.UpdateFields(ctx, user.ID, map[string]any{
			"is_locked":             false,
			"locked_at":             nil,
			"locked_reason":         "",
			"failed_login_attempts": 0,
			"last_failed_login_at":  nil,
		}); err != nil {
			return err
		}
	} else {
		user.IsLocked = false
		user.LockedAt = nil
		user.LockedReason = ""
		user.FailedLoginAttempts = 0
		user.LastFailedLoginAt = nil
		if err := s.userRepo.Update(ctx, user); err != nil {
			return err
		}
	}
	user.IsLocked = false
	user.LockedAt = nil
	user.LockedReason = ""
	user.FailedLoginAttempts = 0
	user.LastFailedLoginAt = nil
	return nil
}

func (s *authService) recordFailedLogin(ctx context.Context, user *models.User, now time.Time) error {
	if atomicLockout, ok := s.userRepo.(repository.UserLockoutMutations); ok {
		return atomicLockout.RecordFailedLogin(ctx, user.ID, now, s.lockout.ResetWindow, s.lockout.MaxFailedAttempts)
	}

	attempts := user.FailedLoginAttempts + 1
	if s.lockout.ResetWindow > 0 && user.LastFailedLoginAt != nil && now.Sub(*user.LastFailedLoginAt) > s.lockout.ResetWindow {
		attempts = 1
	}
	shouldLock := attempts >= s.lockout.MaxFailedAttempts

	fields := map[string]any{
		"failed_login_attempts": attempts,
		"last_failed_login_at":  now,
	}
	if shouldLock {
		fields["is_locked"] = true
		fields["locked_at"] = now
		fields["locked_reason"] = "too many failed login attempts"
	}

	if mutations, ok := s.userRepo.(repository.UserMutations); ok {
		if err := mutations.UpdateFields(ctx, user.ID, fields); err != nil {
			return err
		}
	} else {
		user.FailedLoginAttempts = attempts
		user.LastFailedLoginAt = &now
		if shouldLock {
			user.IsLocked = true
			user.LockedAt = &now
			user.LockedReason = "too many failed login attempts"
		}
		if err := s.userRepo.Update(ctx, user); err != nil {
			return err
		}
	}

	user.FailedLoginAttempts = attempts
	user.LastFailedLoginAt = &now
	if shouldLock {
		user.IsLocked = true
		user.LockedAt = &now
		user.LockedReason = "too many failed login attempts"
	}
	return nil
}

func (s *authService) recordSuccessfulLogin(ctx context.Context, user *models.User, now time.Time) error {
	needsReset := user.FailedLoginAttempts > 0 || user.LastFailedLoginAt != nil
	if mutations, ok := s.userRepo.(repository.UserMutations); ok {
		if needsReset {
			if err := mutations.UpdateFields(ctx, user.ID, map[string]any{
				"last_login":            now,
				"failed_login_attempts": 0,
				"last_failed_login_at":  nil,
			}); err != nil {
				return err
			}
		} else {
			if err := mutations.SetLastLogin(ctx, user.ID, now); err != nil {
				return err
			}
		}
	} else {
		user.LastLogin = &now
		user.FailedLoginAttempts = 0
		user.LastFailedLoginAt = nil
		if err := s.userRepo.Update(ctx, user); err != nil {
			return err
		}
	}
	user.LastLogin = &now
	user.FailedLoginAttempts = 0
	user.LastFailedLoginAt = nil
	return nil
}

// Logout logs out a user
func (s *authService) Logout(ctx context.Context, sessionKey string) error {
	return s.sessionRepo.Delete(ctx, sessionKey)
}

// LogoutAll logs out a user from all devices
func (s *authService) LogoutAll(ctx context.Context, userID int64) error {
	return s.sessionRepo.DeleteByUserID(ctx, userID)
}

// CreateSession creates a new session for a user
func (s *authService) CreateSession(ctx context.Context, userID int64, req *CreateSessionRequest) (*models.UserSession, error) {
	// Generate session key
	sessionKey, err := generateSessionKey()
	if err != nil {
		return nil, fmt.Errorf("failed to generate session key: %w", err)
	}

	now := s.currentTime()

	// Calculate expiration using configured RememberMeDuration / SessionTimeout.
	var expiresAt *time.Time
	if req.RememberMe {
		dur := s.rememberMeDuration
		if dur <= 0 {
			dur = 30 * 24 * time.Hour // 30 days
		}
		exp := now.Add(dur)
		expiresAt = &exp
	} else if s.sessionTimeout > 0 {
		exp := now.Add(s.sessionTimeout)
		expiresAt = &exp
	}

	// Create session
	session := &models.UserSession{
		UserID:       userID,
		SessionKey:   sessionKey,
		IPAddress:    req.IPAddress,
		UserAgent:    req.UserAgent,
		LastActivity: now,
		CreatedAt:    now,
		ExpiresAt:    expiresAt,
		IsRememberMe: req.RememberMe,
	}

	if err := s.sessionRepo.Create(ctx, session); err != nil {
		return nil, fmt.Errorf("failed to create session: %w", err)
	}

	return session, nil
}

// GetSession retrieves a session by key
func (s *authService) GetSession(ctx context.Context, key string) (*models.UserSession, error) {
	session, err := s.sessionRepo.GetByKey(ctx, key)
	if err != nil {
		return nil, fmt.Errorf("session not found: %w", err)
	}

	now := s.currentTime()
	expired := (session.ExpiresAt != nil && now.After(*session.ExpiresAt)) ||
		(!session.IsRememberMe && s.sessionTimeout > 0 && !session.LastActivity.IsZero() && now.Sub(session.LastActivity) > s.sessionTimeout)
	if expired {
		// Delete expired session
		if err := s.sessionRepo.Delete(ctx, key); err != nil {
			return nil, fmt.Errorf("failed to delete expired session: %w", err)
		}
		return nil, fmt.Errorf("session expired")
	}
	user, err := s.userRepo.GetByID(ctx, session.UserID)
	if err != nil {
		return nil, fmt.Errorf("session user not found: %w", err)
	}
	if err := user.AccountStateError(); err != nil {
		return nil, err
	}

	return session, nil
}

// ListSessions lists all sessions for a user
func (s *authService) ListSessions(ctx context.Context, userID int64) ([]*models.UserSession, error) {
	return s.sessionRepo.GetByUserID(ctx, userID)
}

// RefreshSession refreshes a session
func (s *authService) RefreshSession(ctx context.Context, key string) (*models.UserSession, error) {
	session, err := s.GetSession(ctx, key)
	if err != nil {
		return nil, err
	}

	activity, ok := s.sessionRepo.(repository.SessionActivityRepository)
	// Update last activity without writing a possibly stale expiry.
	session.LastActivity = s.currentTime()
	var updateErr error
	if ok {
		updateErr = activity.TouchLastActivity(ctx, key, session.LastActivity)
	} else {
		updateErr = s.sessionRepo.Update(ctx, session)
	}
	if err := updateErr; err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	return session, nil
}

// generateSessionKey generates a secure random session key
func generateSessionKey() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}
