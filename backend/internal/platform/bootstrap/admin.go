package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/golang-migrate/migrate/v4"
	pgxmigrate "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"

	auditapp "github.com/safrizalaji16/antrein/backend/internal/audit/app"
	audit "github.com/safrizalaji16/antrein/backend/internal/audit/domain"
	auditrepository "github.com/safrizalaji16/antrein/backend/internal/audit/repository"
	auth "github.com/safrizalaji16/antrein/backend/internal/auth/domain"
	"github.com/safrizalaji16/antrein/backend/internal/platform/clock"
	"github.com/safrizalaji16/antrein/backend/internal/platform/db"
	"github.com/safrizalaji16/antrein/backend/internal/platform/fault"
	"github.com/safrizalaji16/antrein/backend/internal/platform/ids"
	"github.com/safrizalaji16/antrein/backend/internal/platform/reqctx"
	"github.com/safrizalaji16/antrein/backend/internal/platform/secure"
	users "github.com/safrizalaji16/antrein/backend/internal/users/domain"
	usersrepository "github.com/safrizalaji16/antrein/backend/internal/users/repository"
	"github.com/safrizalaji16/antrein/backend/migrations"
)

// Migrator applies the embedded schema history. The caller closes it.
func Migrator(url string) (*migrate.Migrate, error) {
	config, err := pgx.ParseConfig(url)
	if err != nil {
		return nil, errors.New("DATABASE_URL is not a valid PostgreSQL connection string")
	}
	source, err := iofs.New(migrations.Files, ".")
	if err != nil {
		return nil, err
	}
	driver, err := pgxmigrate.WithInstance(stdlib.OpenDB(*config), &pgxmigrate.Config{})
	if err != nil {
		return nil, fmt.Errorf("connect for migration: %w", err)
	}
	return migrate.NewWithInstance("iofs", source, "pgx5", driver)
}

// MigrateUp applies pending migrations and reports the resulting version.
func MigrateUp(url string) (uint, error) {
	migrator, err := Migrator(url)
	if err != nil {
		return 0, err
	}
	defer func() { _, _ = migrator.Close() }()
	if err := migrator.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return 0, fmt.Errorf("apply migrations: %w", err)
	}
	version, _, err := migrator.Version()
	return version, err
}

// WithRequest gives command-line work a correlation ID for its audit rows.
func WithRequest(ctx context.Context) context.Context {
	return reqctx.With(ctx, reqctx.Meta{RequestID: ids.New(), UserAgent: "antreinctl"})
}

// CreateAdmin provisions the organization when needed and its first global
// Administrator. Later accounts are created in the application.
func CreateAdmin(ctx context.Context, database *db.DB, now clock.Clock, organization, name, login, password string) (string, error) {
	login = auth.NormalizeLogin(login)
	if problem := auth.ValidatePassword(password, login); problem != "" {
		return "", fault.InvalidField("password", problem)
	}
	repo := usersrepository.Postgres{DB: database}
	trail := &auditapp.Service{Repo: auditrepository.Postgres{DB: database}, Now: now}
	user := users.User{ID: ids.New(), Name: name, Login: login, Status: users.Active, CreatedAt: now()}
	hash := secure.HashPassword(password)
	err := database.InTx(ctx, func(ctx context.Context) error {
		if _, err := database.Q(ctx).Exec(ctx, `
			INSERT INTO organizations (id, name, created_at, updated_at) SELECT $1, $2, $3, $3 WHERE NOT EXISTS (SELECT FROM organizations)`, ids.New(), organization, now()); err != nil {
			return err
		}
		roles, err := repo.Roles(ctx)
		if err != nil {
			return err
		}
		for _, role := range roles {
			if role.Code == auth.RoleAdmin {
				user.Role, user.RoleName, user.RoleID, user.GlobalScope = role.Code, role.Name, role.ID, true
			}
		}
		if err := user.Validate(); err != nil {
			return err
		}
		if err := repo.Insert(ctx, user, hash); err != nil {
			return err
		}
		return trail.Record(ctx, auditapp.Entry{Action: audit.ActionUserCreated, Actor: auditapp.User(user.ID), EntityID: user.ID,
			After: map[string]any{"status": user.Status, "role_id": user.RoleID, "location_ids": []string{}}})
	})
	return user.ID, err
}

// DeadLetter is an event that exhausted its attempts.
type DeadLetter struct {
	ID       string
	Type     string
	Attempts int
	Error    string
	DeadAt   time.Time
}

func DeadLetters(ctx context.Context, database *db.DB) ([]DeadLetter, error) {
	rows, err := database.Q(ctx).Query(ctx, `
		SELECT id::text, event_type, attempt_count, coalesce(last_error, ''), dead_at FROM outbox_events WHERE dead_at IS NOT NULL ORDER BY dead_at LIMIT 200`)
	return db.Collect(rows, err, pgx.RowToStructByPos[DeadLetter])
}

// Redrive schedules a dead letter again and attributes it to an administrator.
func Redrive(ctx context.Context, database *db.DB, now clock.Clock, eventID, login string) error {
	if !ids.Valid(eventID) {
		return errors.New("the event ID is not valid")
	}
	trail := &auditapp.Service{Repo: auditrepository.Postgres{DB: database}, Now: now}
	return database.InTx(ctx, func(ctx context.Context) error {
		var actor string
		err := database.Q(ctx).QueryRow(ctx, `
			SELECT u.id::text FROM users u JOIN roles r ON r.id = u.role_id WHERE u.login = $1 AND u.status = 'ACTIVE' AND r.code = 'ADMIN'`, auth.NormalizeLogin(login)).Scan(&actor)
		if db.NoRows(err) {
			return errors.New("the login is not an active administrator")
		}
		if err != nil {
			return err
		}
		var attempts int
		err = database.Q(ctx).QueryRow(ctx, `SELECT attempt_count FROM outbox_events WHERE id = $1 AND dead_at IS NOT NULL FOR UPDATE`, eventID).Scan(&attempts)
		if db.NoRows(err) {
			return errors.New("no dead letter has that ID")
		}
		if err != nil {
			return err
		}
		if _, err := database.Q(ctx).Exec(ctx, `UPDATE outbox_events SET dead_at = NULL, attempt_count = 0, next_attempt_at = $2 WHERE id = $1`, eventID, now()); err != nil {
			return err
		}
		return trail.Record(ctx, auditapp.Entry{Action: audit.ActionOutboxRedriven, Actor: auditapp.User(actor), EntityID: eventID, Reason: string(audit.ReasonApprovedRedrive),
			Before: map[string]any{"attempt_count": attempts, "status": "DEAD_LETTER"}, After: map[string]any{"attempt_count": 0, "status": "PENDING"}})
	})
}
