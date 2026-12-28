package access_test

import (
	"errors"
	"testing"
	"uuid"

	"github.com/Chezrush/AREA/authkit/access"
	"github.com/Chezrush/AREA/authkit/principal"
)

func holding(roles ...principal.Role) principal.Principal {
	return principal.Principal{UserID: uuid.NewV7(), Roles: roles}
}

// TestMatrix checks every cell. Its columns are written out on purpose: the test must not be
// computed like the code.
func TestMatrix(t *testing.T) {
	columns := []principal.Role{
		principal.Owner, principal.Admin, principal.Support, principal.Ops,
		principal.Privacy, principal.Product, principal.ReadOnly, principal.Dev,
	}
	if got := len(principal.Roles()); got != len(columns) {
		t.Fatalf("%d roles, the table has %d columns", got, len(columns))
	}
	// x: allowed, .: refused.
	//    owner admin support ops privacy product read_only dev
	rows := map[access.Permission]string{
		access.OverviewRead:         "xxxxxxx.",
		access.IncidentsManage:      "xx.x....",
		access.ApprovalsDecide:      "xx......",
		access.AccountsRead:         "xxx.x.x.",
		access.AccountsAssist:       "xxx.....",
		access.AccountsAssistWrite:  "xxx.....",
		access.AccountsModerate:     "xxx.....",
		access.AccountsErase:        "xx..x...",
		access.SecondFactorReset:    "xx......",
		access.ServicesConfigure:    "xx.x....",
		access.FeaturesManage:       "xx...x..",
		access.NotificationsSend:    "xx...x..",
		access.GDPRManage:           "xx..x...",
		access.AuditRead:            "xx.xx.x.",
		access.InfrastructureRead:   "xx.x..x.",
		access.InfrastructureManage: "xx.x....",
		access.StaffManage:          "xx......",
		access.DevToolsUse:          "x......x",
	}
	for permission, row := range rows {
		for i, role := range columns {
			want := row[i] == 'x'
			if got := access.Can(holding(role), permission); got != want {
				t.Errorf("Can(%s, %s) = %v, want %v", role, permission, got, want)
			}
		}
		if access.Can(holding(), permission) {
			t.Errorf("an account without a role is allowed %s", permission)
		}
	}
}

func TestRolesAreCumulativeAndTheUnknownIsRefused(t *testing.T) {
	both := holding(principal.Ops, principal.Product)
	if !access.Can(both, access.IncidentsManage) || !access.Can(both, access.FeaturesManage) || access.Can(both, access.StaffManage) {
		t.Error("ops and product together do not allow exactly the two")
	}
	if !access.Can(holding(principal.Admin, principal.Dev), access.DevToolsUse) {
		t.Error("an admin who is also dev is refused the developer tools")
	}
	if access.Can(holding(principal.Owner), "users.everything") {
		t.Error("an unknown permission is allowed")
	}
	if access.Can(holding("root"), access.OverviewRead) || holding("root").Staff() {
		t.Error("an unknown role counts")
	}
}

func TestCheckRoleChange(t *testing.T) {
	owner, admin, user := holding(principal.Owner), holding(principal.Admin), holding()
	for _, role := range []principal.Role{principal.Support, principal.Ops, principal.Privacy, principal.Product, principal.ReadOnly} {
		if err := access.CheckRoleChange(admin, user, role); err != nil {
			t.Errorf("admin giving %s: %v", role, err)
		}
	}
	tests := []struct {
		name          string
		actor, target principal.Principal
		role          principal.Role
		allowed       bool
	}{
		{"admin grants admin", admin, user, principal.Admin, false},
		{"admin grants owner", admin, user, principal.Owner, false},
		{"admin grants dev", admin, user, principal.Dev, false},
		{"admin grants an unknown role", admin, user, "root", false},
		{"admin changes another admin", admin, holding(principal.Admin), principal.Support, false},
		{"admin changes the owner", admin, owner, principal.Support, false},
		{"admin changes themself", admin, admin, principal.Support, true},
		{"admin gives themself dev", admin, admin, principal.Dev, false},
		{"support grants", holding(principal.Support), user, principal.Support, false},
		{"user grants", user, user, principal.ReadOnly, false},
		{"owner grants admin", owner, user, principal.Admin, true},
		{"owner grants dev", owner, user, principal.Dev, true},
		{"owner changes an admin", owner, admin, principal.Admin, true},
		{"owner grants owner", owner, user, principal.Owner, false},
		{"owner removes their own owner role", owner, owner, principal.Owner, false},
	}
	for _, test := range tests {
		err := access.CheckRoleChange(test.actor, test.target, test.role)
		if test.allowed && err != nil || !test.allowed && !errors.Is(err, access.ErrForbidden) {
			t.Errorf("%s: %v, allowed %v", test.name, err, test.allowed)
		}
	}
}

func TestCheckAccountAction(t *testing.T) {
	owner, admin, support, user := holding(principal.Owner), holding(principal.Admin), holding(principal.Support), holding()
	tests := []struct {
		name          string
		actor, target principal.Principal
		permission    access.Permission
		allowed       bool
	}{
		{"support disables a user", support, user, access.AccountsModerate, true},
		{"support disables a staff member", support, holding(principal.Ops), access.AccountsModerate, false},
		{"support disables an admin", support, admin, access.AccountsModerate, false},
		{"support resets a second factor", support, user, access.SecondFactorReset, false},
		{"admin resets a user", admin, user, access.SecondFactorReset, true},
		{"admin resets a staff member", admin, support, access.SecondFactorReset, true},
		{"admin resets another admin", admin, holding(principal.Admin), access.SecondFactorReset, false},
		{"admin resets themself", admin, admin, access.SecondFactorReset, false},
		{"admin disables the owner", admin, owner, access.AccountsModerate, false},
		{"owner resets an admin", owner, admin, access.SecondFactorReset, true},
		{"owner resets themself", owner, owner, access.SecondFactorReset, false},
		{"privacy erases a user", holding(principal.Privacy), user, access.AccountsErase, true},
		{"user disables a user", user, user, access.AccountsModerate, false},
	}
	for _, test := range tests {
		err := access.CheckAccountAction(test.actor, test.target, test.permission)
		if test.allowed && err != nil || !test.allowed && !errors.Is(err, access.ErrForbidden) {
			t.Errorf("%s: %v, allowed %v", test.name, err, test.allowed)
		}
	}
}
