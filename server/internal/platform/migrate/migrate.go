// Package migrate applies the SQL migrations of one service, with the role of that service.
package migrate

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"

	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" database/sql driver
	"github.com/pressly/goose/v3"
)

// Up applies the pending migrations. A nil migrations means the service has no table yet: the
// database connection is still checked, so that a wrong role or URL fails at deployment.
func Up(ctx context.Context, databaseURL string, migrations fs.FS, logger *slog.Logger) (err error) {
	if databaseURL == "" {
		return errors.New("migrate: DATABASE_URL is required")
	}
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	defer func() { err = errors.Join(err, db.Close()) }()

	if err := db.PingContext(ctx); err != nil {
		return fmt.Errorf("migrate: connect: %w", err)
	}
	if migrations == nil {
		logger.InfoContext(ctx, "no migration to apply")
		return nil
	}
	provider, err := goose.NewProvider(goose.DialectPostgres, db, migrations)
	if err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	results, err := provider.Up(ctx)
	if err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	logger.InfoContext(ctx, "migrations applied", slog.Int("count", len(results)))
	return nil
}
