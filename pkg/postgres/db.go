package postgres

import (
	"context"
	"fmt"

	"effective-test/cmd/api/config"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type (
	Tx = pgx.Tx

	CommandTag = pgconn.CommandTag
	Rows       = pgx.Rows
	Row        = pgx.Row
	SQL        = string
	Argument   = any

	Querier interface {
		Query(context.Context, SQL, ...Argument) (Rows, error)
		QueryRow(context.Context, SQL, ...Argument) Row
		Exec(context.Context, SQL, ...Argument) (CommandTag, error)
	}
)

type DB struct {
	pool *pgxpool.Pool
}

func New(cfg *config.DBConfig) (*DB, error) {
	ctx := context.Background()

	pgcfg, err := pgxpool.ParseConfig(cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("build pgconfig: %w", err)
	}

	pool, err := pgxpool.NewWithConfig(ctx, pgcfg)
	if err != nil {
		return nil, fmt.Errorf("build pool: %w", err)
	}

	if err = pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("ping: %w", err)
	}

	return &DB{pool: pool}, nil
}

func (db *DB) Begin(ctx context.Context) (Tx, error) {
	return db.pool.Begin(ctx)
}

func (db *DB) Exec(ctx context.Context, query SQL, args ...Argument) (CommandTag, error) {
	return db.pool.Exec(ctx, query, args...)
}

func (db *DB) Query(ctx context.Context, query SQL, args ...Argument) (Rows, error) {
	return db.pool.Query(ctx, query, args...)
}

func (db *DB) QueryRow(ctx context.Context, query SQL, args ...Argument) Row {
	return db.pool.QueryRow(ctx, query, args...)
}

func (db *DB) Ping(ctx context.Context) error {
	return db.pool.Ping(ctx)
}

func (db *DB) Close() error {
	if db.pool != nil {
		db.pool.Close()
	}

	return nil
}
