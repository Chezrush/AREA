// Package staffcli is the `identity staff` command: how the operator of the server sets the
// owner and gives the first platform roles (ADR 0027). Whoever can run it controls the server, so
// it asks no permission of authkit/access.
package staffcli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
	"uuid"

	"github.com/Chezrush/AREA/authkit/principal"
	"github.com/Chezrush/AREA/authkit/storage"
)

// Usage lists the subcommands.
const Usage = `usage: identity staff <command>
  set-owner <email>        make this account the owner, when there is none
  transfer-owner <email>   move the owner role to this account
  grant <email> <role>     give admin, support, ops, privacy, product, read_only or dev
  revoke <email> <role>    take one of those roles away`

// ErrUsage is the refusal of a command line that names no subcommand.
var ErrUsage = errors.New(Usage)

// Store is what the command needs.
type Store interface {
	storage.StaffRoles
	Account(ctx context.Context, email string) (storage.Account, error)
}

// Clock tells the time.
type Clock interface{ Now() time.Time }

// Run executes one subcommand and writes to out the roles that the account then holds.
func Run(ctx context.Context, args []string, store Store, clk Clock, out io.Writer) error {
	if len(args) < 2 {
		return ErrUsage
	}
	command, email := args[0], args[1]
	var role principal.Role
	switch {
	case (command == "set-owner" || command == "transfer-owner") && len(args) == 2:
		role = principal.Owner
	case (command == "grant" || command == "revoke") && len(args) == 3:
		role = principal.Role(args[2])
		if role == principal.Owner {
			return errors.New("the owner role moves with set-owner and transfer-owner only")
		}
		if !role.Valid() {
			return fmt.Errorf("unknown role %q\n%w", role, ErrUsage)
		}
	default:
		return ErrUsage
	}

	account, err := store.Account(ctx, email)
	if errors.Is(err, storage.ErrNotFound) {
		return fmt.Errorf("no account has the address %s: register it first", email)
	}
	if err != nil {
		return fmt.Errorf("find %s: %w", email, err)
	}
	// Anyone can register an address they do not read: only its owner can confirm it.
	if !account.Confirmed && command != "revoke" {
		return fmt.Errorf("%s is not confirmed: open the confirmation e-mail first", email)
	}
	dropped, err := apply(ctx, store, command, account.ID, role, clk)
	if err != nil {
		return fmt.Errorf("%s %s: %w", command, email, err)
	}
	roles, err := store.Roles(ctx, account.ID)
	if err != nil {
		return fmt.Errorf("read the roles of %s: %w", email, err)
	}
	if _, err := fmt.Fprintf(out, "%s holds: %v\n", account.Email, roles); err != nil {
		return fmt.Errorf("write the result: %w", err)
	}
	return report(out, dropped)
}

// report says what the role removed from the account, if anything.
func report(out io.Writer, dropped storage.Dropped) error {
	var removed []string
	if dropped.TOTP {
		removed = append(removed, "the authenticator application")
	}
	for _, counted := range []struct {
		n    int
		name string
	}{{dropped.RecoveryCodes, "recovery codes"}, {dropped.Passkeys, "passkeys"}, {dropped.Sessions, "sessions"}} {
		if counted.n > 0 {
			removed = append(removed, fmt.Sprintf("%d %s", counted.n, counted.name))
		}
	}
	if len(removed) == 0 {
		return nil
	}
	if _, err := fmt.Fprintf(out, "removed: %s\n", strings.Join(removed, ", ")); err != nil {
		return fmt.Errorf("write the result: %w", err)
	}
	return nil
}

func apply(ctx context.Context, store Store, command string, userID uuid.UUID, role principal.Role, clk Clock) (storage.Dropped, error) {
	var dropped storage.Dropped
	var err error
	switch command {
	case "revoke":
		err = store.RemoveRole(ctx, userID, role)
	case "transfer-owner":
		dropped, err = store.TransferOwner(ctx, userID, clk.Now())
		if errors.Is(err, storage.ErrNotFound) {
			return dropped, errors.New("there is no owner yet: use set-owner")
		}
	default: // set-owner and grant
		dropped, err = store.GrantRole(ctx, storage.StaffRole{UserID: userID, Role: role, GrantedAt: clk.Now()})
		if errors.Is(err, storage.ErrOwnerExists) {
			return dropped, fmt.Errorf("%w: use transfer-owner", err)
		}
	}
	if err != nil {
		return dropped, fmt.Errorf("change the roles: %w", err)
	}
	return dropped, nil
}
