package core

import (
	"testing"

	"github.com/gosaz-dev/gosaz/orm"
	"github.com/stretchr/testify/assert"
)

type post struct {
	ID    int64
	Title string
	Body  string
}

type otherModel struct {
	Name string
}

func TestFieldOf_CompileTimeBindingAndHelpers(t *testing.T) {
	postTitle := orm.NewModelField[post, string]("title", "posts")
	postID := orm.NewModelField[post, int64]("id", "posts")
	_ = orm.NewModelField[otherModel, string]("name", "others")

	// Compile-time safety: referencing another model's field does not compile,
	// because orm.ModelField[otherModel, string].FieldModel() returns *otherModel
	// rather than *post:
	//   cfg.ListDisplay = []FieldOf[post]{orm.NewModelField[otherModel, string]("name", "others")}

	cfg := Config[post]{
		ListDisplay: []FieldOf[post]{
			postID,
			postTitle,
			Name[post]("body"),
			Computed[post]("Summary"),
		},
		Ordering: []FieldOf[post]{
			Desc[post](postID),
			postTitle,
		},
		Fieldsets: []Fieldset[post]{
			NewFieldset[post]("Main", postTitle, Name[post]("body")),
		},
	}

	assert.Equal(t, []string{"id", "title", "body", "Summary"}, Paths(cfg.ListDisplay))
	assert.Equal(t, []string{"-id", "title"}, Paths(cfg.Ordering))
	assert.Equal(t, []string{"title", "body"}, Paths(cfg.Fieldsets[0].Fields))

	assert.True(t, IsComputed(Computed[post]("Summary")))
	assert.False(t, IsComputed(Name[post]("body")))
	assert.False(t, IsComputed[post](postTitle))
	assert.False(t, IsComputed[post](nil))

	assert.Nil(t, Paths[post](nil))
	assert.Nil(t, Paths([]FieldOf[post]{}))
	assert.Nil(t, Desc[post](nil))
	assert.Equal(t, []string{"title", ""}, Paths([]FieldOf[post]{postTitle, nil}))
}
