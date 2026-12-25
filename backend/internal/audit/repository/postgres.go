// Package repository persists audit rows in PostgreSQL.
package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"

	audit "github.com/safrizalaji16/antrein/backend/internal/audit/domain"
	"github.com/safrizalaji16/antrein/backend/internal/platform/db"
)

type Postgres struct{ DB *db.DB }

var _ audit.Repository = Postgres{}

func encode(data map[string]any) (any, error) {
	if data == nil {
		return nil, nil
	}
	return json.Marshal(data)
}

func (p Postgres) Insert(ctx context.Context, r audit.Record) error {
	before, err := encode(r.Before)
	if err != nil {
		return err
	}
	after, err := encode(r.After)
	if err != nil {
		return err
	}
	_, err = p.DB.Q(ctx).Exec(ctx, `
		INSERT INTO audit_logs (id, action, entity_type, entity_id, actor_type, actor_id, system_actor, policy_version, location_id,
			reason, before_data, after_data, request_id, ip_address, user_agent, occurred_at)
		VALUES ($1, $2, $3, $4, $5, NULLIF($6, '')::uuid, NULLIF($7, ''), NULLIF($8, ''), NULLIF($9, '')::uuid,
			NULLIF($10, ''), $11, $12, $13, NULLIF($14, ''), NULLIF($15, ''), $16)`,
		r.ID, string(r.Action), string(r.Entity), r.EntityID, string(r.ActorType), r.ActorID, r.SystemActor, r.PolicyVersion, r.LocationID,
		r.Reason, before, after, r.RequestID, r.IPAddress, r.UserAgent, r.OccurredAt)
	return err
}

func (p Postgres) Search(ctx context.Context, f audit.Filter) ([]audit.Record, error) {
	optionalTime := func(set bool, value any) any {
		if set {
			return value
		}
		return nil
	}
	rows, err := p.DB.Q(ctx).Query(ctx, `
		SELECT a.id, a.action, a.entity_type, a.entity_id, a.actor_type, coalesce(a.actor_id::text, ''), coalesce(u.name, ''),
			coalesce(a.system_actor, ''), coalesce(a.policy_version, ''), coalesce(a.location_id::text, ''), coalesce(a.reason, ''),
			a.before_data, a.after_data, a.request_id, coalesce(a.ip_address, ''), a.occurred_at
		FROM audit_logs a
		LEFT JOIN users u ON u.id = a.actor_id
		WHERE ($1::uuid[] IS NULL OR a.location_id = ANY ($1))
			AND ($2 = '' OR a.location_id = NULLIF($2, '')::uuid)
			AND ($3 = '' OR a.action = $3)
			AND ($4 = '' OR a.entity_type = $4)
			AND ($5 = '' OR a.actor_id = NULLIF($5, '')::uuid)
			AND ($6::timestamptz IS NULL OR a.occurred_at >= $6)
			AND a.occurred_at < $7
			AND ($8::timestamptz IS NULL OR (a.occurred_at, a.id) < ($8, NULLIF($9, '')::uuid))
		ORDER BY a.occurred_at DESC, a.id DESC
		LIMIT $10`,
		f.Locations, f.LocationID, f.Action, f.EntityType, f.ActorID,
		optionalTime(!f.From.IsZero(), f.From), f.To, optionalTime(!f.BeforeTime.IsZero(), f.BeforeTime), f.BeforeID, f.Limit)
	return db.Collect(rows, err, func(row pgx.CollectableRow) (audit.Record, error) {
		var r audit.Record
		var before, after []byte
		if err := row.Scan(&r.ID, &r.Action, &r.Entity, &r.EntityID, &r.ActorType, &r.ActorID, &r.ActorName, &r.SystemActor, &r.PolicyVersion,
			&r.LocationID, &r.Reason, &before, &after, &r.RequestID, &r.IPAddress, &r.OccurredAt); err != nil {
			return r, err
		}
		for source, target := range map[*[]byte]*map[string]any{&before: &r.Before, &after: &r.After} {
			if *source != nil {
				if err := json.Unmarshal(*source, target); err != nil {
					return r, fmt.Errorf("decode audit payload: %w", err)
				}
			}
		}
		return r, nil
	})
}
