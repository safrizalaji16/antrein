package integration

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/safrizalaji16/antrein/backend/internal/platform/db"
	"github.com/safrizalaji16/antrein/backend/test/harness"
)

// A unit of work is applied once or not at all, and only conflicts that
// PostgreSQL asks to retry run again.
func TestTransactionsCommitOnceOrRollBack(t *testing.T) {
	t.Parallel()
	env := harness.New(t)
	database := env.API.DB
	refused := errors.New("refused")
	for name, test := range map[string]struct {
		failures []error
		panics   bool
		want     error
		attempts int
		rows     int
	}{
		"success":               {attempts: 1, rows: 1},
		"business error":        {failures: []error{refused}, want: refused, attempts: 1},
		"panic":                 {panics: true, attempts: 1},
		"serialization failure": {failures: []error{&pgconn.PgError{Code: "40001"}}, attempts: 2, rows: 1},
		"deadlock":              {failures: []error{&pgconn.PgError{Code: "40P01"}, &pgconn.PgError{Code: "40P01"}}, attempts: 3, rows: 1},
		"unique violation":      {failures: []error{&pgconn.PgError{Code: "23505"}}, want: &pgconn.PgError{}, attempts: 1},
	} {
		attempts := 0
		err := func() (err error) {
			defer func() { _ = recover() }()
			return database.InTx(t.Context(), func(ctx context.Context) error {
				attempts++
				if _, err := database.Q(ctx).Exec(ctx, `UPDATE locations SET address = address || '+' WHERE code = 'JKT'`); err != nil {
					return err
				}
				if test.panics {
					panic("boom")
				}
				if attempts <= len(test.failures) {
					return test.failures[attempts-1]
				}
				return nil
			})
		}()
		if test.want == nil && err != nil || errors.Is(test.want, refused) && !errors.Is(err, refused) || test.want != nil && err == nil {
			t.Errorf("%s: error = %v", name, err)
		}
		if attempts != test.attempts {
			t.Errorf("%s: attempts = %d, want %d", name, attempts, test.attempts)
		}
		if rows := harness.Value[int](env, `SELECT (length(address) - length(rtrim(address, '+')))::int FROM locations WHERE code = 'JKT'`); rows != test.rows {
			t.Errorf("%s: applied %d times, want %d", name, rows, test.rows)
		}
		env.Exec(`UPDATE locations SET address = rtrim(address, '+') WHERE code = 'JKT'`)
	}
}

// Visitors close pages while their request runs. That must not cost the pool a
// connection, or a few of them would leave everyone else waiting.
func TestCanceledRequestsKeepTheirConnection(t *testing.T) {
	t.Parallel()
	env := harness.New(t)
	database, err := db.Open(t.Context(), env.API.DB.Pool.Config().ConnString(), 1, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Pool.Close()
	const pause = `SELECT pg_sleep($1)`
	if _, err := database.Q(t.Context()).Exec(t.Context(), pause, 0); err != nil {
		t.Fatal(err)
	}
	for range 5 {
		ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
		if _, err := database.Q(ctx).Exec(ctx, pause, 0.1); err != nil {
			t.Errorf("a running statement was cut off: %v", err)
		}
		cancel()

		ctx, cancel = context.WithCancel(t.Context())
		if err := database.InTx(ctx, func(ctx context.Context) error {
			if _, err := database.Q(ctx).Exec(ctx, `UPDATE locations SET address = 'canceled' WHERE code = 'JKT'`); err != nil {
				return err
			}
			cancel()
			_, err := database.Q(ctx).Exec(ctx, `SELECT 1`)
			return err
		}); !errors.Is(err, context.Canceled) {
			t.Errorf("canceled transaction: %v", err)
		}
	}
	if opened := database.Pool.Stat().NewConnsCount(); opened != 1 {
		t.Errorf("opened %d connections, want 1", opened)
	}
	if applied := harness.Value[int](env, `SELECT count(*)::int FROM locations WHERE address = 'canceled'`); applied != 0 {
		t.Error("a canceled transaction was applied")
	}
}

// An exhausted pool answers within the caller's deadline, and an outage leaves
// the process alive but not ready. Nothing falls back to memory.
func TestDatabaseOutageIsBoundedAndVisible(t *testing.T) {
	t.Parallel()
	env := harness.New(t)
	service := env.Service("JKT", "CS")
	pool := env.API.DB.Pool
	held := pool.AcquireAllIdle(t.Context())
	for int32(len(held)) < pool.Config().MaxConns {
		connection, err := pool.Acquire(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		held = append(held, connection)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	if _, err := env.API.DB.Q(ctx).Exec(ctx, `SELECT 1`); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("exhausted pool: %v", err)
	}
	for _, connection := range held {
		connection.Release()
	}
	client := env.Anonymous()
	client.Get("/readyz").OK(t)

	pool.Close()
	client.Get("/healthz").OK(t)
	client.Get("/readyz").Fails(t, 503, "NOT_READY")
	client.Post("/api/v1/queues", harness.Booking(service, env.Today(), 1)).Fails(t, 500, "INTERNAL_ERROR")
	if count := harness.Value[int](env, `SELECT count(*)::int FROM queue_tickets`); count != 0 {
		t.Errorf("tickets after a failed booking = %d", count)
	}
}
