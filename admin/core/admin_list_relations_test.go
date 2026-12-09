package core

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/gosaz-dev/gosaz/db"
	"github.com/gosaz-dev/gosaz/orm"
	"github.com/gosaz-dev/gosaz/schema"
	"github.com/stretchr/testify/require"
)

type listAuthor struct {
	schema.BaseSchema
	ID   int64  `db:"id"`
	Name string `db:"name"`
}

func (listAuthor) Meta() schema.Meta { return schema.Meta{TableName: "list_authors"} }

func (listAuthor) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("name"),
	}
}

type listArticle struct {
	schema.BaseSchema
	ID        int64        `db:"id"`
	AuthorID  int64        `db:"author_id"`
	Author    *listAuthor  `db:"-"`
	Reviewers []listAuthor `db:"-"`
}

func (listArticle) Meta() schema.Meta { return schema.Meta{TableName: "list_articles"} }

func (listArticle) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.Int64Field("author_id"),
	}
}

func (listArticle) Relations() []schema.Relation {
	return []schema.Relation{
		schema.ForeignKeyField("Author", "listAuthor"),
		schema.ManyToManyField("Reviewers", "listAuthor", schema.Through("list_article_reviewers")),
	}
}

func TestListObjects_LoadsConfiguredRelationsForPage(t *testing.T) {
	ctx := context.Background()
	database, err := db.NewDB(filepath.Join(t.TempDir(), "list_relations.sqlite"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close() })

	_, err = database.Exec(`
		CREATE TABLE list_authors (id INTEGER PRIMARY KEY, name TEXT);
		CREATE TABLE list_articles (id INTEGER PRIMARY KEY, author_id INTEGER);
		CREATE TABLE list_article_reviewers (list_article_id INTEGER, list_author_id INTEGER);
		INSERT INTO list_authors VALUES (1, 'Ada'), (2, 'Grace'), (3, 'Linus');
		INSERT INTO list_articles VALUES (1, 1), (2, 3);
		INSERT INTO list_article_reviewers VALUES (1, 2), (2, 3);
	`)
	require.NoError(t, err)

	_, err = orm.NewManagerWithDB[listAuthor]("list_authors", database)
	require.NoError(t, err)
	manager, err := orm.NewManagerWithDB[listArticle]("list_articles", database)
	require.NoError(t, err)
	admin, err := NewAdmin(listArticle{}, manager, &Config[listArticle]{
		ListSelectRelated:   []FieldOf[listArticle]{Name[listArticle]("Author")},
		ListPrefetchRelated: []FieldOf[listArticle]{Name[listArticle]("Reviewers")},
		Ordering:            []FieldOf[listArticle]{Name[listArticle]("id")},
	})
	require.NoError(t, err)

	result, err := admin.ListObjects(ctx, ListParams{PageSize: 1})
	require.NoError(t, err)
	require.EqualValues(t, 2, result.Count)
	rows := result.Results.([]*listArticle)
	require.Len(t, rows, 1)
	require.NotNil(t, rows[0].Author)
	require.Equal(t, "Ada", rows[0].Author.Name)
	require.Len(t, rows[0].Reviewers, 1)
	require.Equal(t, "Grace", rows[0].Reviewers[0].Name)
}
