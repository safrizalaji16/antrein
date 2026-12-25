// Package db owns the PostgreSQL pool and the transaction boundary shared by
// application services. Application code depends on Transactor; only
// repositories see the pgx-typed Querier.
package db

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgconn/ctxwatch"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Transactor runs work atomically. Nested calls join the outer transaction.
type Transactor interface {
	InTx(ctx context.Context, work func(ctx context.Context) error) error
}

// Querier is satisfied by both a pool and a transaction.
type Querier interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, arguments ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, arguments ...any) pgx.Row
}

type DB struct{ Pool *pgxpool.Pool }

type txKey struct{}

// cancelGrace lets the running statement of a canceled request finish.
const cancelGrace = time.Second

// Open connects lazily: readiness, not process start, reports an outage.
func Open(ctx context.Context, url string, maxConns int32, statementTimeout time.Duration) (*DB, error) {
	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, errors.New("DATABASE_URL is not a valid PostgreSQL connection string")
	}
	config.MaxConns = maxConns
	config.MaxConnLifetime = 30 * time.Minute
	config.ConnConfig.ConnectTimeout = 5 * time.Second
	config.ConnConfig.RuntimeParams["timezone"] = "UTC"
	config.ConnConfig.RuntimeParams["statement_timeout"] = fmt.Sprint(statementTimeout.Milliseconds())
	config.ConnConfig.RuntimeParams["lock_timeout"] = "5000"
	config.ConnConfig.RuntimeParams["idle_in_transaction_session_timeout"] = "15000"
	// By default a canceled request closes its connection at once, so a few
	// clients that keep disconnecting would leave everyone waiting for new ones.
	config.ConnConfig.BuildContextWatcherHandler = func(conn *pgconn.PgConn) ctxwatch.Handler {
		return &pgconn.DeadlineContextWatcherHandler{Conn: conn.Conn(), DeadlineDelay: cancelGrace}
	}
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("create PostgreSQL pool: %w", err)
	}
	return &DB{Pool: pool}, nil
}

// Q returns the active transaction or the pool.
func (d *DB) Q(ctx context.Context) Querier {
	if tx, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return tx
	}
	return d.Pool
}

const maxAttempts = 4

// InTx commits when work succeeds. Deadlocks and serialization failures retry
// the whole unit with jitter; every other error rolls back and is returned.
func (d *DB) InTx(ctx context.Context, work func(ctx context.Context) error) error {
	if _, nested := ctx.Value(txKey{}).(pgx.Tx); nested {
		return work(ctx)
	}
	for attempt := 1; ; attempt++ {
		err := d.attempt(ctx, work)
		if err == nil || attempt == maxAttempts || !retryable(err) {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Duration(attempt)*10*time.Millisecond + rand.N(20*time.Millisecond)):
		}
	}
}

func (d *DB) attempt(ctx context.Context, work func(ctx context.Context) error) error {
	tx, err := d.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	// The rollback has to reach PostgreSQL even when the request is canceled;
	// otherwise the pool must discard the connection. After a commit it does nothing.
	defer func() {
		end, cancel := context.WithTimeout(context.WithoutCancel(ctx), cancelGrace)
		defer cancel()
		_ = tx.Rollback(end)
	}()
	if err := work(context.WithValue(ctx, txKey{}, tx)); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func retryable(err error) bool {
	var postgres *pgconn.PgError
	return errors.As(err, &postgres) && (postgres.Code == "40001" || postgres.Code == "40P01")
}

// UniqueViolation reports the violated constraint, or an empty string.
func UniqueViolation(err error) string {
	var postgres *pgconn.PgError
	if errors.As(err, &postgres) && postgres.Code == "23505" {
		return postgres.ConstraintName
	}
	return ""
}

// NoRows reports whether a single-row query found nothing.
func NoRows(err error) bool { return errors.Is(err, pgx.ErrNoRows) }

// Collect maps every row with scan and always returns a non-nil slice.
func Collect[T any](rows pgx.Rows, err error, scan func(pgx.CollectableRow) (T, error)) ([]T, error) {
	if err != nil {
		return nil, err
	}
	items, err := pgx.CollectRows(rows, scan)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []T{}
	}
	return items, nil
}
