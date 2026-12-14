package versioning

import (
	"errors"
	"fmt"
	"net/http"
)

// ErrInvalidVersion is returned when a request specifies a version that is not allowed.
var ErrInvalidVersion = errors.New("invalid API version")

// Version is the interface for API versioning schemes
type Version interface {
	// DetermineVersion determines the API version from the request
	DetermineVersion(r *http.Request) (string, error)
}

type explicitVersionScheme interface {
	determineExplicitVersion(r *http.Request) (version string, found bool, err error)
	defaultVersion() string
	allowedVersions() []string
}

// VersioningList is a list of versioning schemes
type VersioningList []Version

// DetermineVersion determines version using the first scheme that matches an
// explicit version on the request, falling back to the first configured
// default version only when no scheme finds an explicit version.
func (vl VersioningList) DetermineVersion(r *http.Request) (string, error) {
	var fallbackScheme explicitVersionScheme
	for _, v := range vl {
		if v == nil {
			continue
		}
		if es, ok := v.(explicitVersionScheme); ok {
			ver, found, err := es.determineExplicitVersion(r)
			if err != nil {
				return "", err
			}
			if found {
				return ver, nil
			}
			if fallbackScheme == nil && es.defaultVersion() != "" {
				fallbackScheme = es
			}
			continue
		}
		version, err := v.DetermineVersion(r)
		if err != nil {
			return "", err
		}
		if version != "" {
			return version, nil
		}
	}
	if fallbackScheme != nil {
		return resolveAllowedVersion("", fallbackScheme.defaultVersion(), fallbackScheme.allowedVersions())
	}
	return "", nil
}

func resolveAllowedVersion(version, defaultVersion string, allowed []string) (string, error) {
	if version == "" {
		version = defaultVersion
	}
	if version == "" || len(allowed) == 0 {
		return version, nil
	}
	for _, a := range allowed {
		if a == version {
			return version, nil
		}
	}
	return "", fmt.Errorf("%w: %q", ErrInvalidVersion, version)
}
