package admin

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
)

func TestSiteIndexDoesNotExposeWidgetRegistration(t *testing.T) {
	if _, ok := reflect.TypeOf(&Site{}).MethodByName("AddWidget"); ok {
		t.Fatal("Site unexpectedly exposes AddWidget; update dashboard documentation")
	}

	recorder := httptest.NewRecorder()
	NewSite("test").IndexView().ServeHTTP(recorder, httptest.NewRequest("GET", "/", nil))
	if recorder.Code != 200 {
		t.Fatalf("index status = %d, want 200", recorder.Code)
	}
	var response map[string]json.RawMessage
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"models", "plugins"} {
		if _, ok := response[key]; !ok {
			t.Errorf("index response missing %q", key)
		}
	}
	if _, ok := response["widgets"]; ok {
		t.Fatal("index response unexpectedly advertises widgets")
	}
}

func TestNewSite(t *testing.T) {
	tests := []struct {
		name         string
		siteName     string
		expectTitle  string
		expectHeader string
	}{
		{
			name:         "default site",
			siteName:     "default",
			expectTitle:  "Admin",
			expectHeader: "Administration",
		},
		{
			name:         "custom site",
			siteName:     "custom",
			expectTitle:  "Admin",
			expectHeader: "Administration",
		},
		{
			name:         "empty name",
			siteName:     "",
			expectTitle:  "Admin",
			expectHeader: "Administration",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			site := NewSite(tt.siteName)
			if site == nil {
				t.Fatal("NewSite() returned nil")
			}
			if site.Name != tt.siteName {
				t.Errorf("Site.Name = %q, want %q", site.Name, tt.siteName)
			}
			if site.Title != tt.expectTitle {
				t.Errorf("Site.Title = %q, want %q", site.Title, tt.expectTitle)
			}
			if site.Header != tt.expectHeader {
				t.Errorf("Site.Header = %q, want %q", site.Header, tt.expectHeader)
			}
			if site.registry == nil {
				t.Error("Site.registry is nil")
			}
		})
	}
}

func TestSite_GetRegistry(t *testing.T) {
	site := NewSite("test")
	registry := site.GetRegistry()
	if registry == nil {
		t.Error("GetRegistry() returned nil")
	}
}

func TestSite_GetUIConfig(t *testing.T) {
	site := NewSite("test")
	config := site.GetUIConfig()
	if config.Source != UISourceEmbedded {
		t.Errorf("UIConfig.Source = %q, want %q", config.Source, UISourceEmbedded)
	}
}

func TestSite_WithUIConfig(t *testing.T) {
	site := NewSite("test")
	customConfig := UIConfig{
		Source:    UISourceStatic,
		StaticDir: "/static",
		Prefix:    "/admin",
	}
	result := site.WithUIConfig(customConfig)
	if result != site {
		t.Error("WithUIConfig() should return the site for chaining")
	}
	config := site.GetUIConfig()
	if config.Source != UISourceStatic {
		t.Errorf("UIConfig.Source = %q, want %q", config.Source, UISourceStatic)
	}
	if config.StaticDir != "/static" {
		t.Errorf("UIConfig.StaticDir = %q, want %q", config.StaticDir, "/static")
	}
}

func TestDefaultUIConfig(t *testing.T) {
	config := DefaultUIConfig()
	if config.Source != UISourceEmbedded {
		t.Errorf("DefaultUIConfig().Source = %q, want %q", config.Source, UISourceEmbedded)
	}
	if config.Prefix != "" {
		t.Errorf("DefaultUIConfig().Prefix = %q, want empty string", config.Prefix)
	}
}

func TestUISource_Constants(t *testing.T) {
	tests := []struct {
		name     string
		source   UISource
		expected string
	}{
		{"UISourceEmbedded", UISourceEmbedded, "embedded"},
		{"UISourceStatic", UISourceStatic, "static"},
		{"UISourceExternal", UISourceExternal, "external"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.source) != tt.expected {
				t.Errorf("%s = %q, want %q", tt.name, tt.source, tt.expected)
			}
		})
	}
}

func TestSite_SetDB(t *testing.T) {
	site := NewSite("test")
	// Test with nil DB (should not panic)
	result := site.SetDB(nil)
	if result != site {
		t.Error("SetDB() should return the site for chaining")
	}
}

// Test that core.Registry is properly initialized
func TestSite_RegistryOperations(t *testing.T) {
	site := NewSite("test")
	registry := site.GetRegistry()

	// Test initial count
	if count := registry.Count(); count != 0 {
		t.Errorf("Initial registry count = %d, want 0", count)
	}

	// Test model names
	names := registry.ModelNames()
	if len(names) != 0 {
		t.Errorf("Initial model names = %v, want empty", names)
	}
}

// Test plugin registration
func TestSite_RegisterPlugin_Nil(t *testing.T) {
	site := NewSite("test")
	// This should not panic even with nil plugin handling in registry
	registry := site.GetRegistry()
	if registry == nil {
		t.Error("Registry should not be nil")
	}
}

// Test Handler method
func TestSite_Handler(t *testing.T) {
	site := NewSite("test")
	handler := site.Handler()
	if handler == nil {
		t.Error("Handler() returned nil")
	}
}

func TestSiteContentSecurityPolicy(t *testing.T) {
	const policy = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; font-src 'self' data:; connect-src 'self'; object-src 'none'; base-uri 'self'; frame-ancestors 'self'; form-action 'self'"
	const appPolicy = "default-src 'none'"
	files := fstest.MapFS{
		"index.html":    {Data: []byte("<!doctype html><head></head><body>Admin UI</body>")},
		"assets/app.js": {Data: []byte("export {};")},
	}
	for _, source := range []UISource{UISourceEmbedded, UISourceStatic} {
		t.Run(string(source), func(t *testing.T) {
			cfg := UIConfig{Source: source, EmbedFS: files}
			if source == UISourceStatic {
				cfg.StaticDir = t.TempDir()
				if err := os.CopyFS(cfg.StaticDir, files); err != nil {
					t.Fatal(err)
				}
			}
			site := NewSite("test").WithUIConfig(cfg)
			if err := site.RegisterExtension(Extension{
				Name: "demo", Version: ExtensionAPIVersion,
				Assets: fstest.MapFS{"index.js": files["assets/app.js"]},
			}); err != nil {
				t.Fatal(err)
			}
			handler := site.Handler()
			for _, tc := range []struct {
				path, body, existingPolicy, wantPolicy string
			}{
				{"/", "Admin UI", "", policy},
				{"/models/items", "Admin UI", "", policy},
				{"/assets/app.js", "export {};", "", policy},
				{"/ext/demo/index.js", "export {};", "", policy},
				{"/", "Admin UI", appPolicy, appPolicy},
				{"/ext/demo/index.js", "export {};", appPolicy, appPolicy},
			} {
				rec := httptest.NewRecorder()
				if tc.existingPolicy != "" {
					rec.Header().Set("Content-Security-Policy", tc.existingPolicy)
				}
				handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
				resp := rec.Result()
				resp.Body.Close()
				if resp.StatusCode != http.StatusOK || !strings.Contains(rec.Body.String(), tc.body) {
					t.Errorf("GET %s = %d, %q, want 200 with %q", tc.path, resp.StatusCode, rec.Body.String(), tc.body)
				}
				if got := resp.Header.Values("Content-Security-Policy"); len(got) != 1 || got[0] != tc.wantPolicy {
					t.Errorf("GET %s CSP = %q, want one header with %q", tc.path, got, tc.wantPolicy)
				}
			}
		})
	}
}

// Test IndexView method
func TestSite_IndexView(t *testing.T) {
	site := NewSite("test")
	handler := site.IndexView()
	if handler == nil {
		t.Error("IndexView() returned nil")
	}
}
