package core

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestResponse_WriteHeaderPreservesExplicitStatusCode(t *testing.T) {
	rec := httptest.NewRecorder()
	resp := NewResponse(rec)

	resp.WriteHeader(http.StatusNotFound)
	_, err := resp.Write([]byte("not found"))
	assert.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.Equal(t, http.StatusNotFound, resp.statusCode)

	// Subsequent WriteHeader calls are ignored.
	resp.WriteHeader(http.StatusInternalServerError)
	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestResponse_WriteLocksHeaderAndJSONHonorsStatus(t *testing.T) {
	rec := httptest.NewRecorder()
	resp := NewResponse(rec)

	_, err := resp.Write([]byte("hello"))
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, http.StatusOK, resp.statusCode)

	// Calling WriteHeader after Write must not mutate statusCode.
	resp.WriteHeader(http.StatusInternalServerError)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, http.StatusOK, resp.statusCode)

	recJSON := httptest.NewRecorder()
	respJSON := NewResponse(recJSON)
	assert.NoError(t, respJSON.Status(http.StatusCreated).JSON(map[string]string{"ok": "1"}))
	assert.True(t, respJSON.wroteHeader)
	respJSON.WriteHeader(http.StatusBadRequest)
	assert.Equal(t, http.StatusCreated, recJSON.Code)
}
