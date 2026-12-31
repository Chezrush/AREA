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

// Dropped is what giving a role removed from the account.
type Dropped struct {
	TOTP          bool // an authenticator application, confirmed or not
	RecoveryCodes int  // unused ones
	Passkeys      int
	Sessions      int
}

// StaffRoles keeps the platform roles (ADR 0027). It does not decide who may change them: the
// caller asks authkit/access first.
type StaffRoles interface { //nolint:iface // the port that the adapters implement and the services consume
	// Roles returns the roles of an account, none for a user of the product.
	Roles(ctx context.Context, userID uuid.UUID) ([]principal.Role, error)
	// GrantRole succeeds, and removes nothing, when the account already holds the role. It returns
	// ErrOwnerExists for the owner role while another account holds it.
	//
	// A new role ends the sessions of the account. A first role also removes its second factors,
	// recovery codes and pending challenges, all registered with the password alone: they are not
	// trusted, and the account enrolls again, guarded by its e-mail (ADR 0027).
	GrantRole(ctx context.Context, grant StaffRole) (Dropped, error)
	// RemoveRole succeeds when there is nothing to remove.
	RemoveRole(ctx context.Context, userID uuid.UUID, role principal.Role) error
	// TransferOwner moves the owner role to another account, or returns ErrNotFound when there
	// is no owner. The new owner loses what GrantRole removes.
	TransferOwner(ctx context.Context, userID uuid.UUID, now time.Time) (Dropped, error)
}
