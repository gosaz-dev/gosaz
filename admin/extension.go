package admin

import (
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strings"

	"github.com/go-chi/chi/v5"
)

// ExtensionAPIVersion is the currently supported client API version.
const ExtensionAPIVersion = 1

var extensionNameRegex = regexp.MustCompile(`^[a-z0-9-]+$`)

// Extension represents an admin UI extension module.
type Extension struct {
	Name    string
	Assets  fs.FS
	Version int
}

// Validate checks whether the extension satisfies registry invariants:
// name matches ^[a-z0-9-]+$, Assets is non-nil and contains index.js (a regular file),
// and Version == ExtensionAPIVersion.
func (e Extension) Validate() error {
	if !extensionNameRegex.MatchString(e.Name) {
		return fmt.Errorf("admin extension: invalid name %q: must match ^[a-z0-9-]+$", e.Name)
	}
	if e.Version != ExtensionAPIVersion {
		return fmt.Errorf("admin extension %q: unsupported version %d (supported: %d)", e.Name, e.Version, ExtensionAPIVersion)
	}
	if e.Assets == nil {
		return fmt.Errorf("admin extension %q: assets filesystem cannot be nil", e.Name)
	}

	f, err := e.Assets.Open("index.js")
	if err != nil {
		return fmt.Errorf("admin extension %q: missing index.js: %w", e.Name, err)
	}
	defer f.Close()

	stat, err := f.Stat()
	if err != nil {
		return fmt.Errorf("admin extension %q: cannot stat index.js: %w", e.Name, err)
	}
	if stat.IsDir() {
		return fmt.Errorf("admin extension %q: index.js must be a file, not a directory", e.Name)
	}

	return nil
}

// RegisterExtension registers an extension on the site.
// Duplicate names or invalid extensions return a descriptive error.
func (s *Site) RegisterExtension(ext Extension) error {
	if err := ext.Validate(); err != nil {
		return err
	}

	s.extensionsMu.Lock()
	defer s.extensionsMu.Unlock()

	for _, existing := range s.extensions {
		if existing.Name == ext.Name {
			return fmt.Errorf("admin extension %q already registered", ext.Name)
		}
	}

	s.extensions = append(s.extensions, ext)
	return nil
}

// RegisterExtension registers an extension with the default admin site.
func RegisterExtension(ext Extension) error {
	return DefaultSite.RegisterExtension(ext)
}

// ValidateExtensions re-checks that all registered extensions are valid and have unique names.
func (s *Site) ValidateExtensions() error {
	s.extensionsMu.RLock()
	defer s.extensionsMu.RUnlock()

	seen := make(map[string]bool, len(s.extensions))
	for _, ext := range s.extensions {
		if err := ext.Validate(); err != nil {
			return err
		}
		if seen[ext.Name] {
			return fmt.Errorf("admin extension %q already registered", ext.Name)
		}
		seen[ext.Name] = true
	}
	return nil
}

// GetExtensions returns a copy of registered extensions.
func (s *Site) GetExtensions() []Extension {
	s.extensionsMu.RLock()
	defer s.extensionsMu.RUnlock()

	result := make([]Extension, len(s.extensions))
	copy(result, s.extensions)
	return result
}

// mountExtensions mounts extension asset handlers onto the router.
// When spaHandler is non-nil, browser navigation requests (Accept: text/html
// without a file extension) under /ext/* that do not match a static extension
// asset fall back to the Admin SPA so direct loads and refreshes on
// /admin/ext/<page> succeed.
func (s *Site) mountExtensions(r chi.Router, prefix string, spaHandler http.Handler) {
	exts := s.GetExtensions()
	if len(exts) == 0 {
		return
	}

	extR := chi.NewRouter()
	extR.Use(withAdminCSP)
	notFound := func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		http.NotFound(w, req)
	}
	base := prefix + "/ext"
	if prefix != "" {
		extR.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				if req.URL.Path != base && !strings.HasPrefix(req.URL.Path, base+"/") {
					notFound(w, req)
					return
				}
				next.ServeHTTP(w, req)
			})
		})
	}
	extR.NotFound(func(w http.ResponseWriter, req *http.Request) {
		if spaHandler != nil && isExtensionSPANavigation(req) {
			if prefix == "" || req.URL.Path == base || strings.HasPrefix(req.URL.Path, base+"/") {
				spaHandler.ServeHTTP(w, req)
				return
			}
		}
		notFound(w, req)
	})
	for _, ext := range exts {
		handler := extensionAssetHandler(ext, spaHandler)
		extR.Handle("/"+ext.Name, handler)
		extR.Handle("/"+ext.Name+"/*", handler)
	}

	// Chi matches routes relative to the parent mount. With a configured
	// prefix, also serve callers that use the site handler directly.
	r.Mount("/ext", extR)
	if prefix != "" {
		r.Mount(base, extR)
	}
}

// isExtensionSPANavigation reports whether r looks like a browser document
// navigation to an extension SPA page rather than an asset or traversal request.
func isExtensionSPANavigation(r *http.Request) bool {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return false
	}
	if !strings.Contains(strings.ToLower(r.Header.Get("Accept")), "text/html") {
		return false
	}
	raw := r.URL.RawPath
	if raw == "" {
		raw = r.URL.Path
	}
	if strings.Contains(raw, "..") || strings.Contains(raw, "\\") || strings.Contains(r.URL.Path, "..") || strings.Contains(r.URL.Path, "\\") {
		return false
	}
	return path.Ext(r.URL.Path) == ""
}

// extensionAssetHandler serves extension files.
func extensionAssetHandler(ext Extension, spaHandler http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")

		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		filePath := chi.URLParam(r, "*")
		if r.URL.RawPath != "" {
			// Chi matches RawPath when present, so decode the file parameter.
			var err error
			filePath, err = url.PathUnescape(filePath)
			if err != nil {
				http.NotFound(w, r)
				return
			}
		}
		if !fs.ValidPath(filePath) {
			if spaHandler != nil && isExtensionSPANavigation(r) {
				spaHandler.ServeHTTP(w, r)
				return
			}
			http.NotFound(w, r)
			return
		}

		stat, err := fs.Stat(ext.Assets, filePath)
		if err != nil || stat.IsDir() {
			if spaHandler != nil && isExtensionSPANavigation(r) {
				spaHandler.ServeHTTP(w, r)
				return
			}
			http.NotFound(w, r)
			return
		}

		http.ServeFileFS(w, r, ext.Assets, filePath)
	}
}
