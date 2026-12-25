// Package app administers services within the approved policy bounds.
package app

import (
	"context"

	auditapp "github.com/safrizalaji16/antrein/backend/internal/audit/app"
	audit "github.com/safrizalaji16/antrein/backend/internal/audit/domain"
	auth "github.com/safrizalaji16/antrein/backend/internal/auth/domain"
	locations "github.com/safrizalaji16/antrein/backend/internal/locations/domain"
	"github.com/safrizalaji16/antrein/backend/internal/platform/clock"
	"github.com/safrizalaji16/antrein/backend/internal/platform/db"
	"github.com/safrizalaji16/antrein/backend/internal/platform/ids"
	"github.com/safrizalaji16/antrein/backend/internal/platform/outbox"
	schedules "github.com/safrizalaji16/antrein/backend/internal/schedules/domain"
	services "github.com/safrizalaji16/antrein/backend/internal/services/domain"
)

// CapacityGuard rejects changes that undercut already issued tickets.
type CapacityGuard interface {
	Protect(ctx context.Context, location locations.Location, before, after []schedules.Rules, date string, mutate func(ctx context.Context) error, review func(before, after schedules.Day) error) error
}

type Service struct {
	Repo      services.Repository
	Locations locations.Repository
	Guard     CapacityGuard
	Tx        db.Transactor
	Audit     *auditapp.Service
	Outbox    *outbox.Writer
	Now       clock.Clock
}

func (s *Service) List(ctx context.Context, actor auth.Principal, locationID string) ([]services.Service, error) {
	if err := actor.Require(auth.ServicesManage, locationID); err != nil {
		return nil, err
	}
	return s.Repo.List(ctx, actor.Scope(), locationID)
}

func snapshot(service services.Service) map[string]any {
	return map[string]any{"status": service.Status, "prefix": service.Prefix, "average_duration_minutes": service.DurationMinutes, "capacity": service.Capacity,
		"booking_horizon_days": service.HorizonDays, "cutoff_minutes": service.CutoffMinutes}
}

func (s *Service) Create(ctx context.Context, actor auth.Principal, service services.Service) (services.Service, error) {
	if err := actor.Require(auth.ServicesManage, service.LocationID); err != nil {
		return service, err
	}
	service = service.Normalize()
	service.ID, service.Status = ids.New(), services.Active
	if err := service.Validate(); err != nil {
		return service, err
	}
	return service, s.Tx.InTx(ctx, func(ctx context.Context) error {
		if _, err := s.Locations.Share(ctx, service.LocationID); err != nil {
			return err
		}
		if err := s.Repo.Insert(ctx, service, s.Now()); err != nil {
			return err
		}
		if err := s.Audit.Record(ctx, auditapp.Entry{Action: audit.ActionServiceUpdated, Actor: auditapp.User(actor.UserID), EntityID: service.ID, LocationID: service.LocationID, After: snapshot(service)}); err != nil {
			return err
		}
		return s.Outbox.Append(ctx, outbox.Event{Type: outbox.ServiceUpdated, LocationID: service.LocationID, ServiceIDs: []string{service.ID}})
	})
}

// Update applies prospectively: existing tickets keep their policy snapshot.
func (s *Service) Update(ctx context.Context, actor auth.Principal, id string, input services.Service) (services.Service, error) {
	var updated services.Service
	err := s.Tx.InTx(ctx, func(ctx context.Context) error {
		current, err := s.Repo.Lock(ctx, id)
		if err != nil {
			return err
		}
		if err := actor.RequireResource(auth.ServicesManage, current.LocationID); err != nil {
			return err
		}
		updated = input.Normalize()
		updated.ID, updated.LocationID, updated.Code, updated.ActiveTickets = current.ID, current.LocationID, current.Code, current.ActiveTickets
		if err := updated.Validate(); err != nil {
			return err
		}
		// A reused prefix could show two identical numbers on one display.
		if updated.Prefix != current.Prefix && current.ActiveTickets > 0 {
			return services.ErrPrefixInUse
		}
		location, err := s.Locations.Get(ctx, current.LocationID)
		if err != nil {
			return err
		}
		if err := s.Guard.Protect(ctx, location, []schedules.Rules{current.Rules()}, []schedules.Rules{updated.Rules()}, "", func(ctx context.Context) error {
			return s.Repo.Update(ctx, updated, s.Now())
		}, nil); err != nil {
			return err
		}
		if err := s.record(ctx, actor, current, updated); err != nil {
			return err
		}
		event := outbox.ServiceUpdated
		if updated.Status == services.Inactive && current.Status == services.Active {
			event = outbox.ServiceClosed
		}
		return s.Outbox.Append(ctx, outbox.Event{Type: event, LocationID: current.LocationID, ServiceIDs: []string{id}})
	})
	return updated, err
}

func (s *Service) record(ctx context.Context, actor auth.Principal, current, updated services.Service) error {
	entry := auditapp.Entry{Action: audit.ActionServiceUpdated, Actor: auditapp.User(actor.UserID), EntityID: current.ID, LocationID: current.LocationID, Before: snapshot(current), After: snapshot(updated)}
	entries := []auditapp.Entry{entry}
	reason := string(audit.ReasonApprovedConfigurationChange)
	if current.Status != updated.Status {
		entry.Action, entry.Reason = audit.ActionServiceStatusChanged, reason
		entries = append(entries, entry)
	}
	if current.Capacity != updated.Capacity {
		entry.Action, entry.Reason = audit.ActionCapacityUpdated, reason
		entry.Before, entry.After = map[string]any{"service_id": current.ID, "capacity": current.Capacity}, map[string]any{"service_id": current.ID, "capacity": updated.Capacity}
		entries = append(entries, entry)
	}
	if current.OpensBeforeMinutes != updated.OpensBeforeMinutes || current.ToleranceMinutes != updated.ToleranceMinutes {
		entry.Action, entry.Reason = audit.ActionCheckInPolicyUpdated, reason
		entry.Before = map[string]any{"opens_before_minutes": current.OpensBeforeMinutes, "deadline_after_minutes": current.ToleranceMinutes}
		entry.After = map[string]any{"opens_before_minutes": updated.OpensBeforeMinutes, "deadline_after_minutes": updated.ToleranceMinutes}
		entries = append(entries, entry)
	}
	for _, item := range entries {
		if err := s.Audit.Record(ctx, item); err != nil {
			return err
		}
	}
	return nil
}
