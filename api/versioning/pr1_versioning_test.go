package versioning

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestURLPathVersioning_DoesNotMisparseWordsStartingWithV(t *testing.T) {
	v := NewURLPathVersioning()
	v.DefaultVersion = "1"
	v.AllowedVersions = []string{"1", "2", "2.1"}

	// Words starting with "v" like /api/videos/ or /api/versions/ must NOT match as version segments.
	for _, path := range []string{"/api/videos/", "/api/versions/123", "/api/v/items"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		ver, err := v.DetermineVersion(req)
		require.NoError(t, err, path)
		assert.Equal(t, "1", ver, "path %s should fall back to DefaultVersion", path)
	}

	// Valid numeric version segments match.
	for path, want := range map[string]string{
		"/api/v1/videos/":   "1",
		"/api/v2/videos/":   "2",
		"/api/v2.1/videos/": "2.1",
	} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		ver, err := v.DetermineVersion(req)
		require.NoError(t, err, path)
		assert.Equal(t, want, ver, path)
	}

	// Disallowed version returns ErrInvalidVersion.
	reqBad := httptest.NewRequest(http.MethodGet, "/api/v9/videos/", nil)
	_, err := v.DetermineVersion(reqBad)
	assert.ErrorIs(t, err, ErrInvalidVersion)
}

func TestHeaderAndQueryVersioning_DefaultAndAllowedVersions(t *testing.T) {
	hv := NewHeaderVersioning()
	hv.DefaultVersion = "1"
	hv.AllowedVersions = []string{"1", "2"}

	ver, err := hv.DetermineVersion(httptest.NewRequest(http.MethodGet, "/api/items", nil))
	require.NoError(t, err)
	assert.Equal(t, "1", ver)

	badHeaderReq := httptest.NewRequest(http.MethodGet, "/api/items", nil)
	badHeaderReq.Header.Set("Accept", "application/json; version=9")
	_, err = hv.DetermineVersion(badHeaderReq)
	assert.ErrorIs(t, err, ErrInvalidVersion)

	qv := NewQueryParameterVersioning()
	qv.DefaultVersion = "1"
	qv.AllowedVersions = []string{"1", "2"}

	ver, err = qv.DetermineVersion(httptest.NewRequest(http.MethodGet, "/api/items", nil))
	require.NoError(t, err)
	assert.Equal(t, "1", ver)

	_, err = qv.DetermineVersion(httptest.NewRequest(http.MethodGet, "/api/items?version=3", nil))
	assert.ErrorIs(t, err, ErrInvalidVersion)

	// VersioningList resolves explicit version from later scheme even when earlier scheme has DefaultVersion.
	qvWithDefault := NewQueryParameterVersioning()
	qvWithDefault.DefaultVersion = "1"
	hv2 := NewHeaderVersioning()
	hv2.AllowedVersions = []string{"1", "2"}
	listOverride := VersioningList{nil, qvWithDefault, hv2}

	overrideReq := httptest.NewRequest(http.MethodGet, "/api/items", nil)
	overrideReq.Header.Set("Accept", "application/json; version=2")
	ver, err = listOverride.DetermineVersion(overrideReq)
	require.NoError(t, err)
	assert.Equal(t, "2", ver)

	fallbackReq := httptest.NewRequest(http.MethodGet, "/api/items", nil)
	ver, err = listOverride.DetermineVersion(fallbackReq)
	require.NoError(t, err)
	assert.Equal(t, "1", ver)

	// VersioningList propagates disallowed version error instead of swallowing it.
	list := VersioningList{qv, hv}
	_, err = list.DetermineVersion(httptest.NewRequest(http.MethodGet, "/api/items?version=3", nil))
	assert.ErrorIs(t, err, ErrInvalidVersion)
}
