package identity_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/gosaz-dev/gosaz/identity"
	identitymodels "github.com/gosaz-dev/gosaz/identity/models"
	"github.com/gosaz-dev/gosaz/orm"
	"github.com/gosaz-dev/gosaz/schema"
	"github.com/gosaz-dev/gosaz/stores/storestest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type extUser struct {
	identitymodels.User
	Phone *string `db:"phone" json:"phone"`
}

func (extUser) Fields() []schema.Field {
	return []schema.Field{
		schema.StringField("phone"),
	}
}

func (extUser) Meta() schema.Meta {
	return schema.Meta{
		TableName: "users",
		Extends:   schema.ExtendsIdentityUser,
	}
}

func TestExtendIdentityUser_ORMRoundTrip(t *testing.T) {
	ctx := context.Background()
	database := storestest.Open(t, "sqlite3", filepath.Join(t.TempDir(), "extend_user.db"))
	require.NoError(t, identity.Migrate(ctx, database))

	_, err := database.ExecContext(ctx, "ALTER TABLE users ADD COLUMN phone TEXT")
	require.NoError(t, err)

	mgr := orm.MustNewManager[extUser]("users").WithDB(database)

	phone := "+15550199"
	u := &extUser{
		User: identitymodels.User{
			Username: "alice",
			Email:    "alice@example.com",
			Password: "hashed-password-placeholder",
			IsActive: true,
		},
		Phone: &phone,
	}

	require.NoError(t, mgr.Create(ctx, u))
	require.NotZero(t, u.ID)

	got, err := mgr.Get(ctx, u.ID)
	require.NoError(t, err)
	assert.Equal(t, u.ID, got.ID)
	assert.Equal(t, "alice", got.Username)
	assert.Equal(t, "alice@example.com", got.Email)
	assert.Equal(t, "hashed-password-placeholder", got.Password)
	assert.True(t, got.IsActive)
	require.NotNil(t, got.Phone)
	assert.Equal(t, phone, *got.Phone)

	newPhone := "+15550200"
	got.FirstName = "Alice"
	got.Phone = &newPhone
	require.NoError(t, mgr.Update(ctx, got))

	updated, err := mgr.Get(ctx, u.ID)
	require.NoError(t, err)
	assert.Equal(t, "Alice", updated.FirstName)
	require.NotNil(t, updated.Phone)
	assert.Equal(t, newPhone, *updated.Phone)
}
