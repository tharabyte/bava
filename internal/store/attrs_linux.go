package store

import "strings"

// keepAttribute keeps the user's own attributes. The other namespaces
// (security, trusted, system) belong to the system and need privileges to
// write.
func keepAttribute(name string) bool {
	return strings.HasPrefix(name, "user.")
}
