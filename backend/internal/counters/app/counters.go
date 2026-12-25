// Package app administers counters and opens or closes officer sessions.
package app

import (
	"context"
	"slices"
	"strings"

	auditapp "github.com/safrizalaji16/antrein/backend/internal/audit/app"
	audit "github.com/safrizalaji16/antrein/backend/internal/audit/domain"
	auth "github.com/safrizalaji16/antrein/backend/internal/auth/domain"
	counters "github.com/safrizalaji16/antrein/backend/internal/counters/domain"
	locations "github.com/safrizalaji16/antrein/backend/internal/locations/domain"
	"github.com/safrizalaji16/antrein/backend/internal/platform/clock"
	"github.com/safrizalaji16/antrein/backend/internal/platform/db"
	"github.com/safrizalaji16/antrein/backend/internal/platform/fault"
	"github.com/safrizalaji16/antrein/backend/internal/platform/ids"
	"github.com/safrizalaji16/antrein/backend/internal/platform/outbox"
)

type Service struct {
	Repo      counters.Repository
	Locations locations.Repository
	Tx        db.Transactor
	Audit     *auditapp.Service
	Outbox    *outbox.Writer
	Now       clock.Clock
}

func (s *Service) List(ctx context.Context, actor auth.Principal, locationID string) ([]counters.Counter, error) {
	if err := actor.Require(auth.CountersManage, locationID); err != nil {
		return nil, err
	}
	return s.Repo.List(ctx, actor.Scope(), locationID)
}

// AtLocation lists active counters so an officer can pick one.
func (s *Service) AtLocation(ctx context.Context, actor auth.Principal, locationID string) ([]counters.Counter, error) {
	if err := actor.Require(auth.CountersOperate, locationID); err != nil {
		return nil, err
	}
	items, err := s.Repo.List(ctx, actor.Scope(), locationID)
	return slices.DeleteFunc(items, func(item counters.Counter) bool { return item.Status != counters.Active }), err
}

func snapshot(counter counters.Counter) map[string]any {
	return map[string]any{"status": counter.Status, "number": counter.Number, "location_id": counter.LocationID}
}

func normalize(counter counters.Counter) counters.Counter {
	counter.Name = strings.TrimSpace(counter.Name)
	counter.ServiceIDs = slices.Clone(counter.ServiceIDs)
	slices.Sort(counter.ServiceIDs)
	counter.ServiceIDs = slices.Compact(counter.ServiceIDs)
	return counter
}

func (s *Service) Create(ctx context.Context, actor auth.Principal, counter counters.Counter) (counters.Counter, error) {
	if err := actor.Require(auth.CountersManage, counter.LocationID); err != nil {
		return counter, err
	}
	counter = normalize(counter)
	counter.ID, counter.Status = ids.New(), counters.Active
	if err := counter.Validate(); err != nil {
		return counter, err
	}
	return counter, s.Tx.InTx(ctx, func(ctx context.Context) error {
		if err := s.Repo.Insert(ctx, counter, s.Now()); err != nil {
			return err
		}
		if err := s.Audit.Record(ctx, auditapp.Entry{Action: audit.ActionCounterUpdated, Actor: auditapp.User(actor.UserID), EntityID: counter.ID, LocationID: counter.LocationID, After: snapshot(counter)}); err != nil {
			return err
		}
		return s.associate(ctx, actor, counter, nil)
	})
}

// associate aligns supported services with counter.ServiceIDs.
func (s *Service) associate(ctx context.Context, actor auth.Principal, counter counters.Counter, previous []string) error {
	record := func(serviceID string, enabled bool) error {
		return s.Audit.Record(ctx, auditapp.Entry{Action: audit.ActionCounterServiceUpdated, Actor: auditapp.User(actor.UserID), EntityID: counter.ID, LocationID: counter.LocationID,
			After: map[string]any{"counter_id": counter.ID, "service_id": serviceID, "location_id": counter.LocationID, "enabled": enabled}})
	}
	for _, serviceID := range counter.ServiceIDs {
		if slices.Contains(previous, serviceID) {
			continue
		}
		if err := s.Repo.AddService(ctx, counter, serviceID); err != nil {
			return err
		}
		if err := record(serviceID, true); err != nil {
			return err
		}
	}
	for _, serviceID := range previous {
		if slices.Contains(counter.ServiceIDs, serviceID) {
			continue
		}
		if err := s.Repo.RemoveService(ctx, counter.ID, serviceID); err != nil {
			return err
		}
		if err := record(serviceID, false); err != nil {
			return err
		}
	}
	return nil
}

// Update is refused while an officer is working at the counter, so the
// session's services and the displayed counter number cannot change midway.
func (s *Service) Update(ctx context.Context, actor auth.Principal, id string, input counters.Counter) (counters.Counter, error) {
	var updated counters.Counter
	err := s.Tx.InTx(ctx, func(ctx context.Context) error {
		current, err := s.Repo.Lock(ctx, id)
		if err != nil {
			return err
		}
		if err := actor.RequireResource(auth.CountersManage, current.LocationID); err != nil {
			return err
		}
		if current.Session != nil {
			return counters.ErrCounterInUse
		}
		updated = normalize(input)
		updated.ID, updated.LocationID = current.ID, current.LocationID
		if err := updated.Validate(); err != nil {
			return err
		}
		if err := s.Repo.Update(ctx, updated, s.Now()); err != nil {
			return err
		}
		if err := s.Audit.Record(ctx, auditapp.Entry{Action: audit.ActionCounterUpdated, Actor: auditapp.User(actor.UserID), EntityID: id, LocationID: current.LocationID, Before: snapshot(current), After: snapshot(updated)}); err != nil {
			return err
		}
		if err := s.associate(ctx, actor, updated, current.ServiceIDs); err != nil {
			return err
		}
		return s.Outbox.Append(ctx, outbox.Event{Type: outbox.CounterUpdated, LocationID: current.LocationID, ServiceIDs: updated.ServiceIDs})
	})
	return updated, err
}

func sessionSnapshot(session counters.Session) map[string]any {
	output := map[string]any{"status": "OPEN", "counter_id": session.CounterID, "location_id": session.LocationID, "officer_id": session.OfficerID, "opened_at": session.OpenedAt.UTC()}
	if session.ServiceID != "" {
		output["service_id"] = session.ServiceID
	}
	return output
}

// Open starts a session. Overlap is prevented by partial unique indexes, so
// concurrent attempts cannot both succeed.
func (s *Service) Open(ctx context.Context, actor auth.Principal, counterID, serviceID string) (counters.Session, error) {
	var session counters.Session
	err := s.Tx.InTx(ctx, func(ctx context.Context) error {
		counter, err := s.Repo.Lock(ctx, counterID)
		if err != nil {
			return err
		}
		if err := actor.RequireResource(auth.CountersOperate, counter.LocationID); err != nil {
			return err
		}
		location, err := s.Locations.Get(ctx, counter.LocationID)
		if err != nil {
			return err
		}
		if counter.Status != counters.Active || location.Status != locations.Active {
			return counters.ErrCounterInactive
		}
		if counter.Session != nil {
			if counter.Session.OfficerID == actor.UserID {
				return counters.ErrOfficerBusy
			}
			return counters.ErrSessionActive
		}
		if serviceID != "" && !slices.Contains(counter.ServiceIDs, serviceID) {
			return counters.ErrServiceNotOffered
		}
		session = counters.Session{ID: ids.New(), CounterID: counter.ID, CounterNumber: counter.Number, CounterName: counter.Name, LocationID: counter.LocationID,
			OfficerID: actor.UserID, OfficerName: actor.Name, ServiceID: serviceID, ServiceIDs: counter.ServiceIDs, Status: counters.Active, OpenedAt: s.Now()}
		if err := s.Repo.InsertSession(ctx, session); err != nil {
			return err
		}
		if err := s.Audit.Record(ctx, auditapp.Entry{Action: audit.ActionCounterSessionOpened, Actor: auditapp.User(actor.UserID), EntityID: session.ID, LocationID: session.LocationID, After: sessionSnapshot(session)}); err != nil {
			return err
		}
		return s.Outbox.Append(ctx, outbox.Event{Type: outbox.CounterOpened, LocationID: session.LocationID, ServiceIDs: session.Eligible()})
	})
	return session, err
}

// Close ends a session that has no called or serving ticket. A Supervisor may
// close another officer's forgotten session.
func (s *Service) Close(ctx context.Context, actor auth.Principal, id string) error {
	return s.Tx.InTx(ctx, func(ctx context.Context) error {
		session, err := s.Repo.LockSession(ctx, id)
		if err != nil {
			return err
		}
		if err := actor.RequireResource(auth.CountersOperate, session.LocationID); err != nil {
			return err
		}
		if session.OfficerID != actor.UserID && !actor.Can(auth.QueuesIntervene) {
			return fault.ErrForbidden
		}
		if session.Status != counters.Active {
			return nil // closing twice is harmless
		}
		if session.Busy {
			return counters.ErrHasActiveTicket
		}
		now := s.Now()
		if err := s.Repo.CloseSession(ctx, id, now); err != nil {
			return err
		}
		after := sessionSnapshot(session)
		after["status"], after["closed_at"] = "CLOSED", now.UTC()
		if err := s.Audit.Record(ctx, auditapp.Entry{Action: audit.ActionCounterSessionClosed, Actor: auditapp.User(actor.UserID), EntityID: id, LocationID: session.LocationID, Before: sessionSnapshot(session), After: after}); err != nil {
			return err
		}
		return s.Outbox.Append(ctx, outbox.Event{Type: outbox.CounterClosed, LocationID: session.LocationID, ServiceIDs: session.Eligible()})
	})
}
