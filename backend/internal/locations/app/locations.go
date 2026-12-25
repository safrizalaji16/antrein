// Package app administers locations and lists them publicly.
package app

import (
	"context"

	auditapp "github.com/safrizalaji16/antrein/backend/internal/audit/app"
	audit "github.com/safrizalaji16/antrein/backend/internal/audit/domain"
	auth "github.com/safrizalaji16/antrein/backend/internal/auth/domain"
	locations "github.com/safrizalaji16/antrein/backend/internal/locations/domain"
	"github.com/safrizalaji16/antrein/backend/internal/platform/clock"
	"github.com/safrizalaji16/antrein/backend/internal/platform/db"
	"github.com/safrizalaji16/antrein/backend/internal/platform/fault"
	"github.com/safrizalaji16/antrein/backend/internal/platform/ids"
	"github.com/safrizalaji16/antrein/backend/internal/platform/outbox"
)

type Service struct {
	Repo   locations.Repository
	Tx     db.Transactor
	Audit  *auditapp.Service
	Outbox *outbox.Writer
	Now    clock.Clock
}

// Public lists locations that currently accept customers.
func (s *Service) Public(ctx context.Context) ([]locations.Location, error) {
	return s.Repo.ListActive(ctx)
}

// Assigned lists every location the internal user may work in.
func (s *Service) Assigned(ctx context.Context, actor auth.Principal) ([]locations.Location, error) {
	return s.Repo.List(ctx, actor.Scope())
}

func (s *Service) List(ctx context.Context, actor auth.Principal) ([]locations.Location, error) {
	if err := actor.Require(auth.LocationsManage, ""); err != nil {
		return nil, err
	}
	return s.Repo.List(ctx, actor.Scope())
}

func snapshot(location locations.Location) map[string]any {
	return map[string]any{"status": location.Status, "timezone": location.Timezone}
}

// Create is reserved for the global Administrator: a scoped administrator has
// no authority over a location that does not exist yet.
func (s *Service) Create(ctx context.Context, actor auth.Principal, location locations.Location) (locations.Location, error) {
	if err := actor.Require(auth.LocationsManage, ""); err != nil {
		return location, err
	}
	if !actor.Global {
		return location, fault.ErrForbidden
	}
	location = location.Normalize()
	location.ID, location.Status = ids.New(), locations.Active
	if err := location.Validate(); err != nil {
		return location, err
	}
	return location, s.Tx.InTx(ctx, func(ctx context.Context) error {
		if err := s.Repo.Insert(ctx, location, s.Now()); err != nil {
			return err
		}
		return s.Audit.Record(ctx, auditapp.Entry{Action: audit.ActionLocationUpdated, Actor: auditapp.User(actor.UserID), EntityID: location.ID, LocationID: location.ID, After: snapshot(location)})
	})
}

// Update replaces editable fields. The code is immutable because printed and
// shared public links contain it.
func (s *Service) Update(ctx context.Context, actor auth.Principal, id string, input locations.Location) (locations.Location, error) {
	if err := actor.RequireResource(auth.LocationsManage, id); err != nil {
		return input, err
	}
	var updated locations.Location
	err := s.Tx.InTx(ctx, func(ctx context.Context) error {
		current, err := s.Repo.Lock(ctx, id)
		if err != nil {
			return err
		}
		updated = input.Normalize()
		updated.ID, updated.Code = current.ID, current.Code
		if err := updated.Validate(); err != nil {
			return err
		}
		if updated.Timezone != current.Timezone {
			active, err := s.Repo.HasActiveTickets(ctx, id)
			if err != nil {
				return err
			}
			if active {
				return locations.ErrTimezoneLocked
			}
		}
		if err := s.Repo.Update(ctx, updated, s.Now()); err != nil {
			return err
		}
		entry := auditapp.Entry{Action: audit.ActionLocationUpdated, Actor: auditapp.User(actor.UserID), EntityID: id, LocationID: id, Before: snapshot(current), After: snapshot(updated)}
		if updated.Status != current.Status {
			entry.Action, entry.Reason = audit.ActionLocationStatusChanged, string(audit.ReasonApprovedConfigurationChange)
		}
		if err := s.Audit.Record(ctx, entry); err != nil {
			return err
		}
		return s.Outbox.Append(ctx, outbox.Event{Type: outbox.LocationUpdated, LocationID: id})
	})
	return updated, err
}
