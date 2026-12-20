package core

import (
	"testing"

	"github.com/gosaz-dev/gosaz/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type registryQualifiedModel struct {
	schema.BaseSchema
	ID int64 `db:"id" json:"id"`
}

func (registryQualifiedModel) Meta() schema.Meta {
	return schema.Meta{TableName: "qualified_orders"}
}

func (registryQualifiedModel) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
	}
}

func TestRegistry_GetAndHasMatchPackageQualifiedModelType(t *testing.T) {
	reg := NewRegistry()
	adm, err := NewAdmin[registryQualifiedModel](registryQualifiedModel{}, nil, &Config[registryQualifiedModel]{})
	require.NoError(t, err)
	require.NoError(t, reg.Register(adm))

	for _, lookup := range []string{
		adm.ModelName(),
		"core.registryQualifiedModel",
		"CORE.REGISTRYQUALIFIEDMODEL",
		"registryQualifiedModel",
	} {
		got, err := reg.Get(lookup)
		require.NoError(t, err, "lookup=%q", lookup)
		assert.Equal(t, adm, got)
		assert.True(t, reg.Has(lookup), "Has(%q)", lookup)
	}
}
