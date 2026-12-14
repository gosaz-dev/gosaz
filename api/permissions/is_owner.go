package permissions

import (
	"net/http"
	"reflect"
	"strconv"
)

// IsOwnerOrReadOnly allows read access to all users
// but only allows write access to the owner of the object
type IsOwnerOrReadOnly struct {
	// OwnerField is the field name on the object that contains the owner/user ID
	// Default: "user_id" or "owner_id"
	OwnerField string
	// UserIDField is the field name on the user that contains the user ID
	// Default: "id"
	UserIDField string
}

func (*IsOwnerOrReadOnly) HasObjectRules(r *http.Request) bool { return !IsSafeMethod(r.Method) }

// NewIsOwnerOrReadOnly creates a new IsOwnerOrReadOnly permission
func NewIsOwnerOrReadOnly(ownerField string) *IsOwnerOrReadOnly {
	return &IsOwnerOrReadOnly{
		OwnerField:  ownerField,
		UserIDField: "id",
	}
}

// HasPermission checks if the request is a safe method or user is authenticated
func (p *IsOwnerOrReadOnly) HasPermission(r *http.Request, view ViewSet) bool {
	// Allow safe methods without authentication
	if IsSafeMethod(r.Method) {
		return true
	}
	// Require authentication for write operations
	_, ok := authenticatedRequestUser(r)
	return ok
}

// HasObjectPermission checks if the user owns the object or request is a safe method
func (p *IsOwnerOrReadOnly) HasObjectPermission(r *http.Request, view ViewSet, obj interface{}) bool {
	// Allow safe methods
	if IsSafeMethod(r.Method) {
		return true
	}

	// Get authenticated user
	user, ok := authenticatedRequestUser(r)
	if !ok {
		return false
	}

	// Get user ID
	userID := getUserID(user, p.UserIDField)
	if userID == nil {
		return false
	}

	// Get object owner ID
	ownerID := getOwnerID(obj, p.OwnerField)
	if ownerID == nil {
		return false
	}

	// Check if user ID matches owner ID (dereferencing pointer IDs and normalizing numeric types)
	return idsEqual(userID, ownerID)
}

func derefID(v interface{}) (interface{}, bool) {
	if v == nil {
		return nil, false
	}
	rv := reflect.ValueOf(v)
	for rv.Kind() == reflect.Ptr {
		if rv.IsNil() {
			return nil, false
		}
		rv = rv.Elem()
	}
	if !rv.IsValid() {
		return nil, false
	}
	return rv.Interface(), true
}

func idsEqual(a, b interface{}) bool {
	av, okA := derefID(a)
	bv, okB := derefID(b)
	if !okA || !okB {
		return false
	}
	if reflect.DeepEqual(av, bv) {
		return true
	}
	ra, rb := reflect.ValueOf(av), reflect.ValueOf(bv)
	switch {
	case ra.Kind() == reflect.String && rb.Kind() == reflect.String:
		return ra.String() == rb.String()
	case isSignedInt(ra.Kind()) && isSignedInt(rb.Kind()):
		return ra.Int() == rb.Int()
	case isUnsignedInt(ra.Kind()) && isUnsignedInt(rb.Kind()):
		return ra.Uint() == rb.Uint()
	case isSignedInt(ra.Kind()) && isUnsignedInt(rb.Kind()):
		return ra.Int() >= 0 && uint64(ra.Int()) == rb.Uint()
	case isUnsignedInt(ra.Kind()) && isSignedInt(rb.Kind()):
		return rb.Int() >= 0 && ra.Uint() == uint64(rb.Int())
	case ra.Kind() == reflect.String && isSignedInt(rb.Kind()):
		return ra.String() == strconv.FormatInt(rb.Int(), 10)
	case ra.Kind() == reflect.String && isUnsignedInt(rb.Kind()):
		return ra.String() == strconv.FormatUint(rb.Uint(), 10)
	case rb.Kind() == reflect.String && isSignedInt(ra.Kind()):
		return rb.String() == strconv.FormatInt(ra.Int(), 10)
	case rb.Kind() == reflect.String && isUnsignedInt(ra.Kind()):
		return rb.String() == strconv.FormatUint(ra.Uint(), 10)
	}
	return false
}

func isSignedInt(k reflect.Kind) bool {
	return k >= reflect.Int && k <= reflect.Int64
}

func isUnsignedInt(k reflect.Kind) bool {
	return k >= reflect.Uint && k <= reflect.Uint64
}

// GetMessage returns the error message
func (p *IsOwnerOrReadOnly) GetMessage() string {
	return "You do not have permission to perform this action"
}

// GetCode returns the error code
func (p *IsOwnerOrReadOnly) GetCode() string {
	return "permission_denied"
}

// IsOwner requires authentication and object ownership for all HTTP methods
// (both reads and writes).
type IsOwner struct {
	// OwnerField is the field name on the object that contains the owner/user ID.
	// Default: "user_id" or "owner_id"
	OwnerField string
	// UserIDField is the field name on the user that contains the user ID.
	// Default: "id"
	UserIDField string
}

// NewIsOwner creates a new IsOwner permission.
func NewIsOwner(ownerField string) *IsOwner {
	return &IsOwner{
		OwnerField:  ownerField,
		UserIDField: "id",
	}
}

func (*IsOwner) HasObjectRules(*http.Request) bool { return true }

// HasPermission requires an authenticated user on all methods.
func (p *IsOwner) HasPermission(r *http.Request, view ViewSet) bool {
	_, ok := authenticatedRequestUser(r)
	return ok
}

// HasObjectPermission requires the authenticated user to own obj on all methods.
func (p *IsOwner) HasObjectPermission(r *http.Request, view ViewSet, obj interface{}) bool {
	user, ok := authenticatedRequestUser(r)
	if !ok {
		return false
	}
	userID := getUserID(user, p.UserIDField)
	if userID == nil {
		return false
	}
	ownerID := getOwnerID(obj, p.OwnerField)
	if ownerID == nil {
		return false
	}
	return idsEqual(userID, ownerID)
}

// GetMessage returns the error message.
func (p *IsOwner) GetMessage() string {
	return "You do not have permission to perform this action"
}

// GetCode returns the error code.
func (p *IsOwner) GetCode() string {
	return "permission_denied"
}

// getUserID gets the user ID from a user object
func getUserID(user interface{}, fieldName string) interface{} {
	if fieldName == "" {
		fieldName = "id"
	}

	// Try method first
	if idMethod := getMethod(user, "GetID"); idMethod.IsValid() {
		results := idMethod.Call(nil)
		if len(results) > 0 {
			return results[0].Interface()
		}
	}

	// Try field
	if idField := getField(user, fieldName); idField.IsValid() {
		return idField.Interface()
	}

	return nil
}

// getOwnerID gets the owner ID from an object
func getOwnerID(obj interface{}, fieldName string) interface{} {
	if fieldName == "" {
		// Try common field names
		for _, name := range []string{"user_id", "owner_id", "UserID", "OwnerID"} {
			if id := getOwnerID(obj, name); id != nil {
				return id
			}
		}
		return nil
	}

	// Try field
	if idField := getField(obj, fieldName); idField.IsValid() {
		return idField.Interface()
	}

	return nil
}
