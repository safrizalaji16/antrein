// Package app validates, redacts, and appends audit records.
package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	audit "github.com/safrizalaji16/antrein/backend/internal/audit/domain"
	auth "github.com/safrizalaji16/antrein/backend/internal/auth/domain"
	"github.com/safrizalaji16/antrein/backend/internal/platform/clock"
	"github.com/safrizalaji16/antrein/backend/internal/platform/fault"
	"github.com/safrizalaji16/antrein/backend/internal/platform/ids"
	"github.com/safrizalaji16/antrein/backend/internal/platform/metrics"
	"github.com/safrizalaji16/antrein/backend/internal/platform/reqctx"
)

// Actor identifies who performed an action.
type Actor struct {
	Type          audit.ActorType
	ID            string
	System        string
	PolicyVersion string
}

func User(id string) Actor     { return Actor{Type: audit.ActorUser, ID: id} }
func Customer(id string) Actor { return Actor{Type: audit.ActorCustomer, ID: id} }

// Anonymous attributes unauthenticated security events.
var Anonymous = Actor{Type: audit.ActorAnonymous}

// Entry is one audited change.
type Entry struct {
	Action     audit.Action
	Actor      Actor
	EntityID   string
	LocationID string
	Reason     string
	Before     map[string]any
	After      map[string]any
}

// Service writes and searches the audit trail.
type Service struct {
	Repo    audit.Repository
	Metrics *metrics.Registry // nil in the operator tool
	Now     clock.Clock
}

// failed counts a missing audit row by action. The caller's change rolls back.
func (s *Service) failed(action audit.Action) {
	if s.Metrics != nil {
		s.Metrics.Inc("antrein_audit_failures_total", "action", string(action))
	}
}

// Record appends an entry using the transaction in ctx, so a critical change
// and its audit row commit or roll back together.
func (s *Service) Record(ctx context.Context, entry Entry) error {
	definition, ok := audit.DefinitionFor(entry.Action)
	if !ok {
		return fmt.Errorf("%w: %q", audit.ErrUnknownAction, entry.Action)
	}
	meta := reqctx.From(ctx)
	if err := audit.ValidateContext(entry.Action, audit.Context{
		ActorType: entry.Actor.Type, ActorID: entry.Actor.ID, SystemActor: entry.Actor.System, PolicyVersion: entry.Actor.PolicyVersion,
		EntityID: entry.EntityID, RequestID: meta.RequestID, LocationID: entry.LocationID, Reason: entry.Reason,
	}); err != nil {
		if errors.Is(err, audit.ErrReasonRequired) || errors.Is(err, audit.ErrReasonInvalid) {
			return fault.InvalidField("reason", "Pilih alasan yang tersedia.")
		}
		s.failed(entry.Action)
		return fmt.Errorf("audit %s: %w", entry.Action, err)
	}
	record := audit.Record{
		ID: ids.New(), Action: entry.Action, Entity: definition.Entity, EntityID: entry.EntityID,
		ActorType: entry.Actor.Type, ActorID: entry.Actor.ID, SystemActor: entry.Actor.System, PolicyVersion: entry.Actor.PolicyVersion,
		LocationID: entry.LocationID, Reason: entry.Reason, RequestID: meta.RequestID, OccurredAt: s.Now(),
	}
	if entry.Before != nil {
		record.Before = audit.Redact(definition.Entity, entry.Before)
	}
	if entry.After != nil {
		record.After = audit.Redact(definition.Entity, entry.After)
	}
	if definition.NetworkContextRelevant {
		record.IPAddress, record.UserAgent = meta.IP, meta.UserAgent
	}
	if err := s.Repo.Insert(ctx, record); err != nil {
		s.failed(entry.Action)
		return fmt.Errorf("append audit %s: %w", entry.Action, err)
	}
	return nil
}

// Search returns audit rows inside the caller's authorized scope.
func (s *Service) Search(ctx context.Context, actor auth.Principal, filter audit.Filter) ([]audit.Record, error) {
	if err := actor.Require(auth.AuditRead, filter.LocationID); err != nil {
		return nil, err
	}
	if !filter.From.IsZero() && !filter.To.IsZero() && filter.To.Before(filter.From) {
		return nil, fault.InvalidField("to", "Tanggal akhir harus setelah tanggal awal.")
	}
	if filter.To.IsZero() {
		filter.To = s.Now().Add(time.Minute)
	}
	filter.Locations = actor.Scope()
	return s.Repo.Search(ctx, filter)
}
