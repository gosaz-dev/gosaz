package service

import (
	"context"
	"database/sql"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/gosaz-dev/gosaz/db"
	"github.com/gosaz-dev/gosaz/identity/backends"
	"github.com/gosaz-dev/gosaz/identity/config"
	"github.com/gosaz-dev/gosaz/identity/migrations"
	"github.com/gosaz-dev/gosaz/identity/models"
	"github.com/gosaz-dev/gosaz/identity/repository"
	"github.com/gosaz-dev/gosaz/identity/utils"
	"github.com/gosaz-dev/gosaz/internal/embeddedmigrate"
	_ "github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func openSQLiteIdentityDB(t *testing.T) *db.DB {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "identity.db")
	sqlDB, err := sql.Open("sqlite3", dbPath+"?_busy_timeout=5000&_foreign_keys=on")
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	testDB := &db.DB{DB: sqlDB, Driver: "sqlite3"}
	require.NoError(t, embeddedmigrate.Migrate(context.Background(), testDB, embeddedmigrate.Set{
		Name:  "identity",
		FS:    migrations.FS,
		Table: migrations.Table,
	}))
	t.Cleanup(func() { _ = testDB.Close() })
	return testDB
}

func newSQLiteAuthServiceWithConfig(t *testing.T, cfg *config.IdentityConfig, clock *time.Time) (AuthService, repository.UserRepository, repository.SessionRepository) {
	t.Helper()
	testDB := openSQLiteIdentityDB(t)
	userRepo := repository.NewUserRepository(testDB)
	sessionRepo := repository.NewSessionRepository(testDB)
	registry := backends.NewBackendRegistry()
	registry.Register(backends.NewPasswordBackend(userRepo))
	svc := NewAuthServiceWithConfig(userRepo, sessionRepo, registry, cfg)
	if clock != nil {
		svc.(*authService).now = func() time.Time { return *clock }
	}
	return svc, userRepo, sessionRepo
}

func createSecurityTestUser(t *testing.T, ctx context.Context, userRepo repository.UserRepository, username, password string, active bool) *models.User {
	t.Helper()
	hash, err := utils.HashPassword(password)
	require.NoError(t, err)
	u := &models.User{
		Username: username,
		Email:    username + "@example.com",
		Password: hash,
		IsActive: active,
	}
	require.NoError(t, userRepo.Create(ctx, u))
	return u
}

func TestAuthService_LockoutAndAutoUnlock(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)

	cfg := config.DefaultIdentityConfig()
	cfg.RateLimitConfig.Login = config.RateLimit{} // disable rate limit to isolate lockout
	cfg.LockoutConfig = config.LockoutConfig{
		MaxFailedAttempts: 3,
		LockoutDuration:   15 * time.Minute,
		PermanentLockout:  false,
		ResetWindow:       10 * time.Minute,
	}

	svc, userRepo, _ := newSQLiteAuthServiceWithConfig(t, cfg, &now)
	user := createSecurityTestUser(t, ctx, userRepo, "alice", "CorrectPass123!", true)

	// Three wrong passwords all return ErrInvalidCredentials (no user enumeration),
	// and the third locks the account in storage.
	for i := 1; i <= 3; i++ {
		_, err := svc.Authenticate(ctx, &AuthenticateRequest{UsernameOrEmail: "alice", Password: "wrong"})
		require.ErrorIs(t, err, ErrInvalidCredentials)
		stored, getErr := userRepo.GetByID(ctx, user.ID)
		require.NoError(t, getErr)
		assert.Equal(t, i, stored.FailedLoginAttempts)
		assert.Equal(t, i == 3, stored.IsLocked)
	}

	// Wrong password on locked account still returns ErrInvalidCredentials (no enumeration).
	now = now.Add(5 * time.Minute)
	_, err := svc.Authenticate(ctx, &AuthenticateRequest{UsernameOrEmail: "alice", Password: "still-wrong"})
	require.ErrorIs(t, err, ErrInvalidCredentials)

	// Right password on locked account returns ErrUserLocked.
	_, err = svc.Authenticate(ctx, &AuthenticateRequest{UsernameOrEmail: "alice", Password: "CorrectPass123!"})
	require.ErrorIs(t, err, ErrUserLocked)

	// After LockoutDuration elapses, the lock lifts and valid login succeeds.
	now = now.Add(11 * time.Minute)
	authed, err := svc.Authenticate(ctx, &AuthenticateRequest{UsernameOrEmail: "alice", Password: "CorrectPass123!"})
	require.NoError(t, err)
	assert.Equal(t, user.ID, authed.ID)
	assert.False(t, authed.IsLocked)
	assert.Zero(t, authed.FailedLoginAttempts)
}

func TestAuthService_PermanentLockoutDoesNotExpire(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)

	cfg := config.DefaultIdentityConfig()
	cfg.RateLimitConfig.Login = config.RateLimit{}
	cfg.LockoutConfig = config.LockoutConfig{
		MaxFailedAttempts: 2,
		LockoutDuration:   5 * time.Minute,
		PermanentLockout:  true,
		ResetWindow:       10 * time.Minute,
	}

	svc, userRepo, _ := newSQLiteAuthServiceWithConfig(t, cfg, &now)
	createSecurityTestUser(t, ctx, userRepo, "bob", "CorrectPass123!", true)

	for range 2 {
		_, err := svc.Authenticate(ctx, &AuthenticateRequest{UsernameOrEmail: "bob", Password: "bad"})
		require.ErrorIs(t, err, ErrInvalidCredentials)
	}

	// Hours later, permanent lockout stays enforced on valid password.
	now = now.Add(24 * time.Hour)
	_, err := svc.Authenticate(ctx, &AuthenticateRequest{UsernameOrEmail: "bob", Password: "CorrectPass123!"})
	require.ErrorIs(t, err, ErrUserLocked)
}

func TestAuthService_ResetWindowAndSuccessClearFailedAttempts(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)

	cfg := config.DefaultIdentityConfig()
	cfg.RateLimitConfig.Login = config.RateLimit{}
	cfg.LockoutConfig = config.LockoutConfig{
		MaxFailedAttempts: 3,
		LockoutDuration:   15 * time.Minute,
		ResetWindow:       5 * time.Minute,
	}

	svc, userRepo, _ := newSQLiteAuthServiceWithConfig(t, cfg, &now)
	user := createSecurityTestUser(t, ctx, userRepo, "carol", "CorrectPass123!", true)

	for range 2 {
		_, err := svc.Authenticate(ctx, &AuthenticateRequest{UsernameOrEmail: "carol", Password: "bad"})
		require.ErrorIs(t, err, ErrInvalidCredentials)
	}
	now = now.Add(6 * time.Minute)
	_, err := svc.Authenticate(ctx, &AuthenticateRequest{UsernameOrEmail: "carol", Password: "bad"})
	require.ErrorIs(t, err, ErrInvalidCredentials)
	stored, err := userRepo.GetByID(ctx, user.ID)
	require.NoError(t, err)
	assert.Equal(t, 1, stored.FailedLoginAttempts)
	assert.False(t, stored.IsLocked)

	// Successful login resets counter back to 0.
	_, err = svc.Authenticate(ctx, &AuthenticateRequest{UsernameOrEmail: "carol", Password: "CorrectPass123!"})
	require.NoError(t, err)
	stored, err = userRepo.GetByID(ctx, user.ID)
	require.NoError(t, err)
	assert.Zero(t, stored.FailedLoginAttempts)
	assert.Nil(t, stored.LastFailedLoginAt)
}

func TestAuthService_InactiveUserPreservesErrorWithoutIncrementingFailures(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)

	cfg := config.DefaultIdentityConfig()
	cfg.RateLimitConfig.Login = config.RateLimit{}
	cfg.LockoutConfig = config.LockoutConfig{MaxFailedAttempts: 2, LockoutDuration: time.Hour}

	svc, userRepo, _ := newSQLiteAuthServiceWithConfig(t, cfg, &now)
	user := createSecurityTestUser(t, ctx, userRepo, "inactive", "CorrectPass123!", false)

	_, err := svc.Authenticate(ctx, &AuthenticateRequest{UsernameOrEmail: "inactive", Password: "CorrectPass123!"})
	require.ErrorIs(t, err, ErrUserInactive)

	stored, err := userRepo.GetByID(ctx, user.ID)
	require.NoError(t, err)
	assert.Zero(t, stored.FailedLoginAttempts)
	assert.False(t, stored.IsLocked)
}

func TestAuthService_ConcurrentFailedLoginsLockAtomically(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)

	cfg := config.DefaultIdentityConfig()
	cfg.RateLimitConfig.Login = config.RateLimit{}
	cfg.LockoutConfig = config.LockoutConfig{
		MaxFailedAttempts: 4,
		LockoutDuration:   15 * time.Minute,
		ResetWindow:       15 * time.Minute,
	}

	svc, userRepo, _ := newSQLiteAuthServiceWithConfig(t, cfg, &now)
	user := createSecurityTestUser(t, ctx, userRepo, "raceuser", "CorrectPass123!", true)

	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := svc.Authenticate(ctx, &AuthenticateRequest{UsernameOrEmail: "raceuser", Password: "wrong"})
			assert.ErrorIs(t, err, ErrInvalidCredentials)
		}()
	}
	wg.Wait()

	stored, err := userRepo.GetByID(ctx, user.ID)
	require.NoError(t, err)
	assert.Equal(t, 4, stored.FailedLoginAttempts)
	assert.True(t, stored.IsLocked)
}

func TestAuthService_LoginRateLimitByCanonicalIPAndIdentifier(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)

	cfg := config.DefaultIdentityConfig()
	cfg.LockoutConfig = config.LockoutConfig{}
	cfg.RateLimitConfig.Login = config.RateLimit{
		Limit:  2,
		Window: 10 * time.Minute,
	}

	svc, userRepo, _ := newSQLiteAuthServiceWithConfig(t, cfg, &now)
	createSecurityTestUser(t, ctx, userRepo, "dave", "CorrectPass123!", true)
	createSecurityTestUser(t, ctx, userRepo, "erin", "CorrectPass123!", true)

	// IPv4 and IPv4-mapped IPv6 normalize to the same bucket.
	_, err := svc.Authenticate(ctx, &AuthenticateRequest{UsernameOrEmail: "dave", Password: "bad", IPAddress: "10.0.0.1:41000"})
	require.ErrorIs(t, err, ErrInvalidCredentials)
	_, err = svc.Authenticate(ctx, &AuthenticateRequest{UsernameOrEmail: "erin", Password: "bad", IPAddress: "[::ffff:10.0.0.1]:41001"})
	require.ErrorIs(t, err, ErrInvalidCredentials)

	// 3rd attempt from same canonical IP is rate-limited.
	_, err = svc.Authenticate(ctx, &AuthenticateRequest{UsernameOrEmail: "frank", Password: "bad", IPAddress: "10.0.0.1"})
	require.ErrorIs(t, err, ErrRateLimited)

	// Per-identifier bucket enforces limit across distinct IPs (case-insensitive).
	_, err = svc.Authenticate(ctx, &AuthenticateRequest{UsernameOrEmail: "dave", Password: "bad", IPAddress: "10.0.0.2:1234"})
	require.ErrorIs(t, err, ErrInvalidCredentials)
	_, err = svc.Authenticate(ctx, &AuthenticateRequest{UsernameOrEmail: "DAVE", Password: "CorrectPass123!", IPAddress: "10.0.0.3:1234"})
	require.ErrorIs(t, err, ErrRateLimited)

	// After window elapses, dave can log in again.
	now = now.Add(11 * time.Minute)
	authed, err := svc.Authenticate(ctx, &AuthenticateRequest{UsernameOrEmail: "dave", Password: "CorrectPass123!", IPAddress: "10.0.0.1:41003"})
	require.NoError(t, err)
	assert.Equal(t, "dave", authed.Username)
}

func TestAuthService_SessionTimeoutAndRememberMeDuration(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)

	cfg := config.DefaultIdentityConfig()
	cfg.SessionTimeout = 2 * time.Hour
	cfg.RememberMeDuration = 7 * 24 * time.Hour

	svc, userRepo, _ := newSQLiteAuthServiceWithConfig(t, cfg, &now)
	user := createSecurityTestUser(t, ctx, userRepo, "grace", "CorrectPass123!", true)

	stdSess, err := svc.CreateSession(ctx, user.ID, &CreateSessionRequest{RememberMe: false})
	require.NoError(t, err)
	require.NotNil(t, stdSess.ExpiresAt)
	assert.Equal(t, now.Add(2*time.Hour), *stdSess.ExpiresAt)

	remSess, err := svc.CreateSession(ctx, user.ID, &CreateSessionRequest{RememberMe: true})
	require.NoError(t, err)
	require.NotNil(t, remSess.ExpiresAt)
	assert.Equal(t, now.Add(7*24*time.Hour), *remSess.ExpiresAt)

	// Within SessionTimeout, standard session is valid.
	now = now.Add(1 * time.Hour)
	_, err = svc.GetSession(ctx, stdSess.SessionKey)
	require.NoError(t, err)

	// Past SessionTimeout, standard session expires and is deleted; remember-me stays valid.
	now = now.Add(2 * time.Hour)
	_, err = svc.GetSession(ctx, stdSess.SessionKey)
	require.ErrorContains(t, err, "session expired")

	_, err = svc.GetSession(ctx, remSess.SessionKey)
	require.NoError(t, err)
}
