package models

import "github.com/gosaz-dev/gosaz/schema"

func init() {
	schema.RegisterExtendableFields(schema.ExtendsIdentityUser, User{}.Fields)
}

// Fields returns the schema field definitions for the built-in users table.
func (User) Fields() []schema.Field {
	return []schema.Field{
		// Core identification
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("username", schema.Required(), schema.Unique(), schema.MaxLength(150)),
		schema.EmailField("email", schema.Required(), schema.Unique(), schema.MaxLength(254)),
		schema.StringField("password", schema.Required(), schema.MaxLength(128), schema.WriteOnly()),

		// Personal information
		schema.StringField("first_name", schema.MaxLength(150)),
		schema.StringField("last_name", schema.MaxLength(150)),
		schema.TextField("bio"),
		schema.StringField("website", schema.MaxLength(255)),
		schema.StringField("location", schema.MaxLength(255)),
		schema.StringField("avatar", schema.MaxLength(255)),

		// Contact information
		schema.StringField("phone_number", schema.MaxLength(20)),
		schema.BoolField("phone_verified", schema.Default(false)),

		// Preferences
		schema.StringField("timezone", schema.MaxLength(50)),
		schema.StringField("locale", schema.MaxLength(10)),
		schema.StringField("language", schema.MaxLength(10)),

		// Status flags
		schema.BoolField("is_active", schema.Default(true)),
		schema.BoolField("is_staff", schema.Default(false)),
		schema.BoolField("is_superuser", schema.Default(false)),
		schema.BoolField("is_locked", schema.Default(false)),
		schema.BoolField("email_verified", schema.Default(false)),

		// Account security
		schema.DateTimeField("password_changed_at"),
		schema.DateTimeField("password_expires_at"),
		schema.BoolField("must_change_password", schema.Default(false)),

		// Account lockout
		schema.DateTimeField("locked_at"),
		schema.StringField("locked_reason", schema.MaxLength(255)),
		schema.Int32Field("failed_login_attempts", schema.Default(0)),
		schema.DateTimeField("last_failed_login_at"),

		// Email verification
		schema.DateTimeField("email_verified_at"),

		// Timestamps
		schema.DateTimeField("date_joined", schema.Default("CURRENT_TIMESTAMP")),
		schema.DateTimeField("last_login"),
		schema.DateTimeField("created_at", schema.Default("CURRENT_TIMESTAMP")),
		schema.DateTimeField("updated_at", schema.Default("CURRENT_TIMESTAMP")),
		schema.DateTimeField("deleted_at"),
	}
}

// Meta returns the model metadata for the built-in users table.
func (User) Meta() schema.Meta {
	return schema.Meta{TableName: "users"}
}
