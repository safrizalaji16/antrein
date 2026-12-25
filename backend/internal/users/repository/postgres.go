// Package repository persists internal accounts in PostgreSQL.
package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/safrizalaji16/antrein/backend/internal/platform/db"
	"github.com/safrizalaji16/antrein/backend/internal/platform/fault"
	users "github.com/safrizalaji16/antrein/backend/internal/users/domain"
)

type Postgres struct{ DB *db.DB }

var _ users.Repository = Postgres{}

const selectUser = `
	SELECT u.id, u.name, u.login, r.code, r.name, r.id, r.global_scope, u.status, u.last_login_at, u.created_at,
		ARRAY(SELECT location_id::text FROM user_locations WHERE user_id = u.id ORDER BY location_id)
	FROM users u JOIN roles r ON r.id = u.role_id `

func scan(row pgx.CollectableRow) (users.User, error) {
	var u users.User
	err := row.Scan(&u.ID, &u.Name, &u.Login, &u.Role, &u.RoleName, &u.RoleID, &u.GlobalScope, &u.Status, &u.LastLoginAt, &u.CreatedAt, &u.LocationIDs)
	return u, err
}

// List hides accounts that are not entirely inside a scoped administrator's
// locations, because such accounts cannot be managed by that administrator.
func (p Postgres) List(ctx context.Context, scope []string) ([]users.User, error) {
	rows, err := p.DB.Q(ctx).Query(ctx, selectUser+`
		WHERE u.anonymized_at IS NULL AND ($1::uuid[] IS NULL OR (NOT r.global_scope AND r.code IN ('OFFICER', 'SUPERVISOR')
			AND EXISTS (SELECT FROM user_locations WHERE user_id = u.id)
			AND NOT EXISTS (SELECT FROM user_locations WHERE user_id = u.id AND location_id <> ALL ($1))))
		ORDER BY u.status, lower(u.name), u.id`, scope)
	return db.Collect(rows, err, scan)
}

func (p Postgres) Lock(ctx context.Context, id string) (users.User, error) {
	rows, err := p.DB.Q(ctx).Query(ctx, selectUser+`WHERE u.id = $1 AND u.anonymized_at IS NULL FOR UPDATE OF u`, id)
	items, err := db.Collect(rows, err, scan)
	if err != nil {
		return users.User{}, err
	}
	if len(items) == 0 {
		return users.User{}, fault.ErrNotFound
	}
	return items[0], nil
}

func duplicate(err error) error {
	if db.UniqueViolation(err) == "uq_users_login" {
		return users.ErrLoginTaken
	}
	return err
}

func (p Postgres) Insert(ctx context.Context, u users.User, hash string) error {
	_, err := p.DB.Q(ctx).Exec(ctx, `
		INSERT INTO users (id, organization_id, role_id, name, login, password_hash, status, created_at, updated_at)
		SELECT $1, id, $2, $3, $4, $5, $6, $7, $7 FROM organizations ORDER BY created_at LIMIT 1`,
		u.ID, u.RoleID, u.Name, u.Login, hash, u.Status, u.CreatedAt)
	return duplicate(err)
}

func (p Postgres) Update(ctx context.Context, u users.User, now time.Time) error {
	_, err := p.DB.Q(ctx).Exec(ctx, `
		UPDATE users SET role_id = $2, name = $3, login = $4, status = $5, updated_at = $6,
			deactivated_at = CASE WHEN $5 = 'ACTIVE' THEN NULL ELSE coalesce(deactivated_at, $6) END
		WHERE id = $1`, u.ID, u.RoleID, u.Name, u.Login, u.Status, now)
	return duplicate(err)
}

func (p Postgres) SetPassword(ctx context.Context, id, hash string, now time.Time) error {
	_, err := p.DB.Q(ctx).Exec(ctx, `UPDATE users SET password_hash = $2, updated_at = $3 WHERE id = $1`, id, hash, now)
	return err
}

func (p Postgres) GrantLocation(ctx context.Context, userID, locationID string) error {
	tag, err := p.DB.Q(ctx).Exec(ctx, `INSERT INTO user_locations (user_id, location_id) SELECT $1, id FROM locations WHERE id = $2`, userID, locationID)
	if err == nil && tag.RowsAffected() == 0 {
		return fault.InvalidField("locationIds", "Lokasi tidak ditemukan.")
	}
	return err
}

func (p Postgres) RevokeLocation(ctx context.Context, userID, locationID string) error {
	_, err := p.DB.Q(ctx).Exec(ctx, `DELETE FROM user_locations WHERE user_id = $1 AND location_id = $2`, userID, locationID)
	return err
}

func (p Postgres) Roles(ctx context.Context) ([]users.Role, error) {
	rows, err := p.DB.Q(ctx).Query(ctx, `
		SELECT id, code, name, global_scope, ARRAY(SELECT permission FROM role_permissions WHERE role_id = roles.id ORDER BY permission)
		FROM roles ORDER BY id`)
	return db.Collect(rows, err, func(row pgx.CollectableRow) (users.Role, error) {
		var r users.Role
		err := row.Scan(&r.ID, &r.Code, &r.Name, &r.GlobalScope, &r.Permissions)
		return r, err
	})
}

func (p Postgres) HasActiveCounterSession(ctx context.Context, userID string) (bool, error) {
	var busy bool
	err := p.DB.Q(ctx).QueryRow(ctx, `SELECT EXISTS (SELECT FROM counter_sessions WHERE officer_id = $1 AND status = 'ACTIVE')`, userID).Scan(&busy)
	return busy, err
}

// OtherActiveAdmins locks the remaining administrators so two concurrent
// deactivations cannot both see the other as still active.
func (p Postgres) OtherActiveAdmins(ctx context.Context, userID string) (int, error) {
	rows, err := p.DB.Q(ctx).Query(ctx, `
		SELECT u.id::text FROM users u JOIN roles r ON r.id = u.role_id
		WHERE r.global_scope AND u.status = 'ACTIVE' AND u.id <> $1 ORDER BY u.id FOR UPDATE OF u`, userID)
	items, err := db.Collect(rows, err, pgx.RowTo[string])
	return len(items), err
}
