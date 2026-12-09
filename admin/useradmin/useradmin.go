// Package useradmin provides the built-in admin configuration for Gosaz's
// identity user model and application user types that embed it by value.
package useradmin

import (
	"context"

	"github.com/gosaz-dev/gosaz/admin"
	"github.com/gosaz-dev/gosaz/admin/core"
	"github.com/gosaz-dev/gosaz/orm"
)

const usersTable = "users"

// Config returns the framework's admin configuration for the user model T:
// identitymodels.User or an app type that embeds it by value. Apps extend the
// returned config (append list columns, fieldsets, ...) before registering it.
func Config[T any]() *admin.Config[T] {
	username := orm.NewField[string]("username", usersTable)
	email := orm.NewField[string]("email", usersTable)
	firstName := orm.NewField[string]("first_name", usersTable)
	lastName := orm.NewField[string]("last_name", usersTable)
	isStaff := orm.NewField[bool]("is_staff", usersTable)
	isSuperuser := orm.NewField[bool]("is_superuser", usersTable)
	isActive := orm.NewField[bool]("is_active", usersTable)

	return &admin.Config[T]{
		VerboseName:       "User",
		VerboseNamePlural: "Users",
		Group:             "Identity",
		Icon:              "users",

		ListDisplay: []admin.Field{
			username,
			email,
			firstName,
			lastName,
			isStaff,
			isActive,
		},
		ListDisplayLinks: []admin.Field{
			username,
		},
		ListFilter: []admin.Field{
			isStaff,
			isSuperuser,
			isActive,
		},
		SearchFields: []admin.Field{
			username,
			email,
			firstName,
			lastName,
		},
		Ordering: []admin.Field{
			username,
		},

		Exclude: []string{
			"password",
			"deleted_at",
		},
		ReadOnlyFields: []string{
			"last_login",
			"date_joined",
			"created_at",
			"updated_at",
			"failed_login_attempts",
			"last_failed_login_at",
			"locked_at",
			"password_changed_at",
			"password_expires_at",
			"email_verified_at",
		},
		Fieldsets: []admin.Fieldset[T]{
			admin.NewFieldset[T](
				"Account",
				"username",
				"email",
				"is_active",
			),
			admin.NewFieldset[T](
				"Personal info",
				"first_name",
				"last_name",
				"bio",
				"website",
				"location",
				"avatar",
				"phone_number",
				"timezone",
				"locale",
				"language",
			),
			admin.NewFieldset[T](
				"Permissions",
				"is_staff",
				"is_superuser",
			),
			admin.NewFieldset[T](
				"Security",
				"is_locked",
				"locked_reason",
				"locked_at",
				"failed_login_attempts",
				"last_failed_login_at",
				"must_change_password",
				"password_changed_at",
				"password_expires_at",
				"email_verified",
				"email_verified_at",
				"phone_verified",
			).WithCollapsed(true),
			admin.NewFieldset[T](
				"Dates",
				"last_login",
				"date_joined",
				"created_at",
				"updated_at",
			).WithCollapsed(true),
		},

		HasAddPermission: func(context.Context, *core.Admin[T], any) bool {
			return false
		},
	}
}

// Register registers Config[T]() on the default admin site.
func Register[T any]() (*core.Admin[T], error) {
	return admin.Register(Config[T]())
}
