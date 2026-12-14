package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	gosazhttp "github.com/gosaz-dev/gosaz/server"
	"github.com/stretchr/testify/assert"
)

type recordingViewSet struct {
	calls []string
}

func (v *recordingViewSet) List(w http.ResponseWriter, r *http.Request) {
	v.calls = append(v.calls, "list")
	w.WriteHeader(http.StatusOK)
}

func (v *recordingViewSet) Create(w http.ResponseWriter, r *http.Request) {
	v.calls = append(v.calls, "create")
	w.WriteHeader(http.StatusCreated)
}

func (v *recordingViewSet) Retrieve(w http.ResponseWriter, r *http.Request) {
	v.calls = append(v.calls, "retrieve")
	w.WriteHeader(http.StatusOK)
}

func (v *recordingViewSet) Update(w http.ResponseWriter, r *http.Request) {
	v.calls = append(v.calls, "update")
	w.WriteHeader(http.StatusOK)
}

func (v *recordingViewSet) PartialUpdate(w http.ResponseWriter, r *http.Request) {
	v.calls = append(v.calls, "partial_update")
	w.WriteHeader(http.StatusOK)
}

func (v *recordingViewSet) Destroy(w http.ResponseWriter, r *http.Request) {
	v.calls = append(v.calls, "destroy")
	w.WriteHeader(http.StatusNoContent)
}

func mountViewSetHandler(h http.HandlerFunc) http.Handler {
	r := gosazhttp.NewRouter()
	r.Get("/items/", h)
	r.Post("/items/", h)
	r.Put("/items/", h)
	r.Patch("/items/", h)
	r.Delete("/items/", h)
	r.Get("/items/{id}/", h)
	r.Post("/items/{id}/", h)
	r.Put("/items/{id}/", h)
	r.Patch("/items/{id}/", h)
	r.Delete("/items/{id}/", h)
	return r
}

func TestViewSetHandler_Actions(t *testing.T) {
	t.Run("empty actions allows all standard actions", func(t *testing.T) {
		vs := &recordingViewSet{}
		h := mountViewSetHandler(ViewSetHandler(vs, nil))

		reqs := []struct {
			method string
			path   string
			code   int
		}{
			{http.MethodGet, "/items/", http.StatusOK},
			{http.MethodPost, "/items/", http.StatusCreated},
			{http.MethodGet, "/items/1/", http.StatusOK},
			{http.MethodPut, "/items/1/", http.StatusOK},
			{http.MethodPatch, "/items/1/", http.StatusOK},
			{http.MethodDelete, "/items/1/", http.StatusNoContent},
		}
		for _, tc := range reqs {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, nil))
			assert.Equal(t, tc.code, rec.Code)
		}
		assert.Equal(t, []string{"list", "create", "retrieve", "update", "partial_update", "destroy"}, vs.calls)
	})

	t.Run("restricted to list and retrieve rejects writes with 405 and Allow", func(t *testing.T) {
		vs := &recordingViewSet{}
		h := mountViewSetHandler(ViewSetHandler(vs, []string{"list", "retrieve"}))

		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/items/", nil))
		assert.Equal(t, http.StatusOK, rec.Code)

		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/items/42/", nil))
		assert.Equal(t, http.StatusOK, rec.Code)

		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/items/", nil))
		assert.Equal(t, http.StatusMethodNotAllowed, rec.Code)
		assert.Equal(t, "GET", rec.Header().Get("Allow"))

		for _, method := range []string{http.MethodPut, http.MethodPatch, http.MethodDelete} {
			rec = httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(method, "/items/42/", nil))
			assert.Equal(t, http.StatusMethodNotAllowed, rec.Code)
			assert.Equal(t, "GET", rec.Header().Get("Allow"))
		}
		assert.Equal(t, []string{"list", "retrieve"}, vs.calls)
	})

	t.Run("list-only rejects retrieve on detail path", func(t *testing.T) {
		vs := &recordingViewSet{}
		h := mountViewSetHandler(ViewSetHandler(vs, []string{"list"}))

		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/items/42/", nil))
		assert.Equal(t, http.StatusMethodNotAllowed, rec.Code)
		assert.Empty(t, vs.calls)
	})

	t.Run("create-only rejects GET list with Allow POST", func(t *testing.T) {
		vs := &recordingViewSet{}
		h := mountViewSetHandler(ViewSetHandler(vs, []string{" create "}))

		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/items/", nil))
		assert.Equal(t, http.StatusMethodNotAllowed, rec.Code)
		assert.Equal(t, "POST", rec.Header().Get("Allow"))
		assert.Empty(t, vs.calls)
	})

	t.Run("enforces collection vs detail method pairing and rejects HEAD/OPTIONS", func(t *testing.T) {
		vs := &recordingViewSet{}
		h := mountViewSetHandler(ViewSetHandler(vs, nil))

		// POST is collection-only; PUT/PATCH/DELETE are detail-only.
		for _, tc := range []struct {
			method string
			path   string
		}{
			{http.MethodPost, "/items/42/"},
			{http.MethodPut, "/items/"},
			{http.MethodPatch, "/items/"},
			{http.MethodDelete, "/items/"},
		} {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, nil))
			assert.Equal(t, http.StatusMethodNotAllowed, rec.Code)
		}

		// Unsupported methods via ViewSetHandler return 405 with Allow.
		direct := ViewSetHandler(vs, []string{"list"})
		rec := httptest.NewRecorder()
		direct.ServeHTTP(rec, httptest.NewRequest(http.MethodOptions, "/items/", nil))
		assert.Equal(t, http.StatusMethodNotAllowed, rec.Code)
		assert.Equal(t, "GET", rec.Header().Get("Allow"))
		assert.Empty(t, vs.calls)
	})
}
