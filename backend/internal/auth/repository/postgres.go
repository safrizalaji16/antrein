// Package repository persists internal sessions in PostgreSQL.
package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	auth "github.com/safrizalaji16/antrein/backend/internal/auth/domain"
	"github.com/safrizalaji16/antrein/backend/internal/platform/db"
	"github.com/safrizalaji16/antrein/backend/internal/platform/fault"
)

type Postgres struct{ DB *db.DB }

var _ auth.Repository = Postgres{}

func one(err error) error {
	if db.NoRows(err) {
		return fault.ErrNotFound
	}
	return err
}

func (p Postgres) account(ctx context.Context, where, value string) (auth.Account, error) {
	var account auth.Account
	err := p.DB.Q(ctx).QueryRow(ctx, `SELECT id, password_hash, status = 'ACTIVE' FROM users WHERE `+where, value).
		Scan(&account.ID, &account.PasswordHash, &account.Active)
	return account, one(err)
}

func (p Postgres) AccountByLogin(ctx context.Context, login string) (auth.Account, error) {
	return p.account(ctx, "login = $1", login)
}

func (p Postgres) AccountByID(ctx context.Context, userID string) (auth.Account, error) {
	return p.account(ctx, "id = $1", userID)
}

func (p Postgres) SetPassword(ctx context.Context, userID, hash string, now time.Time) error {
	_, err := p.DB.Q(ctx).Exec(ctx, `UPDATE users SET password_hash = $2, updated_at = $3 WHERE id = $1`, userID, hash, now)
	return err
}

func (p Postgres) TouchLogin(ctx context.Context, userID string, now time.Time) error {
	_, err := p.DB.Q(ctx).Exec(ctx, `UPDATE users SET last_login_at = $2 WHERE id = $1`, userID, now)
	return err
}

func (p Postgres) CreateFamily(ctx context.Context, f auth.Family) error {
	_, err := p.DB.Q(ctx).Exec(ctx, `INSERT INTO auth_session_families (id, user_id, created_at, absolute_expires_at) VALUES ($1, $2, $3, $4)`,
		f.ID, f.UserID, f.CreatedAt, f.ExpiresAt)
	return err
}

func (p Postgres) AddCredential(ctx context.Context, id, familyID, kind string, digest []byte, issued, expires time.Time) error {
	_, err := p.DB.Q(ctx).Exec(ctx, `INSERT INTO auth_credentials (id, family_id, kind, digest, issued_at, expires_at) VALUES ($1, $2, $3, $4, $5, $6)`,
		id, familyID, kind, digest, issued, expires)
	return err
}

func (p Postgres) PrincipalByAccess(ctx context.Context, digest []byte, now time.Time) (auth.Principal, error) {
	var principal auth.Principal
	err := p.DB.Q(ctx).QueryRow(ctx, `
		SELECT u.id, u.name, u.login, r.code, r.name, r.global_scope, f.id, LEAST(c.expires_at, f.absolute_expires_at),
			ARRAY(SELECT permission FROM role_permissions WHERE role_id = r.id ORDER BY permission),
			ARRAY(SELECT location_id::text FROM user_locations WHERE user_id = u.id ORDER BY location_id)
		FROM auth_credentials c
		JOIN auth_session_families f ON f.id = c.family_id
		JOIN users u ON u.id = f.user_id
		JOIN roles r ON r.id = u.role_id
		WHERE c.digest = $1 AND c.kind = 'ACCESS' AND c.consumed_at IS NULL AND c.expires_at > $2
			AND f.revoked_at IS NULL AND f.absolute_expires_at > $2 AND u.status = 'ACTIVE'`, digest, now).
		Scan(&principal.UserID, &principal.Name, &principal.Login, &principal.Role, &principal.RoleName, &principal.Global, &principal.FamilyID,
			&principal.ExpiresAt, &principal.Permissions, &principal.LocationIDs)
	return principal, one(err)
}

func (p Postgres) FamilyByDigest(ctx context.Context, digest []byte) (auth.Family, error) {
	var family auth.Family
	err := p.DB.Q(ctx).QueryRow(ctx, `
		SELECT f.id, f.user_id, f.created_at, f.absolute_expires_at
		FROM auth_credentials c JOIN auth_session_families f ON f.id = c.family_id
		WHERE c.digest = $1 AND f.revoked_at IS NULL`, digest).Scan(&family.ID, &family.UserID, &family.CreatedAt, &family.ExpiresAt)
	return family, one(err)
}

func (p Postgres) LockRefresh(ctx context.Context, digest []byte) (auth.Refresh, error) {
	var state auth.Refresh
	err := p.DB.Q(ctx).QueryRow(ctx, `
		SELECT c.id, c.consumed_at IS NOT NULL, c.expires_at, f.id, f.user_id, f.created_at, f.absolute_expires_at, f.revoked_at IS NOT NULL, u.status = 'ACTIVE'
		FROM auth_credentials c
		JOIN auth_session_families f ON f.id = c.family_id
		JOIN users u ON u.id = f.user_id
		WHERE c.digest = $1 AND c.kind = 'REFRESH'
		FOR UPDATE OF f, c`, digest).
		Scan(&state.CredentialID, &state.Consumed, &state.CredentialUntil, &state.Family.ID, &state.Family.UserID, &state.Family.CreatedAt,
			&state.Family.ExpiresAt, &state.Revoked, &state.UserActive)
	return state, one(err)
}

func (p Postgres) ConsumeRefresh(ctx context.Context, credentialID string, now time.Time) error {
	_, err := p.DB.Q(ctx).Exec(ctx, `UPDATE auth_credentials SET consumed_at = $2 WHERE id = $1 AND consumed_at IS NULL`, credentialID, now)
	return err
}

func (p Postgres) ExpireAccess(ctx context.Context, familyID string, now time.Time) error {
	_, err := p.DB.Q(ctx).Exec(ctx, `UPDATE auth_credentials SET consumed_at = $2 WHERE family_id = $1 AND kind = 'ACCESS' AND consumed_at IS NULL`, familyID, now)
	return err
}

func (p Postgres) RevokeFamily(ctx context.Context, familyID, reason string, now time.Time) (bool, error) {
	tag, err := p.DB.Q(ctx).Exec(ctx, `UPDATE auth_session_families SET revoked_at = $2, revoke_reason = $3 WHERE id = $1 AND revoked_at IS NULL`, familyID, now, reason)
	return tag.RowsAffected() == 1, err
}

func (p Postgres) RevokeUser(ctx context.Context, userID, reason string, now time.Time) ([]string, error) {
	rows, err := p.DB.Q(ctx).Query(ctx, `
		UPDATE auth_session_families SET revoked_at = $2, revoke_reason = $3
		WHERE user_id = $1 AND revoked_at IS NULL AND absolute_expires_at > $2 RETURNING id::text`, userID, now, reason)
	return db.Collect(rows, err, pgx.RowTo[string])
}
