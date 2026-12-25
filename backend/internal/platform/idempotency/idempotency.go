// Package idempotency makes retryable mutations execute at most once. The key
// is claimed in the caller's PostgreSQL transaction, so a concurrent duplicate
// waits for the first commit and then replays its response.
package idempotency

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"time"

	"github.com/safrizalaji16/antrein/backend/internal/platform/clock"
	"github.com/safrizalaji16/antrein/backend/internal/platform/db"
	"github.com/safrizalaji16/antrein/backend/internal/platform/fault"
	"github.com/safrizalaji16/antrein/backend/internal/platform/secure"
)

// Retention follows PRIVACY_POLICY_V1.
const Retention = 24 * time.Hour

var (
	ErrKeyRequired = fault.New(fault.KindInvalid, "IDEMPOTENCY_KEY_REQUIRED", "Permintaan tidak dapat diproses tanpa kunci pengaman kirim ulang.")
	ErrConflict    = fault.Conflict("IDEMPOTENCY_CONFLICT", "Permintaan ini sudah dipakai untuk data yang berbeda. Muat ulang halaman lalu coba lagi.")

	keyPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{8,128}$`)
)

// Store persists claims. Responses are encrypted because a booking response
// embeds the public ticket capability, which must never be stored in the clear.
type Store struct {
	DB     *db.DB
	Cipher *secure.Cipher
	Digest *secure.Digest
	Now    clock.Clock
}

// Request identifies one user intent.
type Request struct {
	Scope       string // operation plus principal
	Key         string
	Fingerprint any // normalized request content
}

// Run executes work once per key and returns the original result on replay.
func Run[T any](ctx context.Context, store *Store, request Request, work func(ctx context.Context) (T, error)) (T, error) {
	var result T
	if !keyPattern.MatchString(request.Key) {
		return result, ErrKeyRequired
	}
	content, err := json.Marshal(request.Fingerprint)
	if err != nil {
		return result, fmt.Errorf("encode fingerprint: %w", err)
	}
	keyDigest := store.Digest.Sum("key", request.Scope, request.Key)
	fingerprint := store.Digest.Sum("fingerprint", request.Scope, string(content))
	aad := "idempotency:" + hex.EncodeToString(keyDigest)

	err = store.DB.InTx(ctx, func(ctx context.Context) error {
		now := store.Now()
		tag, err := store.DB.Q(ctx).Exec(ctx, `
			INSERT INTO idempotency_keys (scope, key_digest, fingerprint, created_at, expires_at)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (scope, key_digest) DO UPDATE
			SET fingerprint = EXCLUDED.fingerprint, response = NULL, created_at = EXCLUDED.created_at, expires_at = EXCLUDED.expires_at
			WHERE idempotency_keys.expires_at <= $4`,
			request.Scope, keyDigest, fingerprint, now, now.Add(Retention))
		if err != nil {
			return fmt.Errorf("claim idempotency key: %w", err)
		}
		if tag.RowsAffected() == 0 {
			var storedFingerprint, stored []byte
			if err := store.DB.Q(ctx).QueryRow(ctx, `SELECT fingerprint, response FROM idempotency_keys WHERE scope = $1 AND key_digest = $2`,
				request.Scope, keyDigest).Scan(&storedFingerprint, &stored); err != nil {
				return fmt.Errorf("load idempotent response: %w", err)
			}
			if !bytes.Equal(storedFingerprint, fingerprint) {
				return ErrConflict
			}
			body, err := store.Cipher.Open(stored, aad)
			if err != nil {
				return fmt.Errorf("open idempotent response: %w", err)
			}
			return json.Unmarshal([]byte(body), &result)
		}
		if result, err = work(ctx); err != nil {
			return err
		}
		body, err := json.Marshal(result)
		if err != nil {
			return fmt.Errorf("encode idempotent response: %w", err)
		}
		_, err = store.DB.Q(ctx).Exec(ctx, `UPDATE idempotency_keys SET response = $3 WHERE scope = $1 AND key_digest = $2`,
			request.Scope, keyDigest, store.Cipher.Seal(string(body), aad))
		return err
	})
	if err != nil {
		var zero T
		return zero, err
	}
	return result, nil
}
