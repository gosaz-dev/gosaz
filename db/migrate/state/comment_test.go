package state

import (
	"testing"

	codegen "github.com/gosaz-dev/gosaz/codegen"
	"github.com/gosaz-dev/gosaz/db/migrate/core"
	"github.com/stretchr/testify/require"
)

func strPtr(s string) *string { return &s }

func TestApplyCommentsAndConvertToModelDefinitions(t *testing.T) {
	manager := NewInMemoryState()
	require.NoError(t, manager.Apply([]core.Change{
		&core.CreateTable{
			Table: &codegen.ModelDefinition{
				Name: "Article",
				Meta: codegen.MetaDefinition{TableName: "articles"},
				Fields: []codegen.FieldDefinition{
					{Name: "id", Type: "Int64Field", GoType: "int64", PrimaryKey: true, Required: true},
					{Name: "title", Type: "StringField", GoType: "string", Required: true},
				},
			},
		},
		&core.SetTableComment{Table: "articles", Comment: strPtr(`O'Reilly's "notes"`)},
		&core.SetColumnComment{Table: "articles", Column: "title", Comment: strPtr("Public headline")},
	}))

	defs := manager.GetState().ToModelDefinitions()
	require.Len(t, defs, 1)
	require.Equal(t, `O'Reilly's "notes"`, defs[0].Meta.TableComment)

	var titleField codegen.FieldDefinition
	for _, f := range defs[0].Fields {
		if f.Name == "title" {
			titleField = f
		}
	}
	require.Equal(t, "Public headline", titleField.Options[core.DBCommentOption])

	// Rename table and column preserve comments.
	require.NoError(t, manager.Apply([]core.Change{
		&core.RenameTable{OldName: "articles", NewName: "posts"},
		&core.RenameColumn{Table: "posts", OldName: "title", NewName: "headline"},
	}))
	posts := manager.GetState().Tables["posts"]
	require.NotNil(t, posts)
	require.Equal(t, `O'Reilly's "notes"`, posts.Comment)
	require.Equal(t, "Public headline", posts.Columns["headline"].Comment)

	// Clearing comments with nil removes them from state and converted options.
	require.NoError(t, manager.Apply([]core.Change{
		&core.SetTableComment{Table: "posts", Comment: nil},
		&core.SetColumnComment{Table: "posts", Column: "headline", Comment: nil},
	}))
	defsAfter := manager.GetState().ToModelDefinitions()
	require.Len(t, defsAfter, 1)
	require.Empty(t, defsAfter[0].Meta.TableComment)
	for _, f := range defsAfter[0].Fields {
		if f.Name == "headline" {
			_, has := f.Options[core.DBCommentOption]
			require.False(t, has)
		}
	}
}

func TestApplyCommentErrorsOnMissingTarget(t *testing.T) {
	manager := NewInMemoryState()
	require.ErrorContains(t, manager.Apply([]core.Change{
		&core.SetTableComment{Table: "missing", Comment: strPtr("x")},
	}), "does not exist")

	require.NoError(t, manager.Apply([]core.Change{
		&core.CreateTable{
			Table: &codegen.ModelDefinition{
				Name:   "Article",
				Meta:   codegen.MetaDefinition{TableName: "articles"},
				Fields: []codegen.FieldDefinition{{Name: "id", Type: "Int64Field", PrimaryKey: true}},
			},
		},
	}))
	require.ErrorContains(t, manager.Apply([]core.Change{
		&core.SetColumnComment{Table: "articles", Column: "missing", Comment: strPtr("x")},
	}), "does not exist")
}
