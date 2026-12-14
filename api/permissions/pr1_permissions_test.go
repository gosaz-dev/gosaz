package permissions

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gosaz-dev/gosaz/api/authentication"
	"github.com/stretchr/testify/assert"
)

type ptrOwnerObject struct {
	OwnerID *int64 `json:"owner_id"`
}

type intOwnerUser struct {
	ID int `json:"id"`
}

type customStringID string

type strOwnerObj struct {
	OwnerID customStringID `json:"owner_id"`
}

type strOwnerUser struct {
	ID string `json:"id"`
}

func TestIsOwnerOrReadOnly_PointerAndNumericTypeComparison(t *testing.T) {
	perm := NewIsOwnerOrReadOnly("owner_id")
	view := &w0View{}

	owner7 := int64(7)
	owner8 := int64(8)

	cases := []struct {
		name    string
		user    interface{}
		obj     interface{}
		allowed bool
	}{
		{"*int64 owner matches int64 user", &w0OwnerUser{ID: 7}, &ptrOwnerObject{OwnerID: &owner7}, true},
		{"*int64 owner mismatches int64 user", &w0OwnerUser{ID: 7}, &ptrOwnerObject{OwnerID: &owner8}, false},
		{"nil *int64 owner denied", &w0OwnerUser{ID: 7}, &ptrOwnerObject{OwnerID: nil}, false},
		{"*int64 owner matches int user", &intOwnerUser{ID: 7}, &ptrOwnerObject{OwnerID: &owner7}, true},
		{"int64 owner matches int user", &intOwnerUser{ID: 7}, &w0OwnerObject{UserID: 7}, true},
		{"named string owner matches string user", &strOwnerUser{ID: "u-9"}, &strOwnerObj{OwnerID: "u-9"}, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := perm
			if _, ok := tc.obj.(*w0OwnerObject); ok {
				p = NewIsOwnerOrReadOnly("user_id")
			}
			req := httptest.NewRequest(http.MethodPatch, "/items/1", nil)
			authentication.SetUserOnRequest(req, tc.user)
			assert.Equal(t, tc.allowed, p.HasObjectPermission(req, view, tc.obj))
		})
	}
}
