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
}

// NewHeaderVersioning creates a new header versioning
func NewHeaderVersioning() *HeaderVersioning {
	return &HeaderVersioning{
		VersionHeader: "Accept",
	}
}

// DetermineVersion extracts version from header
func (v *HeaderVersioning) DetermineVersion(r *http.Request) (string, error) {
	if r == nil {
		return "", nil
	}
	headerName := strings.TrimSpace(v.VersionHeader)
	if headerName == "" {
		headerName = "Accept"
	}
	combined := strings.Join(r.Header.Values(headerName), ",")
	if strings.TrimSpace(combined) == "" {
		return "", nil
	}

	// Parse media ranges such as "application/json; version=1, text/xml"
	for _, mediaRange := range strings.Split(combined, ",") {
		for _, part := range strings.Split(mediaRange, ";") {
			part = strings.TrimSpace(part)
			if strings.HasPrefix(part, "version=") {
				version := strings.TrimSpace(strings.TrimPrefix(part, "version="))
				if version != "" {
					return version, nil
				}
			}
		}
	}

	return "", nil
}
