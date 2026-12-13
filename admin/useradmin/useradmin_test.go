package useradmin_test

import (
	"context"
	"testing"

	"github.com/gosaz-dev/gosaz/admin"
	"github.com/gosaz-dev/gosaz/admin/useradmin"
	identitymodels "github.com/gosaz-dev/gosaz/identity/models"
	"github.com/gosaz-dev/gosaz/orm"
	"github.com/gosaz-dev/gosaz/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type extUser struct {
	identitymodels.User
	Phone *string `db:"phone2"`
}

func (extUser) Meta() schema.Meta {
	return schema.Meta{
		TableName: "users",
		Extends:   schema.ExtendsIdentityUser,
	}
}

func (extUser) Fields() []schema.Field {
	return []schema.Field{
		schema.StringField("phone2", schema.Optional()),
	}
}

func TestRegisterIdentityUserOnIsolatedSite(t *testing.T) {
	site := admin.NewSite("useradmin-test")
	registered, err := admin.RegisterWithSite(site, useradmin.Config[identitymodels.User]())
	require.NoError(t, err)
	require.NotNil(t, registered)
	assert.Len(t, site.GetRegistry().GetAll(), 1)
}

func TestRegisterExtendedUserOnIsolatedSite(t *testing.T) {
	site := admin.NewSite("useradmin-ext-test")
	registered, err := admin.RegisterWithSite(site, useradmin.Config[extUser]())
	require.NoError(t, err)
	require.NotNil(t, registered)
	assert.Len(t, site.GetRegistry().GetAll(), 1)
}

func TestConfigExcludesPassword(t *testing.T) {
	cfg := useradmin.Config[identitymodels.User]()

	assert.Contains(t, admin.Paths(cfg.Exclude), "password")

	for _, f := range cfg.ListDisplay {
		assert.NotEqual(t, "password", f.Path(), "password must not appear in ListDisplay")
	}
	for _, f := range cfg.ListDisplayLinks {
		assert.NotEqual(t, "password", f.Path(), "password must not appear in ListDisplayLinks")
	}
	for _, f := range cfg.ListFilter {
		assert.NotEqual(t, "password", f.Path(), "password must not appear in ListFilter")
	}
	for _, f := range cfg.SearchFields {
		assert.NotEqual(t, "password", f.Path(), "password must not appear in SearchFields")
	}
	for _, f := range cfg.Ordering {
		assert.NotEqual(t, "password", f.Path(), "password must not appear in Ordering")
	}
	for _, fs := range cfg.Fieldsets {
		assert.NotContains(t, admin.Paths(fs.Fields), "password", "password must not appear in Fieldset %q", fs.Name)
	}
}

func TestAddPermissionIsAlwaysFalse(t *testing.T) {
	site := admin.NewSite("useradmin-perm-test")
	registered, err := admin.RegisterWithSite(site, useradmin.Config[identitymodels.User]())
	require.NoError(t, err)

	ctx := context.Background()
	superuser := &identitymodels.User{
		Username:    "root",
		IsActive:    true,
		IsStaff:     true,
		IsSuperuser: true,
	}

	assert.False(t, registered.HasAddPermission(ctx, nil))
	assert.False(t, registered.HasAddPermission(ctx, superuser))
}

func TestExtendedUserConfigCustomization(t *testing.T) {
	cfg := useradmin.Config[extUser]()
	cfg.ListDisplay = append(cfg.ListDisplay, orm.NewModelField[extUser, string]("phone2", "users"))
	cfg.Fieldsets = append(cfg.Fieldsets, admin.NewFieldset[extUser]("Contact", admin.Name[extUser]("phone2")))

	site := admin.NewSite("useradmin-ext-custom-test")
	registered, err := admin.RegisterWithSite(site, cfg)
	require.NoError(t, err)
	require.NotNil(t, registered)
	assert.Len(t, site.GetRegistry().GetAll(), 1)
}

type extUserWithoutTableName struct {
	identitymodels.User
	DisplayName *string `db:"display_name"`
}

func (extUserWithoutTableName) Meta() schema.Meta {
	return schema.Meta{Extends: schema.ExtendsIdentityUser}
}

func (extUserWithoutTableName) Fields() []schema.Field {
	return []schema.Field{
		schema.StringField("display_name", schema.Optional()),
	}
}

func TestRegisterExtendedUserWithoutTableNameUsesUsersTable(t *testing.T) {
	site := admin.NewSite("useradmin-ext-notable-test")
	registered, err := admin.RegisterWithSite(site, useradmin.Config[extUserWithoutTableName]())
	require.NoError(t, err)
	require.NotNil(t, registered)
	assert.Equal(t, "users", registered.ModelName())
	assert.Equal(t, "users", registered.ModelSchema().TableName)
}
