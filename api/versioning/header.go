package versioning

import (
	"net/http"
	"strings"
)

// HeaderVersioning determines version from Accept header
// Example: Accept: application/json; version=1
type HeaderVersioning struct {
	// VersionHeader is the header name (default: "Accept")
	VersionHeader string
	// DefaultVersion is returned when the header does not specify a version.
	DefaultVersion string
	// AllowedVersions restricts accepted versions when non-empty.
	AllowedVersions []string
}

// NewHeaderVersioning creates a new header versioning
func NewHeaderVersioning() *HeaderVersioning {
	return &HeaderVersioning{
		VersionHeader: "Accept",
	}
}

func (v *HeaderVersioning) defaultVersion() string    { return v.DefaultVersion }
func (v *HeaderVersioning) allowedVersions() []string { return v.AllowedVersions }

func (v *HeaderVersioning) determineExplicitVersion(r *http.Request) (string, bool, error) {
	if r == nil {
		return "", false, nil
	}
	headerName := strings.TrimSpace(v.VersionHeader)
	if headerName == "" {
		headerName = "Accept"
	}
	combined := strings.Join(r.Header.Values(headerName), ",")
	if strings.TrimSpace(combined) == "" {
		return "", false, nil
	}

	// Parse media ranges such as "application/json; version=1, text/xml"
	for _, mediaRange := range strings.Split(combined, ",") {
		for _, part := range strings.Split(mediaRange, ";") {
			part = strings.TrimSpace(part)
			if strings.HasPrefix(part, "version=") {
				version := strings.TrimSpace(strings.TrimPrefix(part, "version="))
				if version != "" {
					resolved, err := resolveAllowedVersion(version, v.DefaultVersion, v.AllowedVersions)
					return resolved, true, err
				}
			}
		}
	}

	return "", false, nil
}

// DetermineVersion extracts version from header
func (v *HeaderVersioning) DetermineVersion(r *http.Request) (string, error) {
	ver, found, err := v.determineExplicitVersion(r)
	if err != nil || found {
		return ver, err
	}
	return resolveAllowedVersion("", v.DefaultVersion, v.AllowedVersions)
}
