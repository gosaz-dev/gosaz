package schema

import "sync"

// ExtendsIdentityUser extends the built-in identity user (table "users").
const ExtendsIdentityUser = "identity.User"

// ExtendableTables maps each extendable framework model to its table.
var ExtendableTables = map[string]string{ExtendsIdentityUser: "users"}

var (
	extendableFieldsMu sync.RWMutex
	extendableFields   = map[string]func() []Field{}
)

// RegisterExtendableFields registers the base fields of an extendable framework model.
// Called from init by the package that owns the model.
func RegisterExtendableFields(name string, fields func() []Field) {
	extendableFieldsMu.Lock()
	defer extendableFieldsMu.Unlock()
	if _, exists := extendableFields[name]; exists {
		panic("schema: extendable fields already registered for " + name)
	}
	extendableFields[name] = fields
}

// TableNameOf returns s.Meta().TableName, falling back to
// ExtendableTables[s.Meta().Extends] when a model extends a framework model
// without repeating TableName.
func TableNameOf(s Schema) string {
	if s == nil {
		return ""
	}
	meta := s.Meta()
	if meta.TableName != "" {
		return meta.TableName
	}
	if meta.Extends != "" {
		return ExtendableTables[meta.Extends]
	}
	return ""
}

// FieldsOf returns s.Fields(), prefixed by the registered base fields when s.Meta().Extends names an extendable model.
func FieldsOf(s Schema) []Field {
	if s == nil {
		return nil
	}
	ext := s.Meta().Extends
	if ext == "" {
		return s.Fields()
	}
	extendableFieldsMu.RLock()
	baseFn := extendableFields[ext]
	extendableFieldsMu.RUnlock()
	if baseFn == nil {
		return s.Fields()
	}
	base := baseFn()
	own := s.Fields()
	out := make([]Field, 0, len(base)+len(own))
	out = append(out, base...)
	out = append(out, own...)
	return out
}
