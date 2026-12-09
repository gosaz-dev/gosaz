package schema

// ExtendsIdentityUser extends the built-in identity user (table "users").
const ExtendsIdentityUser = "identity.User"

// ExtendableTables maps each extendable framework model to its table.
var ExtendableTables = map[string]string{ExtendsIdentityUser: "users"}
