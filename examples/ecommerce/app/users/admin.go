package users

import (
	"context"

	"github.com/gosaz-dev/gosaz/admin"
)

// RegisterAdmin registers user models with the admin interface
func RegisterAdmin(ctx context.Context) error {
	// User admin
	_, err := admin.Register(&admin.Config[User]{
		ListDisplay: []admin.Field[User]{
			UserFields.Username,
			UserFields.Email,
			UserFields.FirstName,
			UserFields.LastName,
			UserFields.IsActive,
			UserFields.IsStaff,
			UserFields.DateJoined,
		},
		ListFilter: []admin.Field[User]{
			UserFields.IsActive,
			UserFields.IsStaff,
			UserFields.IsSuperuser,
		},
		SearchFields: []admin.Field[User]{
			UserFields.Username,
			UserFields.Email,
			UserFields.FirstName,
			UserFields.LastName,
		},
		Ordering: []admin.Field[User]{
			UserFields.DateJoined,
			UserFields.Username,
		},
	})
	if err != nil {
		return err
	}

	// Group admin
	_, err = admin.Register(&admin.Config[Group]{
		ListDisplay: []admin.Field[Group]{
			GroupFields.Name,
			GroupFields.Description,
			GroupFields.CreatedAt,
		},
		SearchFields: []admin.Field[Group]{
			GroupFields.Name,
			GroupFields.Description,
		},
		Ordering: []admin.Field[Group]{
			GroupFields.Name,
		},
	})
	return err
}
