package contextkey

// Type is an unexported custom type to avoid context key collisions
type Type string

const (
	// UserIDKey is the key used to store the authenticated user's ID in the context
	UserIDKey Type = "userID"

	// UserRoleKey is the key used to store the authenticated user's Role in the context
	UserRoleKey Type = "userRole"

	// AccessUUIDKey is the key used to store the Access Token UUID in the context
	// This is useful for potential token blacklisting checks.
	AccessUUIDKey Type = "accessUUID"
)
