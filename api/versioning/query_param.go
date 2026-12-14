package versioning

import (
	"net/http"
	"strings"
)

// QueryParameterVersioning determines version from query parameter
// Example: /api/users/?version=1 -> version "1"
type QueryParameterVersioning struct {
	// VersionParam is the query parameter name (default: "version")
	VersionParam string
	// DefaultVersion is returned when the query parameter is omitted.
	DefaultVersion string
	// AllowedVersions restricts accepted versions when non-empty.
	AllowedVersions []string
}

// NewQueryParameterVersioning creates a new query parameter versioning
func NewQueryParameterVersioning() *QueryParameterVersioning {
	return &QueryParameterVersioning{
		VersionParam: "version",
	}
}

func (v *QueryParameterVersioning) defaultVersion() string    { return v.DefaultVersion }
func (v *QueryParameterVersioning) allowedVersions() []string { return v.AllowedVersions }

func (v *QueryParameterVersioning) determineExplicitVersion(r *http.Request) (string, bool, error) {
	if r == nil || r.URL == nil {
		return "", false, nil
	}
	param := strings.TrimSpace(v.VersionParam)
	if param == "" {
		param = "version"
	}
	version := r.URL.Query().Get(param)
	if version == "" {
		return "", false, nil
	}
	resolved, err := resolveAllowedVersion(version, v.DefaultVersion, v.AllowedVersions)
	return resolved, true, err
}

// DetermineVersion extracts version from query parameter
func (v *QueryParameterVersioning) DetermineVersion(r *http.Request) (string, error) {
	ver, found, err := v.determineExplicitVersion(r)
	if err != nil || found {
		return ver, err
	}
	return resolveAllowedVersion("", v.DefaultVersion, v.AllowedVersions)
}
