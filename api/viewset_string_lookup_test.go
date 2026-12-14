package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAPI_IStartsWithAndIEndsWithFilters(t *testing.T) {
	t.Run("filterLookupAllowed includes istartswith and iendswith", func(t *testing.T) {
		assert.True(t, filterLookupAllowed("istartswith"))
		assert.True(t, filterLookupAllowed("iendswith"))
	})

	manager, handler := setupAPISQLiteViewSet(t)
	ctx := context.Background()
	for _, email := range []string{"Alpha@example.com", "ab_start@example.com", "mid_ab_mid@example.com", "end_AB"} {
		require.NoError(t, manager.Create(ctx, &apiSQLiteModel{Email: email}))
	}

	t.Run("email__istartswith matches prefix only case-insensitively", func(t *testing.T) {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/items/?email__istartswith=AB&ordering=id", nil))
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

		var body struct {
			Count   int               `json:"count"`
			Results []json.RawMessage `json:"results"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		require.Equal(t, 1, body.Count)
		require.Len(t, body.Results, 1)

		var row struct {
			Email string `json:"email"`
		}
		require.NoError(t, json.Unmarshal(body.Results[0], &row))
		assert.Equal(t, "ab_start@example.com", row.Email)
	})

	t.Run("email__iendswith matches suffix only case-insensitively", func(t *testing.T) {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/items/?email__iendswith=ab&ordering=id", nil))
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

		var body struct {
			Count   int               `json:"count"`
			Results []json.RawMessage `json:"results"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		require.Equal(t, 1, body.Count)
		require.Len(t, body.Results, 1)

		var row struct {
			Email string `json:"email"`
		}
		require.NoError(t, json.Unmarshal(body.Results[0], &row))
		assert.Equal(t, "end_AB", row.Email)
	})
}
