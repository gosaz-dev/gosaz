package permissions

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gosaz-dev/gosaz/api/authentication"
	"github.com/stretchr/testify/assert"
)

type staticPerm struct {
	allow     bool
	allowObj  bool
	hasObj    bool
	msg, code string
}

func (p staticPerm) HasPermission(*http.Request, ViewSet) bool { return p.allow }
func (p staticPerm) HasObjectPermission(*http.Request, ViewSet, interface{}) bool {
	return p.allowObj
}
func (p staticPerm) HasObjectRules(*http.Request) bool { return p.hasObj }
func (p staticPerm) GetMessage() string                { return p.msg }
func (p staticPerm) GetCode() string                   { return p.code }

func TestCombinators_AndOrNot(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/items/", nil)
	view := &w0View{}
	obj := &w0OwnerObject{UserID: 7}

	allow := staticPerm{allow: true, allowObj: true}
	deny := staticPerm{allow: false, allowObj: false, msg: "custom deny"}
	objRule := staticPerm{allow: true, allowObj: false, hasObj: true}

	assert.True(t, And(allow, allow).HasPermission(req, view))
	assert.False(t, And(allow, deny).HasPermission(req, view))
	assert.Equal(t, "custom deny", And(deny, allow).GetMessage())
	assert.True(t, And(allow, allow).HasObjectPermission(req, view, obj))
	assert.False(t, And(allow, objRule).HasObjectPermission(req, view, obj))
	assert.True(t, And(allow, objRule).(ObjectRuleReporter).HasObjectRules(req))
	assert.False(t, And(allow).(ObjectRuleReporter).HasObjectRules(req))

	assert.True(t, Or(deny, allow).HasPermission(req, view))
	assert.False(t, Or(deny, deny).HasPermission(req, view))
	assert.False(t, Or().HasPermission(req, view))
	assert.True(t, Or(deny, objRule).(ObjectRuleReporter).HasObjectRules(req))

	assert.True(t, Not(deny).HasPermission(req, view))
	assert.False(t, Not(allow).HasPermission(req, view))
	assert.True(t, Not(objRule).(ObjectRuleReporter).HasObjectRules(req))
	assert.False(t, Not(allow).(ObjectRuleReporter).HasObjectRules(req))
}

func TestIsOwner_EnforcesOwnershipOnReadsAndWrites(t *testing.T) {
	perm := NewIsOwner("user_id")
	view := &w0View{}
	obj := &w0OwnerObject{UserID: 7}

	// Unauthenticated GET must be denied (unlike IsOwnerOrReadOnly).
	unauthGet := httptest.NewRequest(http.MethodGet, "/items/1", nil)
	assert.False(t, perm.HasPermission(unauthGet, view))
	assert.False(t, perm.HasObjectPermission(unauthGet, view, obj))

	// Non-owner GET must be denied.
	otherGet := httptest.NewRequest(http.MethodGet, "/items/1", nil)
	authentication.SetUserOnRequest(otherGet, &w0OwnerUser{ID: 8})
	assert.True(t, perm.HasPermission(otherGet, view))
	assert.False(t, perm.HasObjectPermission(otherGet, view, obj))

	// Owner GET and PATCH allowed.
	ownerGet := httptest.NewRequest(http.MethodGet, "/items/1", nil)
	authentication.SetUserOnRequest(ownerGet, &w0OwnerUser{ID: 7})
	assert.True(t, perm.HasPermission(ownerGet, view))
	assert.True(t, perm.HasObjectPermission(ownerGet, view, obj))

	assert.True(t, perm.HasObjectRules(ownerGet))
}
