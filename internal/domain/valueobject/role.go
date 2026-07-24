package valueobject

import "strings"

// Role identifies the authorization scope assigned to a HaloGold user.
type Role string

const (
	// RoleUser grants access to the authenticated customer's own resources.
	RoleUser Role = "USER"
	// RoleAdmin grants access to price management and cross-user reporting.
	RoleAdmin Role = "ADMIN"
)

// ParseRole normalizes and validates a role string before it enters domain logic.
func ParseRole(value string) (Role, bool) {
	role := Role(strings.ToUpper(strings.TrimSpace(value)))
	if !role.IsValid() {
		return "", false
	}
	return role, true
}

// IsValid reports whether the role is one of the supported authorization roles.
func (r Role) IsValid() bool { return r == RoleUser || r == RoleAdmin }
