// Package principal says who calls: the account and its platform roles (ADR 0027). It needs no
// database, so every service can import it.
//
// Platform roles and team roles (ADR 0020) are two different types: a team role cannot be passed
// where a Role of this package is expected.
package principal

import (
	"slices"
	"uuid"
)

// Role is a platform role: what a member of the AREA staff may do on the product itself.
type Role string

// The platform roles. They are cumulative.
const (
	Owner    Role = "owner" // the account holder; there is at most one
	Admin    Role = "admin"
	Support  Role = "support"
	Ops      Role = "ops"
	Privacy  Role = "privacy"
	Product  Role = "product"
	ReadOnly Role = "read_only"
	Dev      Role = "dev" // developer tools only, never production data
)

// Roles returns every platform role.
func Roles() []Role {
	return []Role{Owner, Admin, Support, Ops, Privacy, Product, ReadOnly, Dev}
}

// Valid says whether r is one of the platform roles.
func (r Role) Valid() bool { return slices.Contains(Roles(), r) }

// Business says whether r is a role that an admin holds, gives and removes.
func (r Role) Business() bool {
	switch r {
	case Support, Ops, Privacy, Product, ReadOnly:
		return true
	default:
		return false
	}
}

// Principal is an account and the platform roles it holds. A user of the product holds none.
type Principal struct {
	UserID uuid.UUID
	Roles  []Role
}

// Has says whether p holds role itself. What a role allows is in authkit/access.
func (p Principal) Has(role Role) bool { return slices.Contains(p.Roles, role) }

// Staff says whether p holds any platform role.
func (p Principal) Staff() bool { return slices.ContainsFunc(p.Roles, Role.Valid) }
