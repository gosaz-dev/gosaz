// Package useradmin provides the built-in admin configuration for Gosaz's
// identity user model and application user types that embed it by value.
package useradmin

import (
	"context"

	"github.com/gosaz-dev/gosaz/admin"
	"github.com/gosaz-dev/gosaz/admin/core"
)

// Config returns the framework's admin configuration for the user model T:
// identitymodels.User or an app type that embeds it by value. Apps extend the
// returned config (append list columns, fieldsets, ...) before registering it.
func Config[T any]() *admin.Config[T] {
	username := admin.Name[T]("username")
	email := admin.Name[T]("email")
	firstName := admin.Name[T]("first_name")
	lastName := admin.Name[T]("last_name")
	isStaff := admin.Name[T]("is_staff")
	isSuperuser := admin.Name[T]("is_superuser")
	isActive := admin.Name[T]("is_active")

	return &admin.Config[T]{
		VerboseName:       "User",
		VerboseNamePlural: "Users",
		Group:             "Identity",
		Icon:              "users",

		ListDisplay: []admin.FieldOf[T]{
			username,
			email,
			firstName,
			lastName,
			isStaff,
			isActive,
		},
		ListDisplayLinks: []admin.FieldOf[T]{
			username,
		},
		ListFilter: []admin.FieldOf[T]{
			isStaff,
			isSuperuser,
			isActive,
		},
		SearchFields: []admin.FieldOf[T]{
			username,
			email,
			firstName,
			lastName,
		},
		Ordering: []admin.FieldOf[T]{
			username,
		},

		Exclude: []admin.FieldOf[T]{
			admin.Name[T]("password"),
			admin.Name[T]("deleted_at"),
		},
		ReadOnlyFields: []admin.FieldOf[T]{
			admin.Name[T]("last_login"),
			admin.Name[T]("date_joined"),
			admin.Name[T]("created_at"),
			admin.Name[T]("updated_at"),
			admin.Name[T]("failed_login_attempts"),
			admin.Name[T]("last_failed_login_at"),
			admin.Name[T]("locked_at"),
			admin.Name[T]("password_changed_at"),
			admin.Name[T]("password_expires_at"),
			admin.Name[T]("email_verified_at"),
		},
		Fieldsets: []admin.Fieldset[T]{
			admin.NewFieldset[T](
				"Account",
				username,
				email,
				isActive,
			),
			admin.NewFieldset[T](
				"Personal info",
				firstName,
				lastName,
				admin.Name[T]("bio"),
				admin.Name[T]("website"),
				admin.Name[T]("location"),
				admin.Name[T]("avatar"),
				admin.Name[T]("phone_number"),
				admin.Name[T]("timezone"),
				admin.Name[T]("locale"),
				admin.Name[T]("language"),
			),
			admin.NewFieldset[T](
				"Permissions",
				isStaff,
				isSuperuser,
			),
			admin.NewFieldset[T](
				"Security",
				admin.Name[T]("is_locked"),
				admin.Name[T]("locked_reason"),
				admin.Name[T]("locked_at"),
				admin.Name[T]("failed_login_attempts"),
				admin.Name[T]("last_failed_login_at"),
				admin.Name[T]("must_change_password"),
				admin.Name[T]("password_changed_at"),
				admin.Name[T]("password_expires_at"),
				admin.Name[T]("email_verified"),
				admin.Name[T]("email_verified_at"),
				admin.Name[T]("phone_verified"),
			).WithCollapsed(true),
			admin.NewFieldset[T](
				"Dates",
				admin.Name[T]("last_login"),
				admin.Name[T]("date_joined"),
				admin.Name[T]("created_at"),
				admin.Name[T]("updated_at"),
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
