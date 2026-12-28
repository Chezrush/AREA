package storage

import (
	"context"
	"errors"
	"time"
	"uuid"

	"github.com/Chezrush/AREA/authkit/principal"
)

// ErrOwnerExists is the refusal of a second owner.
var ErrOwnerExists = errors.New("there is already an owner")

// StaffRole is a platform role given to an account.
type StaffRole struct {
	UserID    uuid.UUID
	Role      principal.Role
	GrantedBy uuid.UUID // uuid.Nil() for the command line
	GrantedAt time.Time
}

// StaffRoles keeps the platform roles (ADR 0027). It does not decide who may change them: the
// caller asks authkit/access first.
type StaffRoles interface { //nolint:iface // the port that the adapters implement and the services consume
	// Roles returns the roles of an account, none for a user of the product.
	Roles(ctx context.Context, userID uuid.UUID) ([]principal.Role, error)
	// GrantRole succeeds when the account already holds the role. It returns ErrOwnerExists for
	// the owner role while another account holds it.
	GrantRole(ctx context.Context, grant StaffRole) error
	// RemoveRole succeeds when there is nothing to remove.
	RemoveRole(ctx context.Context, userID uuid.UUID, role principal.Role) error
	// TransferOwner moves the owner role to another account, or returns ErrNotFound when there
	// is no owner.
	TransferOwner(ctx context.Context, userID uuid.UUID, now time.Time) error
}
