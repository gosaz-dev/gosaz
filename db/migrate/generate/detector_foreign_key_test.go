package generate

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/gosaz-dev/gosaz/codegen"
	"github.com/gosaz-dev/gosaz/db/migrate/core"
)

const foreignKeyModelsSrc = `package models

import "github.com/gosaz-dev/gosaz/schema"

type Project struct{ schema.BaseSchema }

func (Project) Fields() []schema.Field {
	return []schema.Field{schema.Int64Field("id", schema.Primary(), schema.AutoIncrement())}
}

func (Project) Meta() schema.Meta { return schema.Meta{TableName: "projects"} }

type Task struct{ schema.BaseSchema }

func (Task) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.Int64Field("project_id", schema.Required()),
	}
}

func (Task) Meta() schema.Meta { return schema.Meta{TableName: "tasks"} }

func (Task) Relations() []schema.Relation {
	return []schema.Relation{
		schema.ForeignKeyField("project_id", "Project", schema.OnDelete(schema.CascadeCASCADE)),
	}
}
`

// TestDetector_ParsedRelationsAddForeignKeys parses a model that declares a
// foreign key with schema.ForeignKeyField. The new table's migration must add
// the constraint; the parser used to record the relation as "ForeignKeyField",
// which the detector ignored, so no constraint was generated.
func TestDetector_ParsedRelationsAddForeignKeys(t *testing.T) {
	path := filepath.Join(t.TempDir(), "models.go")
	require.NoError(t, os.WriteFile(path, []byte(foreignKeyModelsSrc), 0o644))
	defs, err := generator.NewASTParser().ParseFile(path)
	require.NoError(t, err)

	changes, err := NewDetector().DetectChanges(defs, nil)
	require.NoError(t, err)

	var fks []*core.AddForeignKey
	for _, change := range changes {
		if fk, ok := change.(*core.AddForeignKey); ok {
			fks = append(fks, fk)
		}
	}
	require.Len(t, fks, 1)
	assert.Equal(t, "tasks", fks[0].Table)
	assert.Equal(t, "project_id", fks[0].Relation.Name)
	assert.Equal(t, "projects", fks[0].TargetTable)
}

func TestDetector_OrdersCreateAndDropTablesByForeignKeys(t *testing.T) {
	// Alphabetically "alpha" < "middle" < "zebra", but alpha -> middle -> zebra
	// so parents must be created first (zebra, middle, alpha) and dropped last
	// (alpha, middle, zebra). "independent" has no FKs and breaks ties alphabetically.
	src := `package models

import "github.com/gosaz-dev/gosaz/schema"

type Zebra struct{ schema.BaseSchema }
func (Zebra) Fields() []schema.Field {
	return []schema.Field{schema.Int64Field("id", schema.Primary(), schema.AutoIncrement())}
}
func (Zebra) Meta() schema.Meta { return schema.Meta{TableName: "zebra"} }

type Middle struct{ schema.BaseSchema }
func (Middle) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.Int64Field("zebra_id", schema.Required()),
	}
}
func (Middle) Meta() schema.Meta { return schema.Meta{TableName: "middle"} }
func (Middle) Relations() []schema.Relation {
	return []schema.Relation{schema.ForeignKeyField("zebra_id", "Zebra")}
}

type Alpha struct{ schema.BaseSchema }
func (Alpha) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.Int64Field("middle_id", schema.Required()),
	}
}
func (Alpha) Meta() schema.Meta { return schema.Meta{TableName: "alpha"} }
func (Alpha) Relations() []schema.Relation {
	return []schema.Relation{schema.ForeignKeyField("middle_id", "Middle")}
}

type Independent struct{ schema.BaseSchema }
func (Independent) Fields() []schema.Field {
	return []schema.Field{schema.Int64Field("id", schema.Primary(), schema.AutoIncrement())}
}
func (Independent) Meta() schema.Meta { return schema.Meta{TableName: "independent"} }
`
	path := filepath.Join(t.TempDir(), "models.go")
	require.NoError(t, os.WriteFile(path, []byte(src), 0o644))
	defs, err := generator.NewASTParser().ParseFile(path)
	require.NoError(t, err)

	// Up: create tables — referenced parents first, ties broken alphabetically.
	createChanges, err := NewDetector().DetectChanges(defs, nil)
	require.NoError(t, err)
	var created []string
	for _, ch := range createChanges {
		if ct, ok := ch.(*core.CreateTable); ok {
			created = append(created, ct.TableName())
		}
	}
	assert.Equal(t, []string{"independent", "zebra", "middle", "alpha"}, created)

	// Up: drop all tables — referencing children first, ties broken alphabetically.
	dropChanges, err := NewDetector().DetectChanges(nil, defs)
	require.NoError(t, err)
	var dropped []string
	for _, ch := range dropChanges {
		if dt, ok := ch.(*core.DropTable); ok {
			dropped = append(dropped, dt.Table)
		}
	}
	assert.Equal(t, []string{"alpha", "independent", "middle", "zebra"}, dropped)
}
