package admin

import (
	"testing"

	"github.com/gosaz-dev/gosaz/admin/core"
	identitymodels "github.com/gosaz-dev/gosaz/identity/models"
	"github.com/gosaz-dev/gosaz/orm"
	"github.com/gosaz-dev/gosaz/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type validateTestArticle struct {
	schema.BaseSchema
	ID       int64  `db:"id" json:"id"`
	Title    string `db:"title" json:"title"`
	Body     string `db:"body" json:"body"`
	Status   string `db:"status" json:"status"`
	Price    int64  `db:"price" json:"price"`
	AuthorID int64  `db:"author_id" json:"author_id"`
}

func (validateTestArticle) Meta() schema.Meta {
	return schema.Meta{TableName: "validate_test_articles"}
}

func (validateTestArticle) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("title", schema.Required()),
		schema.TextField("body"),
		schema.StringField("status"),
		schema.Int64Field("price"),
		schema.Int64Field("author_id"),
	}
}

func (validateTestArticle) Relations() []schema.Relation {
	return []schema.Relation{
		schema.ForeignKeyField("author", "authors"),
		schema.ManyToManyField("tags", "tags"),
	}
}

func (a validateTestArticle) Summary() string     { return a.Title }
func (a *validateTestArticle) PtrSummary() string { return a.Title }
func (a *validateTestArticle) FullName() string   { return a.Title }

func TestValidateConfig(t *testing.T) {
	articleSchema := validateTestArticle{}

	tests := []struct {
		name     string
		cfg      *core.Config[validateTestArticle]
		wantErrs []string
	}{
		{
			name: "nil config is valid",
			cfg:  nil,
		},
		{
			name: "empty config is valid",
			cfg:  &core.Config[validateTestArticle]{},
		},
		{
			name: "fully valid config with fieldsets",
			cfg: &core.Config[validateTestArticle]{
				ListDisplay: []core.FieldOf[validateTestArticle]{
					orm.NewModelField[validateTestArticle, int64]("id", "validate_test_articles"),
					Name[validateTestArticle]("title"),
					Name[validateTestArticle]("author"),
					Computed[validateTestArticle]("Summary"),
					Computed[validateTestArticle]("PtrSummary"),
				},
				ListDisplayLinks:    []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("title"), Computed[validateTestArticle]("Summary")},
				ListFilter:          []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("status"), Name[validateTestArticle]("author")},
				SearchFields:        []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("title"), Name[validateTestArticle]("body")},
				Ordering:            []core.FieldOf[validateTestArticle]{Desc[validateTestArticle](Name[validateTestArticle]("title")), Name[validateTestArticle]("author__name")},
				SortableBy:          []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("id"), Name[validateTestArticle]("pk"), Name[validateTestArticle]("status")},
				ListSelectRelated:   []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("author")},
				ListPrefetchRelated: []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("tags")},
				Exclude:             []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("body")},
				ReadOnlyFields:      []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("id"), Name[validateTestArticle]("Summary")},
				OperationOnlyFields: []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("status")},
				RawIDFields:         []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("author")},
				AutocompleteFields:  []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("tags")},
				Fieldsets: []core.Fieldset[validateTestArticle]{
					NewFieldset[validateTestArticle]("Main", Name[validateTestArticle]("title"), Name[validateTestArticle]("Summary")),
				},
				InlineRelations: map[string]core.InlineRelationConfig{
					"tags": {Type: InlineTypeManyToMany},
					"comments": {
						Type:         InlineTypeOneToMany,
						RelatedModel: "Comment",
						RelatedField: "article_id",
					},
				},
			},
		},
		{
			name: "valid config with Fields instead of Fieldsets",
			cfg: &core.Config[validateTestArticle]{
				Fields:  []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("title"), Name[validateTestArticle]("status")},
				Exclude: []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("body")},
			},
		},
		{
			name: "unknown field in ListDisplay",
			cfg: &core.Config[validateTestArticle]{
				ListDisplay: []core.FieldOf[validateTestArticle]{orm.NewModelField[validateTestArticle, string]("bogus", "validate_test_articles")},
			},
			wantErrs: []string{`admin config for validateTestArticle: ListDisplay: unknown field "bogus"`},
		},
		{
			name: "unknown field in ListDisplayLinks",
			cfg: &core.Config[validateTestArticle]{
				ListDisplayLinks: []core.FieldOf[validateTestArticle]{orm.NewModelField[validateTestArticle, string]("bogus", "validate_test_articles")},
			},
			wantErrs: []string{`admin config for validateTestArticle: ListDisplayLinks: unknown field "bogus"`},
		},
		{
			name: "unknown field in ListFilter",
			cfg: &core.Config[validateTestArticle]{
				ListFilter: []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("bogus")},
			},
			wantErrs: []string{`admin config for validateTestArticle: ListFilter: unknown field "bogus"`},
		},
		{
			name: "unknown field in SearchFields",
			cfg: &core.Config[validateTestArticle]{
				SearchFields: []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("bogus")},
			},
			wantErrs: []string{`admin config for validateTestArticle: SearchFields: unknown field "bogus"`},
		},
		{
			name: "unknown field in Ordering",
			cfg: &core.Config[validateTestArticle]{
				Ordering: []core.FieldOf[validateTestArticle]{Desc[validateTestArticle](Name[validateTestArticle]("bogus"))},
			},
			wantErrs: []string{`admin config for validateTestArticle: Ordering: unknown field "-bogus"`},
		},
		{
			name: "unknown field in SortableBy",
			cfg: &core.Config[validateTestArticle]{
				SortableBy: []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("bogus")},
			},
			wantErrs: []string{`admin config for validateTestArticle: SortableBy: unknown or unsortable field "bogus"`},
		},
		{
			name: "unknown field in ListSelectRelated",
			cfg: &core.Config[validateTestArticle]{
				ListSelectRelated: []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("bogus")},
			},
			wantErrs: []string{`admin config for validateTestArticle: ListSelectRelated: unknown field "bogus"`},
		},
		{
			name: "unknown field in ListPrefetchRelated",
			cfg: &core.Config[validateTestArticle]{
				ListPrefetchRelated: []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("bogus")},
			},
			wantErrs: []string{`admin config for validateTestArticle: ListPrefetchRelated: unknown field "bogus"`},
		},
		{
			name: "unknown field in Fields",
			cfg: &core.Config[validateTestArticle]{
				Fields: []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("bogus")},
			},
			wantErrs: []string{`admin config for validateTestArticle: Fields: unknown field "bogus"`},
		},
		{
			name: "unknown field in Exclude",
			cfg: &core.Config[validateTestArticle]{
				Exclude: []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("bogus")},
			},
			wantErrs: []string{`admin config for validateTestArticle: Exclude: unknown field "bogus"`},
		},
		{
			name: "unknown field in ReadOnlyFields",
			cfg: &core.Config[validateTestArticle]{
				ReadOnlyFields: []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("bogus")},
			},
			wantErrs: []string{`admin config for validateTestArticle: ReadOnlyFields: unknown field "bogus"`},
		},
		{
			name: "unknown field in OperationOnlyFields",
			cfg: &core.Config[validateTestArticle]{
				OperationOnlyFields: []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("bogus")},
			},
			wantErrs: []string{`admin config for validateTestArticle: OperationOnlyFields: unknown field "bogus"`},
		},
		{
			name: "unknown field in RawIDFields",
			cfg: &core.Config[validateTestArticle]{
				RawIDFields: []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("bogus")},
			},
			wantErrs: []string{`admin config for validateTestArticle: RawIDFields: unknown field "bogus"`},
		},
		{
			name: "unknown field in AutocompleteFields",
			cfg: &core.Config[validateTestArticle]{
				AutocompleteFields: []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("bogus")},
			},
			wantErrs: []string{`admin config for validateTestArticle: AutocompleteFields: unknown field "bogus"`},
		},
		{
			name: "unknown field in Fieldsets",
			cfg: &core.Config[validateTestArticle]{
				Fieldsets: []core.Fieldset[validateTestArticle]{
					NewFieldset[validateTestArticle]("Main", Name[validateTestArticle]("title"), Name[validateTestArticle]("bogus")),
				},
			},
			wantErrs: []string{`admin config for validateTestArticle: Fieldsets[0].Fields: unknown field "bogus"`},
		},
		{
			name: "unknown key in InlineRelations",
			cfg: &core.Config[validateTestArticle]{
				InlineRelations: map[string]core.InlineRelationConfig{
					"bogus": {},
				},
			},
			wantErrs: []string{`admin config for validateTestArticle: InlineRelations: unknown field "bogus"`},
		},
		{
			name: "plain field in ListSelectRelated is rejected",
			cfg: &core.Config[validateTestArticle]{
				ListSelectRelated: []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("title")},
			},
			wantErrs: []string{`admin config for validateTestArticle: ListSelectRelated: "title" is not a relation`},
		},
		{
			name: "plain field in ListPrefetchRelated is rejected",
			cfg: &core.Config[validateTestArticle]{
				ListPrefetchRelated: []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("title")},
			},
			wantErrs: []string{`admin config for validateTestArticle: ListPrefetchRelated: "title" is not a relation`},
		},
		{
			name: "plain field in RawIDFields is rejected",
			cfg: &core.Config[validateTestArticle]{
				RawIDFields: []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("title")},
			},
			wantErrs: []string{`admin config for validateTestArticle: RawIDFields: "title" is not a relation`},
		},
		{
			name: "plain field in AutocompleteFields is rejected",
			cfg: &core.Config[validateTestArticle]{
				AutocompleteFields: []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("title")},
			},
			wantErrs: []string{`admin config for validateTestArticle: AutocompleteFields: "title" is not a relation`},
		},
		{
			name: "plain field in InlineRelations is rejected",
			cfg: &core.Config[validateTestArticle]{
				InlineRelations: map[string]core.InlineRelationConfig{
					"title": {},
				},
			},
			wantErrs: []string{`admin config for validateTestArticle: InlineRelations: "title" is not a relation`},
		},
		{
			name: "method accepted in ListDisplay",
			cfg: &core.Config[validateTestArticle]{
				ListDisplay: []core.FieldOf[validateTestArticle]{
					orm.NewModelField[validateTestArticle, string]("Summary", "validate_test_articles"),
					orm.NewModelField[validateTestArticle, string]("PtrSummary", "validate_test_articles"),
					orm.NewModelField[validateTestArticle, string]("full_name", "validate_test_articles"),
				},
			},
		},
		{
			name: "missing method rejected in ListDisplay",
			cfg: &core.Config[validateTestArticle]{
				ListDisplay: []core.FieldOf[validateTestArticle]{
					orm.NewModelField[validateTestArticle, string]("NoSuchMethod", "validate_test_articles"),
				},
			},
			wantErrs: []string{`admin config for validateTestArticle: ListDisplay: unknown field "NoSuchMethod"`},
		},
		{
			name: "method rejected in SearchFields",
			cfg: &core.Config[validateTestArticle]{
				SearchFields: []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("Summary")},
			},
			wantErrs: []string{`admin config for validateTestArticle: SearchFields: unknown field "Summary"`},
		},
		{
			name: "descending field accepted in Ordering",
			cfg: &core.Config[validateTestArticle]{
				Ordering: []core.FieldOf[validateTestArticle]{Desc[validateTestArticle](Name[validateTestArticle]("title"))},
			},
		},
		{
			name: "Fields and Exclude conflict",
			cfg: &core.Config[validateTestArticle]{
				Fields:  []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("title"), Name[validateTestArticle]("status")},
				Exclude: []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("title")},
			},
			wantErrs: []string{`admin config for validateTestArticle: "title" is in both Fields and Exclude`},
		},
		{
			name: "duplicate in list",
			cfg: &core.Config[validateTestArticle]{
				ListDisplay: []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("title"), Name[validateTestArticle]("title")},
			},
			wantErrs: []string{`admin config for validateTestArticle: ListDisplay: duplicate "title"`},
		},
		{
			name: "Fieldsets and Fields both set",
			cfg: &core.Config[validateTestArticle]{
				Fields: []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("title")},
				Fieldsets: []core.Fieldset[validateTestArticle]{
					NewFieldset[validateTestArticle]("Main", Name[validateTestArticle]("title")),
				},
			},
			wantErrs: []string{`admin config for validateTestArticle: Fieldsets and Fields are both set; use one`},
		},
		{
			name: "multiple problems reported in one error",
			cfg: &core.Config[validateTestArticle]{
				ListDisplay:  []core.FieldOf[validateTestArticle]{orm.NewModelField[validateTestArticle, string]("missing_col", "validate_test_articles")},
				SearchFields: []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("title"), Name[validateTestArticle]("title")},
				RawIDFields:  []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("title")},
				Fields:       []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("title")},
				Exclude:      []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("title")},
				Fieldsets: []core.Fieldset[validateTestArticle]{
					NewFieldset[validateTestArticle]("Main", Name[validateTestArticle]("title")),
				},
			},
			wantErrs: []string{
				`admin config for validateTestArticle: ListDisplay: unknown field "missing_col"`,
				`admin config for validateTestArticle: SearchFields: duplicate "title"`,
				`admin config for validateTestArticle: RawIDFields: "title" is not a relation`,
				`admin config for validateTestArticle: "title" is in both Fields and Exclude`,
				`admin config for validateTestArticle: Fieldsets and Fields are both set; use one`,
			},
		},
		{
			name: "SearchFields accepts relation lookup path",
			cfg: &core.Config[validateTestArticle]{
				SearchFields: []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("author__name")},
			},
		},
		{
			name: "SearchFields rejects lookup path on plain field",
			cfg: &core.Config[validateTestArticle]{
				SearchFields: []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("title__x")},
			},
			wantErrs: []string{`admin config for validateTestArticle: SearchFields: "title__x": "title" is not a relation`},
		},
		{
			name: "SearchFields rejects lookup path on unknown field",
			cfg: &core.Config[validateTestArticle]{
				SearchFields: []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("bogus__x")},
			},
			wantErrs: []string{`admin config for validateTestArticle: SearchFields: unknown field "bogus__x"`},
		},
		{
			name: "ListFilter accepts field with lookup suffix",
			cfg: &core.Config[validateTestArticle]{
				ListFilter: []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("price__gte")},
			},
		},
		{
			name: "ListFilter accepts relation lookup path with lookup suffix",
			cfg: &core.Config[validateTestArticle]{
				ListFilter: []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("author__name__icontains")},
			},
		},
		{
			name: "ListFilter rejects lookup path on plain field",
			cfg: &core.Config[validateTestArticle]{
				ListFilter: []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("title__x")},
			},
			wantErrs: []string{`admin config for validateTestArticle: ListFilter: "title__x": "title" is not a relation`},
		},
		{
			name: "ListDisplay accepts core.Computed column without lookup",
			cfg: &core.Config[validateTestArticle]{
				ListDisplay: []core.FieldOf[validateTestArticle]{core.Computed[validateTestArticle]("anything")},
			},
		},
		{
			name: "ListDisplay rejects duplicate core.Computed column",
			cfg: &core.Config[validateTestArticle]{
				ListDisplay: []core.FieldOf[validateTestArticle]{core.Computed[validateTestArticle]("anything"), core.Computed[validateTestArticle]("anything")},
			},
			wantErrs: []string{`admin config for validateTestArticle: ListDisplay: duplicate "anything"`},
		},
		{
			name: "ListDisplayLinks accepts core.Computed column without lookup",
			cfg: &core.Config[validateTestArticle]{
				ListDisplayLinks: []core.FieldOf[validateTestArticle]{core.Computed[validateTestArticle]("anything")},
			},
		},
		{
			name: "ReadOnlyFields accepts snake_case method name",
			cfg: &core.Config[validateTestArticle]{
				ReadOnlyFields: []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("full_name")},
			},
		},
		{
			name: "Fieldsets accepts snake_case method name",
			cfg: &core.Config[validateTestArticle]{
				Fieldsets: []core.Fieldset[validateTestArticle]{
					NewFieldset[validateTestArticle]("Main", Name[validateTestArticle]("title"), Name[validateTestArticle]("full_name")),
				},
			},
		},
		{
			name: "Fields rejects relation lookup path",
			cfg: &core.Config[validateTestArticle]{
				Fields: []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("author__name")},
			},
			wantErrs: []string{`admin config for validateTestArticle: Fields: unknown field "author__name"`},
		},
		{
			name: "Exclude rejects relation lookup path",
			cfg: &core.Config[validateTestArticle]{
				Exclude: []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("author__name")},
			},
			wantErrs: []string{`admin config for validateTestArticle: Exclude: unknown field "author__name"`},
		},
		{
			name: "OperationOnlyFields rejects relation lookup path",
			cfg: &core.Config[validateTestArticle]{
				OperationOnlyFields: []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("author__name")},
			},
			wantErrs: []string{`admin config for validateTestArticle: OperationOnlyFields: unknown field "author__name"`},
		},
		{
			name: "Ordering rejects lookup path on plain field",
			cfg: &core.Config[validateTestArticle]{
				Ordering: []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("title__bogus")},
			},
			wantErrs: []string{`admin config for validateTestArticle: Ordering: "title__bogus": "title" is not a relation`},
		},
		{
			name: "Ordering rejects descending lookup path on plain field",
			cfg: &core.Config[validateTestArticle]{
				Ordering: []core.FieldOf[validateTestArticle]{Desc[validateTestArticle](Name[validateTestArticle]("title__bogus"))},
			},
			wantErrs: []string{`admin config for validateTestArticle: Ordering: "-title__bogus": "title" is not a relation`},
		},
		{
			name: "Ordering rejects trailing lookup separator",
			cfg: &core.Config[validateTestArticle]{
				Ordering: []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("author__")},
			},
			wantErrs: []string{`admin config for validateTestArticle: Ordering: invalid lookup path "author__"`},
		},
		{
			name: "Ordering rejects empty middle lookup segment",
			cfg: &core.Config[validateTestArticle]{
				Ordering: []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("author____name")},
			},
			wantErrs: []string{`admin config for validateTestArticle: Ordering: invalid lookup path "author____name"`},
		},
		{
			name: "Ordering rejects leading lookup separator",
			cfg: &core.Config[validateTestArticle]{
				Ordering: []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("__name")},
			},
			wantErrs: []string{`admin config for validateTestArticle: Ordering: invalid lookup path "__name"`},
		},
		{
			name: "Ordering accepts plain field and relation lookup path",
			cfg: &core.Config[validateTestArticle]{
				Ordering: []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("title"), Desc[validateTestArticle](Name[validateTestArticle]("author__name"))},
			},
		},
		{
			name: "SortableBy accepts id, pk, and safe schema fields",
			cfg: &core.Config[validateTestArticle]{
				SortableBy: []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("id"), Name[validateTestArticle]("pk"), Name[validateTestArticle]("title"), Name[validateTestArticle]("price")},
			},
		},
		{
			name: "SortableBy rejects leading dash",
			cfg: &core.Config[validateTestArticle]{
				SortableBy: []core.FieldOf[validateTestArticle]{Desc[validateTestArticle](Name[validateTestArticle]("status"))},
			},
			wantErrs: []string{`admin config for validateTestArticle: SortableBy: unknown or unsortable field "-status"`},
		},
		{
			name: "SortableBy rejects relation lookup path",
			cfg: &core.Config[validateTestArticle]{
				SortableBy: []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("author__name")},
			},
			wantErrs: []string{`admin config for validateTestArticle: SortableBy: unknown or unsortable field "author__name"`},
		},
		{
			name: "SortableBy rejects relation name not in schema fields",
			cfg: &core.Config[validateTestArticle]{
				SortableBy: []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("author")},
			},
			wantErrs: []string{`admin config for validateTestArticle: SortableBy: unknown or unsortable field "author"`},
		},
		{
			name: "SortableBy rejects duplicate",
			cfg: &core.Config[validateTestArticle]{
				SortableBy: []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("title"), Name[validateTestArticle]("title")},
			},
			wantErrs: []string{`admin config for validateTestArticle: SortableBy: duplicate "title"`},
		},
		{
			name: "ListDisplay rejects empty Computed name",
			cfg: &core.Config[validateTestArticle]{
				ListDisplay: []core.FieldOf[validateTestArticle]{Computed[validateTestArticle]("")},
			},
			wantErrs: []string{`admin config for validateTestArticle: ListDisplay: empty field name`},
		},
		{
			name: "ListDisplayLinks rejects empty Computed name",
			cfg: &core.Config[validateTestArticle]{
				ListDisplayLinks: []core.FieldOf[validateTestArticle]{Computed[validateTestArticle]("")},
			},
			wantErrs: []string{`admin config for validateTestArticle: ListDisplayLinks: empty field name`},
		},
		{
			name: "Fields rejects empty field name",
			cfg: &core.Config[validateTestArticle]{
				Fields: []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("")},
			},
			wantErrs: []string{`admin config for validateTestArticle: Fields: empty field name`},
		},
		{
			name: "ListDisplay rejects nil entry",
			cfg: &core.Config[validateTestArticle]{
				ListDisplay: []core.FieldOf[validateTestArticle]{nil},
			},
			wantErrs: []string{`admin config for validateTestArticle: ListDisplay: empty field name`},
		},
		{
			name: "Ordering rejects nil and Desc(nil)",
			cfg: &core.Config[validateTestArticle]{
				Ordering: []core.FieldOf[validateTestArticle]{nil, Desc[validateTestArticle](nil)},
			},
			wantErrs: []string{
				`admin config for validateTestArticle: Ordering: unknown field ""`,
				`admin config for validateTestArticle: Ordering: duplicate ""`,
			},
		},
		{
			name: "Ordering rejects double Desc",
			cfg: &core.Config[validateTestArticle]{
				Ordering: []core.FieldOf[validateTestArticle]{Desc[validateTestArticle](Desc[validateTestArticle](Name[validateTestArticle]("title")))},
			},
			wantErrs: []string{`admin config for validateTestArticle: Ordering: unknown field "--title"`},
		},
		{
			name: "ListSelectRelated rejects nil entry",
			cfg: &core.Config[validateTestArticle]{
				ListSelectRelated: []core.FieldOf[validateTestArticle]{nil},
			},
			wantErrs: []string{`admin config for validateTestArticle: ListSelectRelated: unknown field ""`},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := validateConfig(tc.cfg, articleSchema)
			if len(tc.wantErrs) == 0 {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			msg := err.Error()
			for _, want := range tc.wantErrs {
				assert.Contains(t, msg, want)
			}
		})
	}
}

func TestRegisterWithSite_ValidatesConfigBeforeRegistering(t *testing.T) {
	site := NewSite("validate-test")

	_, err := RegisterWithSite(site, &core.Config[validateTestArticle]{
		ListDisplay: []core.FieldOf[validateTestArticle]{orm.NewModelField[validateTestArticle, string]("does_not_exist", "validate_test_articles")},
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), `admin config for validateTestArticle: ListDisplay: unknown field "does_not_exist"`)
	assert.Empty(t, site.GetRegistry().GetAll(), "invalid config must not register the model")

	registered, err := RegisterWithSite(site, &core.Config[validateTestArticle]{
		ListDisplay: []core.FieldOf[validateTestArticle]{Name[validateTestArticle]("title"), Computed[validateTestArticle]("Summary")},
		Ordering:    []core.FieldOf[validateTestArticle]{Desc[validateTestArticle](Name[validateTestArticle]("title"))},
	})
	require.NoError(t, err)
	require.NotNil(t, registered)
	assert.Len(t, site.GetRegistry().GetAll(), 1)
}

type unsafeFieldSchema struct {
	schema.BaseSchema
}

func (unsafeFieldSchema) Meta() schema.Meta {
	return schema.Meta{TableName: "unsafe_field_models"}
}

func (unsafeFieldSchema) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("bad-field"),
		schema.StringField("good_field"),
	}
}

func TestValidateConfig_SortableByRejectsUnsafeSchemaField(t *testing.T) {
	err := validateConfig(&core.Config[unsafeFieldSchema]{
		SortableBy: []core.FieldOf[unsafeFieldSchema]{Name[unsafeFieldSchema]("bad-field")},
	}, unsafeFieldSchema{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), `admin config for unsafeFieldSchema: SortableBy: unknown or unsortable field "bad-field"`)

	err = validateConfig(&core.Config[unsafeFieldSchema]{
		SortableBy: []core.FieldOf[unsafeFieldSchema]{Name[unsafeFieldSchema]("id"), Name[unsafeFieldSchema]("pk"), Name[unsafeFieldSchema]("good_field")},
	}, unsafeFieldSchema{})
	require.NoError(t, err)
}

type validateTestExtUser struct {
	identitymodels.User
	Phone *string `db:"phone" json:"phone"`
}

func (validateTestExtUser) Meta() schema.Meta {
	return schema.Meta{
		TableName: "users",
		Extends:   schema.ExtendsIdentityUser,
	}
}

func (validateTestExtUser) Fields() []schema.Field {
	return []schema.Field{
		schema.StringField("phone"),
	}
}

func TestValidateConfig_ExtendedIdentityUserIncludesBaseFields(t *testing.T) {
	err := validateConfig(&core.Config[validateTestExtUser]{
		ListDisplay: []core.FieldOf[validateTestExtUser]{
			orm.NewModelField[validateTestExtUser, string]("email", "users"),
			orm.NewModelField[validateTestExtUser, string]("phone", "users"),
		},
	}, validateTestExtUser{})
	require.NoError(t, err)
}
