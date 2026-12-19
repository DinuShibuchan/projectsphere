package database

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/beinex/projectsphere/backend/ent"
	"github.com/beinex/projectsphere/backend/ent/user"
	"github.com/beinex/projectsphere/backend/internal/config"
	"github.com/beinex/projectsphere/backend/internal/util"
	_ "github.com/lib/pq"
)

// Connect opens a PostgreSQL connection and returns an initialized Ent client.
func Connect(dsn string) (*ent.Client, *sql.DB, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, nil, fmt.Errorf("open postgres: %w", err)
	}
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, nil, fmt.Errorf("ping postgres: %w", err)
	}

	drv := entsql.OpenDB(dialect.Postgres, db)
	client := ent.NewClient(ent.Driver(drv))
	return client, db, nil
}

// Migrate runs Ent's schema creation/migration against PostgreSQL.
func Migrate(ctx context.Context, client *ent.Client) error {
	if err := client.Schema.Create(ctx); err != nil {
		return fmt.Errorf("ent schema create: %w", err)
	}
	return nil
}

// SeedSuperAdmin ensures at least one platform SUPER_ADMIN exists on startup.
func SeedSuperAdmin(ctx context.Context, client *ent.Client, cfg *config.Config) error {
	exists, err := client.User.Query().
		Where(user.RoleEQ(user.RoleSUPER_ADMIN)).
		Exist(ctx)
	if err != nil {
		return fmt.Errorf("check super admin: %w", err)
	}
	if exists {
		return nil
	}

	hash, err := util.HashPassword(cfg.SeedSuperAdminPass)
	if err != nil {
		return fmt.Errorf("hash super admin password: %w", err)
	}

	_, err = client.User.Create().
		SetFullName(cfg.SeedSuperAdminName).
		SetEmail(cfg.SeedSuperAdminEmail).
		SetPasswordHash(hash).
		SetRole(user.RoleSUPER_ADMIN).
		SetIsActive(true).
		Save(ctx)
	if err != nil {
		return fmt.Errorf("create super admin: %w", err)
	}
	slog.Info("seeded initial SUPER_ADMIN account", "email", cfg.SeedSuperAdminEmail)
	return nil
}

// WithTx executes fn inside a database transaction, rolling back on error or panic.
func WithTx(ctx context.Context, client *ent.Client, fn func(tx *ent.Tx) error) error {
	tx, err := client.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		}
	}()
	if err := fn(tx); err != nil {
		if rerr := tx.Rollback(); rerr != nil {
			return fmt.Errorf("%w: rollback failed: %v", err, rerr)
		}
		return err
	}
	return tx.Commit()
}
