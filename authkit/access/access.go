// Package access says what the platform roles allow (ADR 0027): the permission matrix of the
// back-office and the rules on who may act on whom. It needs no database.
//
// Anything that is not granted here is refused.
package access

import (
	"errors"
	"fmt"
	"slices"

	"github.com/Chezrush/AREA/authkit/principal"
)

// ErrForbidden is the refusal of an action that the roles of the caller do not allow.
var ErrForbidden = errors.New("forbidden")

// Permission is one thing a member of the staff may do.
type Permission string

// The permissions, one per row of the matrix of the back-office (ADR 0018), plus the second
// factor and the developer tools of ADR 0027.
const (
	OverviewRead         Permission = "overview.read"         // overview and incidents
	IncidentsManage      Permission = "incidents.manage"      // declare an incident, maintenance mode
	ApprovalsDecide      Permission = "approvals.decide"      // approve the request of someone else
	AccountsRead         Permission = "accounts.read"         // users, AREAs and runs
	AccountsAssist       Permission = "accounts.assist"       // assisted access, read-only
	AccountsAssistWrite  Permission = "accounts.assist_write" // assisted access with changes
	AccountsModerate     Permission = "accounts.moderate"     // disable, close sessions, pause, restart
	AccountsErase        Permission = "accounts.erase"        // delete an account, export its data
	SecondFactorReset    Permission = "accounts.reset_second_factor"
	ServicesConfigure    Permission = "services.configure" // intervals and quotas
	FeaturesManage       Permission = "features.manage"    // feature flags, beta, store
	NotificationsSend    Permission = "notifications.send"
	GDPRManage           Permission = "gdpr.manage" // GDPR requests and register
	AuditRead            Permission = "audit.read"
	InfrastructureRead   Permission = "infrastructure.read"
	InfrastructureManage Permission = "infrastructure.manage" // change the infrastructure or the configuration
	StaffManage          Permission = "staff.manage"          // team, roles and links
	DevToolsUse          Permission = "devtools.use"
)

// holders returns the roles below admin that hold a permission, and false for an unknown one.
func holders(permission Permission) ([]principal.Role, bool) {
	const (
		support  = principal.Support
		ops      = principal.Ops
		privacy  = principal.Privacy
		product  = principal.Product
		readOnly = principal.ReadOnly
	)
	switch permission {
	case OverviewRead:
		return []principal.Role{support, ops, privacy, product, readOnly}, true
	case AccountsRead:
		return []principal.Role{support, privacy, readOnly}, true
	case AuditRead:
		return []principal.Role{ops, privacy, readOnly}, true
	case InfrastructureRead:
		return []principal.Role{ops, readOnly}, true
	case IncidentsManage, ServicesConfigure, InfrastructureManage:
		return []principal.Role{ops}, true
	case AccountsAssist, AccountsAssistWrite, AccountsModerate:
		return []principal.Role{support}, true
	case AccountsErase, GDPRManage:
		return []principal.Role{privacy}, true
	case FeaturesManage, NotificationsSend:
		return []principal.Role{product}, true
	case DevToolsUse:
		return []principal.Role{principal.Dev}, true
	case ApprovalsDecide, SecondFactorReset, StaffManage:
		return nil, true // admin and owner only
	default:
		return nil, false
	}
}

// Can says whether the roles of who allow permission. The owner holds every permission, admin
// every one but the developer tools.
func Can(who principal.Principal, permission Permission) bool {
	roles, known := holders(permission)
	if !known {
		return false
	}
	return slices.ContainsFunc(who.Roles, func(role principal.Role) bool {
		switch role {
		case principal.Owner:
			return true
		case principal.Admin:
			return permission != DevToolsUse
		default:
			return slices.Contains(roles, role)
		}
	})
}

// CheckRoleChange returns nil when actor may give role to target or remove it from them, and
// ErrForbidden otherwise. Nobody changes the owner role here: only the command line of the server
// does.
func CheckRoleChange(actor, target principal.Principal, role principal.Role) error {
	switch {
	case !role.Valid():
		return refuse("unknown role %q", role)
	case role == principal.Owner:
		return refuse("the owner is set from the server command line")
	case actor.Has(principal.Owner):
		return nil
	case !Can(actor, StaffManage):
		return refuse("changing roles needs admin")
	case !role.Business():
		return refuse("only the owner gives or removes %s", role)
	case target.Has(principal.Owner) || (target.Has(principal.Admin) && target.UserID != actor.UserID):
		return refuse("an admin does not change another admin or the owner")
	}
	return nil
}

// CheckAccountAction returns nil when actor may use permission on the account of target, and
// ErrForbidden otherwise. It is for actions on one account (moderation, assisted access, erasure,
// second factor reset), not for reading lists.
//
// Only the owner acts on an owner or admin account, and only an admin or the owner on the account
// of another member of the staff. The second factor of the owner is reset from the server command
// line only (ADR 0027).
func CheckAccountAction(actor, target principal.Principal, permission Permission) error {
	switch {
	case !Can(actor, permission):
		return refuse("no role allows %s", permission)
	case permission == SecondFactorReset && target.Has(principal.Owner):
		return refuse("the owner is reset from the server command line")
	case actor.Has(principal.Owner):
		return nil
	case target.Has(principal.Owner) || target.Has(principal.Admin):
		return refuse("only the owner acts on an admin or owner account")
	case target.Staff() && !actor.Has(principal.Admin):
		return refuse("acting on a staff account needs admin")
	}
	return nil
}

func refuse(format string, args ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{ErrForbidden}, args...)...)
}
