package postgres

import (
	"context"
	"embed"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/001_init.sql
var migrationFiles embed.FS

type Repositories struct {
	DB *pgxpool.Pool
}

type PoolSettings struct {
	MaxConns    int32
	MinConns    int32
	MaxIdleTime time.Duration
}

func (r *Repositories) Migrate(ctx context.Context) error {
	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(74219031)`); err != nil {
		return err
	}

	const createMigrationTable = `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version INTEGER PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)
	`
	if _, err := tx.Exec(ctx, createMigrationTable); err != nil {
		return err
	}

	var applied bool
	if err := tx.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version = 1)`,
	).Scan(&applied); err != nil {
		return err
	}
	if applied {
		return tx.Commit(ctx)
	}

	// Older local databases were created before schema_migrations existed.
	// Baseline them instead of attempting to recreate their existing tables.
	var legacySchemaExists bool
	const legacySchemaCheck = `
		SELECT to_regclass(format('%I.users', current_schema())) IS NOT NULL
		   AND to_regclass(format('%I.sessions', current_schema())) IS NOT NULL
		   AND to_regclass(format('%I.chats', current_schema())) IS NOT NULL
		   AND to_regclass(format('%I.chat_members', current_schema())) IS NOT NULL
		   AND to_regclass(format('%I.messages', current_schema())) IS NOT NULL
	`
	if err := tx.QueryRow(ctx, legacySchemaCheck).Scan(&legacySchemaExists); err != nil {
		return err
	}
	if legacySchemaExists {
		if _, err := tx.Exec(ctx, `INSERT INTO schema_migrations (version) VALUES (1)`); err != nil {
			return err
		}
		return tx.Commit(ctx)
	}

	schema, err := migrationFiles.ReadFile("migrations/001_init.sql")
	if err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, string(schema), pgx.QueryExecModeSimpleProtocol); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO schema_migrations (version) VALUES (1)`); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func Open(ctx context.Context, databaseURL string, settings PoolSettings) (*pgxpool.Pool, error) {
	poolConfig, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, err
	}

	poolConfig.MaxConns = settings.MaxConns
	poolConfig.MinConns = settings.MinConns
	poolConfig.MaxConnIdleTime = settings.MaxIdleTime

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}

	return pool, nil
}
