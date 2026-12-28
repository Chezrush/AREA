package main

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Chezrush/AREA/authkit/storage/postgres"

	"github.com/Chezrush/AREA/server/internal/identity/staffcli"
	"github.com/Chezrush/AREA/server/internal/platform/clock"
	"github.com/Chezrush/AREA/server/internal/platform/config"
	"github.com/Chezrush/AREA/server/internal/platform/service"
)

// staffCommand is the first argument that runs staffcli instead of the service.
const staffCommand = "staff"

// runStaff connects to the database of identity and runs one `staff` subcommand.
func runStaff(ctx context.Context, args []string, out io.Writer) error {
	cfg, err := config.Load[service.Config]("IDENTITY_")
	if err != nil {
		return err
	}
	if cfg.DatabaseURL == "" {
		return errors.New("identity: DATABASE_URL is required")
	}
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("identity: %w", err)
	}
	defer pool.Close()
	return staffcli.Run(ctx, args, postgres.New(pool), clock.System{}, out)
}
