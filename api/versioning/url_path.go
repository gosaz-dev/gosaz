package versioning

import (
	"net/http"
	"strings"
)

// URLPathVersioning determines version from URL path
// Example: /api/v1/users/ -> version "1"
type URLPathVersioning struct {
	// VersionPrefix is the prefix in the URL (default: "v")
	VersionPrefix string
	// DefaultVersion is returned when no version segment is present in the URL.
	DefaultVersion string
	// AllowedVersions restricts accepted versions when non-empty.
	AllowedVersions []string
}

// NewURLPathVersioning creates a new URL path versioning
func NewURLPathVersioning() *URLPathVersioning {
	return &URLPathVersioning{
		VersionPrefix: "v",
	}
}

func isValidVersionSuffix(s string) bool {
	if s == "" || s[0] < '0' || s[0] > '9' {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		isDigit := c >= '0' && c <= '9'
		isAlpha := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
		if !isDigit && !isAlpha && c != '.' && c != '-' {
			return false
		}
	}
	return true
}

func (v *URLPathVersioning) defaultVersion() string    { return v.DefaultVersion }
func (v *URLPathVersioning) allowedVersions() []string { return v.AllowedVersions }

func (v *URLPathVersioning) determineExplicitVersion(r *http.Request) (string, bool, error) {
	if r == nil || r.URL == nil {
		return "", false, nil
	}
	prefix := v.VersionPrefix
	if prefix == "" {
		prefix = "v"
	}

	parts := strings.Split(r.URL.Path, "/")
	for _, part := range parts {
		if strings.HasPrefix(part, prefix) {
			version := strings.TrimPrefix(part, prefix)
			if isValidVersionSuffix(version) {
				resolved, err := resolveAllowedVersion(version, v.DefaultVersion, v.AllowedVersions)
				return resolved, true, err
			}
		}
	}
	return "", false, nil
}

// DetermineVersion extracts version from URL path
func (v *URLPathVersioning) DetermineVersion(r *http.Request) (string, error) {
	ver, found, err := v.determineExplicitVersion(r)
	if err != nil || found {
		return ver, err
	}
	return resolveAllowedVersion("", v.DefaultVersion, v.AllowedVersions)
}
