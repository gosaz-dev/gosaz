package permissions

import "net/http"

type andPermission struct {
	perms []Permission
}

// And requires every child permission to pass.
func And(perms ...Permission) Permission {
	return &andPermission{perms: append([]Permission(nil), perms...)}
}

func (p *andPermission) HasPermission(r *http.Request, view ViewSet) bool {
	if len(p.perms) == 0 {
		return false
	}
	for _, perm := range p.perms {
		if perm == nil || !perm.HasPermission(r, view) {
			return false
		}
	}
	return true
}

func (p *andPermission) HasObjectPermission(r *http.Request, view ViewSet, obj interface{}) bool {
	if len(p.perms) == 0 {
		return false
	}
	for _, perm := range p.perms {
		if perm == nil || !perm.HasObjectPermission(r, view, obj) {
			return false
		}
	}
	return true
}

func (p *andPermission) HasObjectRules(r *http.Request) bool {
	for _, perm := range p.perms {
		if perm == nil {
			continue
		}
		if reporter, ok := perm.(ObjectRuleReporter); !ok || reporter.HasObjectRules(r) {
			return true
		}
	}
	return false
}

func (p *andPermission) GetMessage() string {
	for _, perm := range p.perms {
		if perm != nil && perm.GetMessage() != "" {
			return perm.GetMessage()
		}
	}
	return "You do not have permission to perform this action"
}

func (p *andPermission) GetCode() string {
	return "permission_denied"
}

type orPermission struct {
	perms []Permission
}

// Or allows access if any child permission passes.
func Or(perms ...Permission) Permission {
	return &orPermission{perms: append([]Permission(nil), perms...)}
}

func (p *orPermission) HasPermission(r *http.Request, view ViewSet) bool {
	if len(p.perms) == 0 {
		return false
	}
	for _, perm := range p.perms {
		if perm != nil && perm.HasPermission(r, view) {
			return true
		}
	}
	return false
}

func (p *orPermission) HasObjectPermission(r *http.Request, view ViewSet, obj interface{}) bool {
	if len(p.perms) == 0 {
		return false
	}
	for _, perm := range p.perms {
		if perm != nil && perm.HasObjectPermission(r, view, obj) {
			return true
		}
	}
	return false
}

func (p *orPermission) HasObjectRules(r *http.Request) bool {
	for _, perm := range p.perms {
		if perm == nil {
			continue
		}
		if reporter, ok := perm.(ObjectRuleReporter); !ok || reporter.HasObjectRules(r) {
			return true
		}
	}
	return false
}

func (p *orPermission) GetMessage() string {
	return "You do not have permission to perform this action"
}

func (p *orPermission) GetCode() string {
	return "permission_denied"
}

type notPermission struct {
	perm Permission
}

// Not inverts a permission result.
func Not(perm Permission) Permission {
	return &notPermission{perm: perm}
}

func (p *notPermission) HasPermission(r *http.Request, view ViewSet) bool {
	if p.perm == nil {
		return false
	}
	return !p.perm.HasPermission(r, view)
}

func (p *notPermission) HasObjectPermission(r *http.Request, view ViewSet, obj interface{}) bool {
	if p.perm == nil {
		return false
	}
	return !p.perm.HasObjectPermission(r, view, obj)
}

func (p *notPermission) HasObjectRules(r *http.Request) bool {
	if p.perm == nil {
		return false
	}
	if reporter, ok := p.perm.(ObjectRuleReporter); ok {
		return reporter.HasObjectRules(r)
	}
	return true
}

func (p *notPermission) GetMessage() string {
	return "You do not have permission to perform this action"
}

func (p *notPermission) GetCode() string {
	return "permission_denied"
}
