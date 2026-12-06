package migrations

import (
	"context"
	"database/sql/driver"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/gosaz-dev/gosaz/db"
	"github.com/gosaz-dev/gosaz/orm"
	"github.com/gosaz-dev/gosaz/schema"
	"github.com/gosaz-dev/gosaz/tests/testhelpers"
)

type ShortCode string

func (v ShortCode) Value() (driver.Value, error) {
	return strings.ToUpper(string(v)), nil
}

func (v *ShortCode) Scan(src any) error {
	switch value := src.(type) {
	case string:
		*v = ShortCode(value)
	case []byte:
		*v = ShortCode(value)
	case nil:
		*v = ""
	default:
		return fmt.Errorf("cannot scan %T into ShortCode", src)
	}
	return nil
}

type typedDomainPost struct {
	schema.BaseSchema
	ID   int64      `db:"id"`
	Code ShortCode  `db:"code"`
	Alt  *ShortCode `db:"alt"`
}

func (typedDomainPost) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.TypedField[ShortCode]("code", "short_code", schema.Required()),
		schema.TypedField[ShortCode]("alt", "public.short_code", schema.Optional()),
	}
}

func (typedDomainPost) Meta() schema.Meta {
	return schema.Meta{TableName: "typed_domain_posts"}
}

const typedDomainModels = `package models

import (
	"database/sql/driver"
	"fmt"
	"strings"

	"github.com/gosaz-dev/gosaz/schema"
)

type ShortCode string

func (v ShortCode) Value() (driver.Value, error) {
	return strings.ToUpper(string(v)), nil
}

func (v *ShortCode) Scan(src any) error {
	switch value := src.(type) {
	case string:
		*v = ShortCode(value)
	case []byte:
		*v = ShortCode(value)
	case nil:
		*v = ""
	default:
		return fmt.Errorf("cannot scan %T into ShortCode", src)
	}
	return nil
}

type Post struct {
	PostGenerated
}

func (Post) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.TypedField[ShortCode]("code", "short_code", schema.Required()),
		schema.TypedField[ShortCode]("alt", "public.short_code", schema.Optional()),
	}
}

func (Post) Meta() schema.Meta {
	return schema.Meta{TableName: "typed_domain_posts"}
}
`

const typedDomainModelsTextCode = `package models

import (
	"database/sql/driver"
	"fmt"
	"strings"

	"github.com/gosaz-dev/gosaz/schema"
)

type ShortCode string

func (v ShortCode) Value() (driver.Value, error) {
	return strings.ToUpper(string(v)), nil
}

func (v *ShortCode) Scan(src any) error {
	switch value := src.(type) {
	case string:
		*v = ShortCode(value)
	case []byte:
		*v = ShortCode(value)
	case nil:
		*v = ""
	default:
		return fmt.Errorf("cannot scan %T into ShortCode", src)
	}
	return nil
}

type Post struct {
	PostGenerated
}

func (Post) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.TextField("code", schema.Required()),
		schema.TypedField[ShortCode]("alt", "public.short_code", schema.Optional()),
	}
}

func (Post) Meta() schema.Meta {
	return schema.Meta{TableName: "typed_domain_posts"}
}
`

func TestPostgresTypedFieldDomainLifecycle(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	opts := testhelpers.LocalPostgresOpts(t.Name())
	opts.DBName = fmt.Sprintf("typed_fields_%d", time.Now().UnixNano())
	conn, dsn, cleanup, err := testhelpers.StartPostgresContainer(ctx, opts)
	if err != nil {
		testhelpers.SkipOrFailNoDB(t, "Postgres unavailable: %v", err)
	}
	defer func() { require.NoError(t, cleanup()) }()

	if _, err := conn.ExecContext(ctx, `CREATE DOMAIN short_code_probe AS varchar(16)`); err != nil {
		testhelpers.SkipOrFailNoDB(t, "CREATE DOMAIN is unavailable for the PostgreSQL test user: %v", err)
	}
	_, err = conn.ExecContext(ctx, `DROP DOMAIN short_code_probe`)
	require.NoError(t, err)

	u, err := url.Parse(dsn)
	require.NoError(t, err)
	password, _ := u.User.Password()
	for key, value := range map[string]string{
		"DRIVER": "postgres", "HOST": u.Hostname(), "PORT": u.Port(), "USER": u.User.Username(),
		"PASSWORD": password, "NAME": strings.TrimPrefix(u.Path, "/"), "SSLMODE": u.Query().Get("sslmode"),
	} {
		t.Setenv("GOSAZ_DATABASE_"+key, value)
	}

	work := t.TempDir()
	modelsDir := filepath.Join(work, "models")
	migrationsDir := filepath.Join(work, "migrations")
	require.NoError(t, os.MkdirAll(modelsDir, 0o755))
	require.NoError(t, os.MkdirAll(migrationsDir, 0o755))
	writeModels := func(source string) {
		require.NoError(t, os.WriteFile(filepath.Join(modelsDir, "models.go"), []byte(source), 0o644))
	}
	makemigrations := func(name string) (string, error) {
		return sazRun(t, "makemigrations", name, "--auto", "--models", modelsDir, "--path", migrationsDir)
	}
	migrateUp := func() (string, error) {
		return sazRun(t, "migrate", "up", "--path", migrationsDir)
	}

	testhelpers.WriteMigrationFile(t, filepath.Join(migrationsDir, "000001_short_code_domain.sql"),
		`CREATE DOMAIN short_code AS varchar(16);`, `DROP DOMAIN short_code;`)
	writeModels(typedDomainModels)
	out, err := makemigrations("typed_posts")
	require.NoError(t, err, out)
	require.Contains(t, out, filepath.Join(migrationsDir, "000002_typed_posts.sql"))

	out, err = migrateUp()
	require.NoError(t, err, out)
	database, err := db.NewDB(dsn)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, database.Close()) })
	manager, err := orm.NewManagerWithDB[typedDomainPost]("typed_domain_posts", database)
	require.NoError(t, err)

	post := &typedDomainPost{Code: ShortCode("ab-12")}
	require.NoError(t, manager.Create(ctx, post))
	loaded, err := manager.Get(ctx, post.ID)
	require.NoError(t, err)
	require.Equal(t, ShortCode("AB-12"), loaded.Code)
	require.Nil(t, loaded.Alt)
	var storedCode string
	var storedAlt any
	require.NoError(t, conn.QueryRowContext(ctx, `SELECT code::text, alt FROM typed_domain_posts WHERE id = $1`, post.ID).Scan(&storedCode, &storedAlt))
	require.Equal(t, "AB-12", storedCode)
	require.Nil(t, storedAlt)

	loaded.Code = ShortCode("xy-99")
	require.NoError(t, manager.Update(ctx, loaded))
	updated, err := manager.Get(ctx, post.ID)
	require.NoError(t, err)
	require.Equal(t, ShortCode("XY-99"), updated.Code)
	require.Nil(t, updated.Alt)

	before := listMigrationFiles(t, migrationsDir)
	out, err = makemigrations("noop")
	require.NoError(t, err, out)
	require.Contains(t, out, "No changes detected")
	require.Equal(t, before, listMigrationFiles(t, migrationsDir))

	writeModels(typedDomainModelsTextCode)
	out, err = makemigrations("unsafe_type_change")
	require.Error(t, err, out)
	require.ErrorContains(t, err, "custom column type change typed_domain_posts.code: SHORT_CODE -> TEXT needs a handwritten USING cast; write it in a SQL migration (saz makemigrations <name> --empty) and re-run")
	require.Equal(t, before, listMigrationFiles(t, migrationsDir))

	out, err = sazRun(t, "makemigrations", "cast_code_to_text", "--empty", "--path", migrationsDir)
	require.NoError(t, err, out)
	testhelpers.WriteMigrationFile(t, filepath.Join(migrationsDir, "000003_cast_code_to_text.sql"),
		`ALTER TABLE typed_domain_posts ALTER COLUMN code TYPE text USING code::text;`,
		`ALTER TABLE typed_domain_posts ALTER COLUMN code TYPE short_code USING code::short_code;`)
	out, err = migrateUp()
	require.NoError(t, err, out)

	before = listMigrationFiles(t, migrationsDir)
	out, err = makemigrations("final_noop")
	require.NoError(t, err, out)
	require.Contains(t, out, "No changes detected")
	require.Equal(t, before, listMigrationFiles(t, migrationsDir))

	survived, err := manager.Get(ctx, post.ID)
	require.NoError(t, err)
	require.Equal(t, ShortCode("XY-99"), survived.Code)
	require.Nil(t, survived.Alt)
}
