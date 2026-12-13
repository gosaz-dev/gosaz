package project

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/gosaz-dev/gosaz/api"
	"github.com/gosaz-dev/gosaz/api/authentication"
	"github.com/gosaz-dev/gosaz/api/permissions"
	"github.com/gosaz-dev/gosaz/cli/core"
	"github.com/gosaz-dev/gosaz/cli/templates"
	"github.com/gosaz-dev/gosaz/identity"
	gosazhttp "github.com/gosaz-dev/gosaz/server"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/require"
)

func runAuthCommand(t *testing.T, custom bool) error {
	t.Helper()
	cmd := NewAuthCommand()
	cobraCmd := cmd.Definition()
	if custom {
		require.NoError(t, cobraCmd.Flags().Set("custom", "true"))
	}
	return cmd.Execute(&core.Context{Cmd: cobraCmd}, nil)
}

func TestAuthCommandDefault_WiresBuiltInIdentityAndUserAdminWithoutScaffoldingApp(t *testing.T) {
	projectPath := filepath.Join(t.TempDir(), "defaultauth")
	require.NoError(t, createProjectStructure(projectPath, "example.com/defaultauth", templates.TemplateSimple, "sqlite", false))

	origWD, err := os.Getwd()
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.Chdir(origWD) })
	require.NoError(t, os.Chdir(projectPath))

	require.NoError(t, runAuthCommand(t, false))

	// Default mode creates no app/auth directory.
	_, statErr := os.Stat(filepath.Join(projectPath, "app", "auth"))
	require.True(t, os.IsNotExist(statErr), "default saz auth must not scaffold app/auth")

	// config/config.yaml enables built-in identity migrations and leaves auth.user_model unset.
	cfg := viper.New()
	cfg.SetConfigFile(filepath.Join(projectPath, "config", "config.yaml"))
	require.NoError(t, cfg.ReadInConfig())
	require.True(t, cfg.GetBool("identity.enabled"))
	require.Empty(t, cfg.GetString("auth.user_model"))

	// cmd/server/main.go registers built-in UserAdmin, verifies user model, and wires staff login.
	mainBytes, err := os.ReadFile(filepath.Join(projectPath, "cmd", "server", "main.go"))
	require.NoError(t, err)
	mainContent := string(mainBytes)
	require.Contains(t, mainContent, "useradmin.Register[identitymodels.User]()")
	require.Contains(t, mainContent, "identity.CheckUserModel(settings.Auth.UserModel)")
	require.Contains(t, mainContent, "backends.NewStaffLoginAuthenticator(")
	require.Contains(t, mainContent, "backends.NewPasswordBackend(repository.NewUserRepository(database))")
	require.Contains(t, mainContent, "adminSite.SetLoginAuthenticator(")
	require.NotContains(t, mainContent, "identity.UseUserModel[")

	// Running default saz auth again is idempotent.
	require.NoError(t, runAuthCommand(t, false))
	mainBytesAgain, err := os.ReadFile(filepath.Join(projectPath, "cmd", "server", "main.go"))
	require.NoError(t, err)
	require.Equal(t, 1, strings.Count(string(mainBytesAgain), "useradmin.Register[identitymodels.User]()"))
}

func TestAuthCommandCustom_ScaffoldsExtendingUserGeneratesCodeAndWiresMain(t *testing.T) {
	projectPath := filepath.Join(t.TempDir(), "customauth")
	require.NoError(t, createProjectStructure(projectPath, "example.com/customauth", templates.TemplateSimple, "sqlite", false))

	origWD, err := os.Getwd()
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.Chdir(origWD) })
	require.NoError(t, os.Chdir(projectPath))

	require.NoError(t, runAuthCommand(t, true))

	// models.go uses the single Fields() + embedded UserGenerated style extending identity.User.
	modelsBytes, err := os.ReadFile(filepath.Join(projectPath, "app", "auth", "models.go"))
	require.NoError(t, err)
	models := string(modelsBytes)
	require.Contains(t, models, "type User struct")
	require.Contains(t, models, "UserGenerated")
	require.Contains(t, models, "Extends: schema.ExtendsIdentityUser")
	require.NotContains(t, models, "schema.BaseSchema")

	// gen.go is generated immediately by saz auth --custom so the project compiles right away.
	genBytes, err := os.ReadFile(filepath.Join(projectPath, "app", "auth", "gen.go"))
	require.NoError(t, err)
	require.Contains(t, string(genBytes), "type UserGenerated struct")
	require.Contains(t, string(genBytes), "identitymodels.User")
	require.Contains(t, string(genBytes), `var UserObjects = orm.MustNewManager[User]("users")`)

	// admin.go is real working code starting from useradmin.Config[User]().
	adminBytes, err := os.ReadFile(filepath.Join(projectPath, "app", "auth", "admin.go"))
	require.NoError(t, err)
	adminSrc := string(adminBytes)
	require.Contains(t, adminSrc, "useradmin.Config[User]()")
	require.Contains(t, adminSrc, "admin.Register(cfg)")
	require.NotContains(t, adminSrc, "// admin.Register")

	// config/config.yaml sets identity.enabled: true and auth.user_model: auth.User.
	cfg := viper.New()
	cfg.SetConfigFile(filepath.Join(projectPath, "config", "config.yaml"))
	require.NoError(t, cfg.ReadInConfig())
	require.True(t, cfg.GetBool("identity.enabled"))
	require.Equal(t, "auth.User", cfg.GetString("auth.user_model"))

	// cmd/server/main.go registers the custom user model, user admin, and staff login.
	mainBytes, err := os.ReadFile(filepath.Join(projectPath, "cmd", "server", "main.go"))
	require.NoError(t, err)
	mainContent := string(mainBytes)
	require.Contains(t, mainContent, `"example.com/customauth/app/auth"`)
	require.Contains(t, mainContent, "identity.UseUserModel[auth.User]()")
	require.Contains(t, mainContent, "identity.CheckUserModel(settings.Auth.UserModel)")
	require.Contains(t, mainContent, "auth.RegisterAdmin()")
	require.Contains(t, mainContent, "backends.NewStaffLoginAuthenticator(")
	require.NotContains(t, mainContent, "useradmin.Register[identitymodels.User]()")
}

func TestAuthCommandCustom_ReturnsErrorWhenAuthAppAlreadyExists(t *testing.T) {
	tmp := t.TempDir()
	origWD, err := os.Getwd()
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = os.Chdir(origWD)
	})

	require.NoError(t, os.WriteFile(filepath.Join(tmp, "go.mod"), []byte("module example.com/test\n\ngo 1.25.0\n"), 0644))
	require.NoError(t, os.MkdirAll(filepath.Join(tmp, "app", "auth"), 0755))
	require.NoError(t, os.Chdir(tmp))

	err = runAuthCommand(t, true)
	require.Error(t, err)
	require.Contains(t, err.Error(), "auth app already exists")
}

func TestAuthCommandCustom_UpgradesFromDefaultAuthWiring(t *testing.T) {
	projectPath := filepath.Join(t.TempDir(), "upgradeauth")
	require.NoError(t, createProjectStructure(projectPath, "example.com/upgradeauth", templates.TemplateSimple, "sqlite", false))

	origWD, err := os.Getwd()
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.Chdir(origWD) })
	require.NoError(t, os.Chdir(projectPath))

	require.NoError(t, runAuthCommand(t, false))
	require.NoError(t, runAuthCommand(t, true))

	mainBytes, err := os.ReadFile(filepath.Join(projectPath, "cmd", "server", "main.go"))
	require.NoError(t, err)
	mainContent := string(mainBytes)
	require.Contains(t, mainContent, "identity.UseUserModel[auth.User]()")
	require.Contains(t, mainContent, "auth.RegisterAdmin()")
	require.NotContains(t, mainContent, "useradmin.Register[identitymodels.User]()")
	require.Equal(t, 1, strings.Count(mainContent, "backends.NewStaffLoginAuthenticator("))
}

func TestAuthCommandDefault_FailsWhenCustomAuthAlreadyConfigured(t *testing.T) {
	projectPath := filepath.Join(t.TempDir(), "customfirst")
	require.NoError(t, createProjectStructure(projectPath, "example.com/customfirst", templates.TemplateSimple, "sqlite", false))

	origWD, err := os.Getwd()
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.Chdir(origWD) })
	require.NoError(t, os.Chdir(projectPath))

	require.NoError(t, runAuthCommand(t, true))
	err = runAuthCommand(t, false)
	require.Error(t, err)
	require.Contains(t, err.Error(), "custom")
}

// secureScaffoldUser mirrors a user model for standalone API security tests.
type secureScaffoldUser struct {
	ID          int64  `json:"id" db:"id"`
	Username    string `json:"username" db:"username"`
	Email       string `json:"email" db:"email"`
	Password    string `json:"password" db:"password"`
	IsActive    bool   `json:"is_active" db:"is_active"`
	IsStaff     bool   `json:"is_staff" db:"is_staff"`
	IsSuperuser bool   `json:"is_superuser" db:"is_superuser"`
}

type secureScaffoldUserSerializer struct {
	*api.BaseSerializer
}

func newSecureScaffoldUserSerializer() api.Serializer {
	return &secureScaffoldUserSerializer{BaseSerializer: api.NewBaseSerializer(make(map[string]interface{}))}
}

func (s *secureScaffoldUserSerializer) New() api.Serializer {
	return newSecureScaffoldUserSerializer()
}

func (s *secureScaffoldUserSerializer) Fields() []string {
	return []string{"id", "username", "email", "is_active", "date_joined"}
}

func (s *secureScaffoldUserSerializer) ReadOnlyFields() []string {
	return []string{"id", "is_staff", "is_superuser", "date_joined", "last_login"}
}

func (s *secureScaffoldUserSerializer) WriteOnlyFields() []string {
	return []string{"password"}
}

type secureScaffoldUserStore struct {
	items []*secureScaffoldUser
}

func (s *secureScaffoldUserStore) All(context.Context) ([]*secureScaffoldUser, error) {
	return s.items, nil
}

func (s *secureScaffoldUserStore) Count(context.Context) (int64, error) {
	return int64(len(s.items)), nil
}

func (s *secureScaffoldUserStore) Offset(int) *secureScaffoldUserStore { return s }
func (s *secureScaffoldUserStore) Limit(int) *secureScaffoldUserStore  { return s }

func (s *secureScaffoldUserStore) Get(_ context.Context, id int64) (*secureScaffoldUser, error) {
	for _, u := range s.items {
		if u.ID == id {
			return u, nil
		}
	}
	return nil, errors.New("not found")
}

func (s *secureScaffoldUserStore) Create(_ context.Context, model *secureScaffoldUser) error {
	model.ID = int64(len(s.items) + 1)
	s.items = append(s.items, model)
	return nil
}

func (s *secureScaffoldUserStore) Update(_ context.Context, _ *secureScaffoldUser) error { return nil }
func (s *secureScaffoldUserStore) Delete(_ context.Context, _ *secureScaffoldUser) error { return nil }

type secureScaffoldUserViewSet struct {
	*api.BaseViewSet
}

func (vs *secureScaffoldUserViewSet) Create(w http.ResponseWriter, r *http.Request) {
	if !securePrepareUserWrite(w, r) {
		return
	}
	vs.BaseViewSet.Create(w, r)
}

func securePrepareUserWrite(w http.ResponseWriter, r *http.Request) bool {
	if r.Body == nil {
		return true
	}
	body, err := io.ReadAll(r.Body)
	_ = r.Body.Close()
	if err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return false
	}
	if len(bytes.TrimSpace(body)) == 0 {
		r.Body = io.NopCloser(bytes.NewReader(body))
		return true
	}
	var data map[string]any
	if err := json.Unmarshal(body, &data); err != nil {
		r.Body = io.NopCloser(bytes.NewReader(body))
		r.ContentLength = int64(len(body))
		return true
	}
	delete(data, "is_staff")
	delete(data, "is_superuser")
	if raw, ok := data["password"]; ok {
		password, _ := raw.(string)
		if strings.TrimSpace(password) == "" {
			delete(data, "password")
		} else {
			hashed, err := identity.HashPassword(password)
			if err != nil {
				http.Error(w, "could not process password", http.StatusInternalServerError)
				return false
			}
			data["password"] = hashed
		}
	}
	rewritten, err := json.Marshal(data)
	if err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return false
	}
	r.Body = io.NopCloser(bytes.NewReader(rewritten))
	r.ContentLength = int64(len(rewritten))
	return true
}

var secureScaffoldSigningKey = []byte("test-signing-key-must-be-32-bytes!")

func newSecureScaffoldRouter(store *secureScaffoldUserStore) *gosazhttp.Router {
	viewset := api.NewBaseViewSet(
		newSecureScaffoldUserSerializer,
		store,
		&secureScaffoldUser{},
	)
	staff := &secureScaffoldUser{ID: 1, Username: "admin", IsActive: true, IsStaff: true}
	viewset.Authentication = []authentication.Authentication{
		authentication.NewJWTAuthentication(secureScaffoldSigningKey, func(authentication.JWTClaims) (interface{}, error) {
			return staff, nil
		}),
	}
	viewset.Permissions = []permissions.Permission{
		permissions.NewIsAuthenticated(),
		permissions.NewIsStaffUser(),
	}
	apiRouter := api.NewRouter("/api/v1")
	apiRouter.Register("users", &secureScaffoldUserViewSet{BaseViewSet: viewset})
	handler := gosazhttp.NewRouter()
	apiRouter.RegisterRoutes(handler)
	return handler
}

func secureScaffoldAuthHeader(t *testing.T) string {
	t.Helper()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"username": "admin",
		"exp":      time.Now().Add(time.Hour).Unix(),
	})
	signed, err := token.SignedString(secureScaffoldSigningKey)
	require.NoError(t, err)
	return "Bearer " + signed
}

func serveSecureScaffold(handler http.Handler, method, path, body, authHeader string) *httptest.ResponseRecorder {
	var req *http.Request
	if body != "" {
		req = httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
	} else {
		req = httptest.NewRequest(method, path, nil)
	}
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestGeneratedUsersAPIRejectsAnonymousList(t *testing.T) {
	store := &secureScaffoldUserStore{items: []*secureScaffoldUser{{ID: 1, Username: "admin", Password: "hashed", IsStaff: true}}}
	handler := newSecureScaffoldRouter(store)
	resp := serveSecureScaffold(handler, http.MethodGet, "/api/v1/users/", "", "")
	require.Equal(t, http.StatusUnauthorized, resp.Code)
	require.Equal(t, "Bearer", resp.Header().Get("WWW-Authenticate"))
}

func TestGeneratedUsersAPICreateUpdateDeleteRequireStaff(t *testing.T) {
	store := &secureScaffoldUserStore{}
	handler := newSecureScaffoldRouter(store)

	resp := serveSecureScaffold(handler, http.MethodPost, "/api/v1/users/", `{"username":"mallory","password":"pw","is_staff":true}`, "")
	require.Equal(t, http.StatusUnauthorized, resp.Code)
	require.Empty(t, store.items, "anonymous POST must not create a user")

	resp = serveSecureScaffold(handler, http.MethodPut, "/api/v1/users/1", `{"username":"x"}`, "")
	require.Equal(t, http.StatusUnauthorized, resp.Code)

	resp = serveSecureScaffold(handler, http.MethodDelete, "/api/v1/users/1", "", "")
	require.Equal(t, http.StatusUnauthorized, resp.Code)

	nonStaff := &secureScaffoldUser{ID: 2, Username: "user"}
	plain := api.NewBaseViewSet(newSecureScaffoldUserSerializer, store, &secureScaffoldUser{})
	plain.Authentication = []authentication.Authentication{
		authentication.NewJWTAuthentication(secureScaffoldSigningKey, func(authentication.JWTClaims) (interface{}, error) {
			return nonStaff, nil
		}),
	}
	plain.Permissions = []permissions.Permission{permissions.NewIsAuthenticated(), permissions.NewIsStaffUser()}
	apiRouter := api.NewRouter("/api/v1")
	apiRouter.Register("users", plain)
	nonStaffHandler := gosazhttp.NewRouter()
	apiRouter.RegisterRoutes(nonStaffHandler)
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"username": "user", "exp": time.Now().Add(time.Hour).Unix()})
	signed, err := token.SignedString(secureScaffoldSigningKey)
	require.NoError(t, err)
	resp = serveSecureScaffold(nonStaffHandler, http.MethodGet, "/api/v1/users/", "", "Bearer "+signed)
	require.Equal(t, http.StatusForbidden, resp.Code)
}

func TestGeneratedUsersAPIListNeverExposesPassword(t *testing.T) {
	store := &secureScaffoldUserStore{items: []*secureScaffoldUser{
		{ID: 1, Username: "admin", Password: "$2a$10$supersecrethashvalue00000000000000000000001", IsActive: true, IsStaff: true},
	}}
	handler := newSecureScaffoldRouter(store)
	resp := serveSecureScaffold(handler, http.MethodGet, "/api/v1/users/", "", secureScaffoldAuthHeader(t))
	require.Equal(t, http.StatusOK, resp.Code)
	body := resp.Body.String()
	require.Contains(t, body, "admin")
	require.NotContains(t, body, "supersecrethashvalue")
	require.NotContains(t, strings.ToLower(body), "password")
	require.NotContains(t, body, "is_staff")
	require.NotContains(t, body, "is_superuser")
}

func TestGeneratedUsersAPICreateHashesPasswordAndIgnoresPrivilegeFlags(t *testing.T) {
	store := &secureScaffoldUserStore{}
	handler := newSecureScaffoldRouter(store)
	resp := serveSecureScaffold(handler, http.MethodPost, "/api/v1/users/",
		`{"username":"newuser","email":"new@example.com","password":"plaintext-pw","is_staff":true,"is_superuser":true}`,
		secureScaffoldAuthHeader(t))
	require.Equal(t, http.StatusCreated, resp.Code)
	require.Len(t, store.items, 1)
	stored := store.items[0].Password
	require.NotEmpty(t, stored)
	require.NotEqual(t, "plaintext-pw", stored, "password must be stored as a hash, not plaintext")
	require.True(t, identity.CheckPasswordHash("plaintext-pw", stored))
	require.False(t, store.items[0].IsStaff, "is_staff must not be settable through the public endpoint")
	require.False(t, store.items[0].IsSuperuser, "is_superuser must not be settable through the public endpoint")
	require.NotContains(t, strings.ToLower(resp.Body.String()), "password")
}
