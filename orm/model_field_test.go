package orm

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type modelFieldTestArticle struct {
	ID    int64  `db:"id"`
	Title string `db:"title"`
}

func TestModelField_PromotesFieldMethodsAndBindsModel(t *testing.T) {
	title := NewModelField[modelFieldTestArticle, string]("title", "articles")

	assert.Equal(t, "title", title.Path())
	assert.Equal(t, "articles", title.Table())

	// FieldModel binds the field to modelFieldTestArticle at compile time.
	var modelPtr *modelFieldTestArticle = title.FieldModel()
	assert.Nil(t, modelPtr)

	// Promoted query methods (Eq, etc.) continue to work as Expression values.
	var expr Expression = title.Eq("hello")
	require.NotNil(t, expr)
	sql, args, err := expr.ToSQL(NewSQLBuilder())
	require.NoError(t, err)
	assert.Equal(t, `"articles"."title" = $1`, sql)
	assert.Equal(t, []interface{}{"hello"}, args)
}
