package schema

import (
	"slices"
	"testing"
)

type testExtendsModel struct {
	BaseSchema
	extends string
	fields  []Field
}

func (m testExtendsModel) Fields() []Field {
	return m.fields
}

func (m testExtendsModel) Meta() Meta {
	return Meta{Extends: m.extends}
}

func cleanupExtendableRegistration(t *testing.T, name string) {
	t.Helper()
	t.Cleanup(func() {
		extendableFieldsMu.Lock()
		delete(extendableFields, name)
		extendableFieldsMu.Unlock()
	})
}

func TestFieldsOfWithoutExtendsReturnsOwnFields(t *testing.T) {
	m := testExtendsModel{
		fields: []Field{
			Int64Field("id", Primary()),
			StringField("title"),
		},
	}

	got := FieldsOf(m)
	if len(got) != 2 || got[0].Name != "id" || got[1].Name != "title" {
		t.Fatalf("FieldsOf(no extends) = %v, want [id title]", fieldNames(got))
	}
}

func TestFieldsOfWithRegisteredExtendsReturnsBaseThenOwn(t *testing.T) {
	const name = "test.RegisteredBase"
	cleanupExtendableRegistration(t, name)

	// Allocate base with extra capacity to verify FieldsOf copies instead of mutating it.
	baseBacking := make([]Field, 2, 4)
	baseBacking[0] = Int64Field("id", Primary())
	baseBacking[1] = StringField("username")
	RegisterExtendableFields(name, func() []Field {
		return baseBacking
	})

	m := testExtendsModel{
		extends: name,
		fields: []Field{
			StringField("department"),
			BoolField("is_manager"),
		},
	}

	got := FieldsOf(m)
	want := []string{"id", "username", "department", "is_manager"}
	gotNames := fieldNames(got)
	if len(gotNames) != len(want) {
		t.Fatalf("FieldsOf() = %v, want %v", gotNames, want)
	}
	for i := range want {
		if gotNames[i] != want[i] {
			t.Fatalf("FieldsOf()[%d] = %q, want %q (all: %v)", i, gotNames[i], want[i], gotNames)
		}
	}

	// Mutating the returned slice and checking baseBacking confirms no aliasing.
	got[0].Name = "mutated"
	if baseBacking[0].Name != "id" {
		t.Fatalf("base slice was mutated: got %q, want %q", baseBacking[0].Name, "id")
	}
	if len(baseBacking) != 2 {
		t.Fatalf("base slice len changed: got %d, want 2", len(baseBacking))
	}
	fullBacking := baseBacking[:cap(baseBacking)]
	if fullBacking[2].Name != "" {
		t.Fatalf("base slice spare capacity was overwritten: got %q", fullBacking[2].Name)
	}
}

func TestFieldsOfWithUnregisteredExtendsReturnsOwnOnly(t *testing.T) {
	m := testExtendsModel{
		extends: "test.UnregisteredBase",
		fields: []Field{
			StringField("extra"),
		},
	}

	got := FieldsOf(m)
	if len(got) != 1 || got[0].Name != "extra" {
		t.Fatalf("FieldsOf(unregistered) = %v, want [extra]", fieldNames(got))
	}
}

func TestRegisterExtendableFieldsPanicsOnDuplicate(t *testing.T) {
	const name = "test.DuplicateBase"
	cleanupExtendableRegistration(t, name)

	RegisterExtendableFields(name, func() []Field {
		return []Field{Int64Field("id", Primary())}
	})

	defer func() {
		if r := recover(); r == nil {
			t.Fatalf("expected panic when registering %q twice, got none", name)
		}
	}()

	RegisterExtendableFields(name, func() []Field {
		return []Field{Int64Field("id", Primary())}
	})
}

func TestVisibilityFieldNamesIncludeExtendedBase(t *testing.T) {
	const name = "test.VisibilityBase"
	cleanupExtendableRegistration(t, name)

	RegisterExtendableFields(name, func() []Field {
		return []Field{
			Int64Field("id", Primary()),
			StringField("password", WriteOnly()),
			StringField("internal_token", OperationOnly()),
		}
	})

	m := testExtendsModel{
		extends: name,
		fields: []Field{
			StringField("department"),
		},
	}

	nonSer := NonSerializableFieldNames(m)
	if !slices.Contains(nonSer, "password") {
		t.Fatalf("NonSerializableFieldNames(extending) = %v, want it to contain %q", nonSer, "password")
	}

	opOnly := OperationOnlyFieldNames(m)
	if !slices.Contains(opOnly, "internal_token") {
		t.Fatalf("OperationOnlyFieldNames(extending) = %v, want it to contain %q", opOnly, "internal_token")
	}
}

func fieldNames(fields []Field) []string {
	names := make([]string, len(fields))
	for i, f := range fields {
		names[i] = f.Name
	}
	return names
}
