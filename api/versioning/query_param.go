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
}

// NewQueryParameterVersioning creates a new query parameter versioning
func NewQueryParameterVersioning() *QueryParameterVersioning {
	return &QueryParameterVersioning{
		VersionParam: "version",
	}
}

// DetermineVersion extracts version from query parameter
func (v *QueryParameterVersioning) DetermineVersion(r *http.Request) (string, error) {
	if r == nil || r.URL == nil {
		return "", nil
	}
	param := strings.TrimSpace(v.VersionParam)
	if param == "" {
		param = "version"
	}
	version := r.URL.Query().Get(param)
	return version, nil
}
