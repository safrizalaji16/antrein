// Package app administers recurring hours and date exceptions.
package app

import (
	"context"
	"maps"
	"slices"
	"strings"

	auditapp "github.com/safrizalaji16/antrein/backend/internal/audit/app"
	audit "github.com/safrizalaji16/antrein/backend/internal/audit/domain"
	auth "github.com/safrizalaji16/antrein/backend/internal/auth/domain"
	locations "github.com/safrizalaji16/antrein/backend/internal/locations/domain"
	"github.com/safrizalaji16/antrein/backend/internal/platform/clock"
	"github.com/safrizalaji16/antrein/backend/internal/platform/db"
	"github.com/safrizalaji16/antrein/backend/internal/platform/fault"
	"github.com/safrizalaji16/antrein/backend/internal/platform/ids"
	"github.com/safrizalaji16/antrein/backend/internal/platform/outbox"
	schedules "github.com/safrizalaji16/antrein/backend/internal/schedules/domain"
	services "github.com/safrizalaji16/antrein/backend/internal/services/domain"
)

type Service struct {
	Repo      schedules.Repository
	Services  services.Repository
	Locations locations.Repository
	Tx        db.Transactor
	Audit     *auditapp.Service
	Outbox    *outbox.Writer
	Now       clock.Clock
}

type dayKey struct{ serviceID, date string }

func (s *Service) days(ctx context.Context, location locations.Location, rules []schedules.Rules, dates map[string][]string) (map[dayKey]schedules.Day, error) {
	zone, err := location.Zone()
	if err != nil {
		return nil, err
	}
	serviceIDs := make([]string, len(rules))
	for index, item := range rules {
		serviceIDs[index] = item.ServiceID
	}
	weekly, err := s.Repo.Weekly(ctx, serviceIDs)
	if err != nil {
		return nil, err
	}
	exceptions, err := s.Repo.Exceptions(ctx, location.ID, schedules.Today(s.Now(), zone), "")
	if err != nil {
		return nil, err
	}
	output := map[dayKey]schedules.Day{}
	for _, item := range rules {
		for _, date := range dates[item.ServiceID] {
			output[dayKey{item.ServiceID, date}] = schedules.Resolve(date, zone, item, weekly[item.ServiceID], exceptions)
		}
	}
	return output, nil
}

// Protect runs mutate and rejects it when it would shrink a day's capacity
// below what issued tickets already consumed. The affected service rows must
// be locked by the caller. An optional review sees each day before and after.
func (s *Service) Protect(ctx context.Context, location locations.Location, before, after []schedules.Rules, date string, mutate func(ctx context.Context) error, review func(before, after schedules.Day) error) error {
	zone, err := location.Zone()
	if err != nil {
		return err
	}
	serviceIDs := make([]string, len(before))
	for index, item := range before {
		serviceIDs[index] = item.ServiceID
	}
	consumed, err := s.Repo.Consumed(ctx, serviceIDs, schedules.Today(s.Now(), zone))
	if err != nil {
		return err
	}
	dates := map[string][]string{}
	for _, serviceID := range serviceIDs {
		dates[serviceID] = slices.Collect(maps.Keys(consumed[serviceID]))
		if date != "" && !slices.Contains(dates[serviceID], date) {
			dates[serviceID] = append(dates[serviceID], date)
		}
	}
	previous, err := s.days(ctx, location, before, dates)
	if err != nil {
		return err
	}
	if err := mutate(ctx); err != nil {
		return err
	}
	next, err := s.days(ctx, location, after, dates)
	if err != nil {
		return err
	}
	for key, day := range next {
		if day.Open && day.Capacity < previous[key].Capacity && day.Capacity < consumed[key.serviceID][key.date] {
			return schedules.ErrCapacityConsumed
		}
		if review != nil {
			if err := review(previous[key], day); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Service) Weekly(ctx context.Context, actor auth.Principal, serviceID string) ([]schedules.Weekly, error) {
	service, err := s.Services.Get(ctx, serviceID)
	if err != nil {
		return nil, err
	}
	if err := actor.RequireResource(auth.SchedulesOverride, service.LocationID); err != nil {
		return nil, err
	}
	weekly, err := s.Repo.Weekly(ctx, []string{serviceID})
	return weekly[serviceID], err
}

var weekdayNames = map[int]string{1: "MONDAY", 2: "TUESDAY", 3: "WEDNESDAY", 4: "THURSDAY", 5: "FRIDAY", 6: "SATURDAY", 7: "SUNDAY"}

func weeklySnapshot(serviceID string, weekday int, item *schedules.Weekly) map[string]any {
	output := map[string]any{"service_id": serviceID, "day_of_week": weekdayNames[weekday], "status": "CLOSED"}
	if item != nil {
		output["status"], output["start_time"], output["end_time"] = "ACTIVE", item.Start.String(), item.End.String()
		if item.Capacity != nil {
			output["capacity"] = *item.Capacity
		}
	}
	return output
}

// ReplaceWeekly swaps the recurring hours. Issued tickets keep their snapshot.
func (s *Service) ReplaceWeekly(ctx context.Context, actor auth.Principal, serviceID string, weekly []schedules.Weekly) error {
	if err := schedules.ValidateWeekly(weekly); err != nil {
		return err
	}
	return s.Tx.InTx(ctx, func(ctx context.Context) error {
		service, err := s.Services.Lock(ctx, serviceID)
		if err != nil {
			return err
		}
		if err := actor.RequireResource(auth.SchedulesManage, service.LocationID); err != nil {
			return err
		}
		location, err := s.Locations.Get(ctx, service.LocationID)
		if err != nil {
			return err
		}
		stored, err := s.Repo.Weekly(ctx, []string{serviceID})
		if err != nil {
			return err
		}
		rules := []schedules.Rules{service.Rules()}
		if err := s.Protect(ctx, location, rules, rules, "", func(ctx context.Context) error {
			return s.Repo.ReplaceWeekly(ctx, serviceID, weekly, s.Now())
		}, nil); err != nil {
			return err
		}
		find := func(items []schedules.Weekly, weekday int) *schedules.Weekly {
			index := slices.IndexFunc(items, func(item schedules.Weekly) bool { return item.Weekday == weekday })
			if index < 0 {
				return nil
			}
			return &items[index]
		}
		changed := false
		for weekday := 1; weekday <= 7; weekday++ {
			before, after := weeklySnapshot(serviceID, weekday, find(stored[serviceID], weekday)), weeklySnapshot(serviceID, weekday, find(weekly, weekday))
			if maps.Equal(before, after) {
				continue
			}
			changed = true
			if err := s.Audit.Record(ctx, auditapp.Entry{Action: audit.ActionScheduleUpdated, Actor: auditapp.User(actor.UserID), EntityID: serviceID, LocationID: location.ID,
				Reason: string(audit.ReasonApprovedConfigurationChange), Before: before, After: after}); err != nil {
				return err
			}
		}
		if !changed {
			return nil
		}
		return s.Outbox.Append(ctx, outbox.Event{Type: outbox.ServiceUpdated, LocationID: location.ID, ServiceIDs: []string{serviceID}})
	})
}

// Exceptions lists upcoming date exceptions of one location.
func (s *Service) Exceptions(ctx context.Context, actor auth.Principal, locationID string) ([]schedules.Exception, error) {
	if err := actor.Require(auth.SchedulesOverride, locationID); err != nil {
		return nil, err
	}
	location, err := s.Locations.Get(ctx, locationID)
	if err != nil {
		return nil, err
	}
	zone, err := location.Zone()
	if err != nil {
		return nil, err
	}
	return s.Repo.Exceptions(ctx, locationID, schedules.Today(s.Now(), zone), "")
}

func exceptionSnapshot(item schedules.Exception, status string) map[string]any {
	output := map[string]any{"location_id": item.LocationID, "date": item.Date, "status": status, "closure_type": "FULL_DAY"}
	switch item.Kind {
	case schedules.RegistrationClosed:
		output["closure_type"] = "REGISTRATION_ONLY"
	case schedules.Override:
		output["closure_type"] = "PARTIAL_DAY"
	}
	if item.ServiceID != "" {
		output["service_id"] = item.ServiceID
	}
	if item.Start != nil {
		output["start_time"], output["end_time"] = item.Start.String(), item.End.String()
	}
	if item.Capacity != nil {
		output["capacity"] = *item.Capacity
	}
	return output
}

// affected locks the services an exception applies to.
func (s *Service) affected(ctx context.Context, item schedules.Exception) ([]services.Service, error) {
	if item.ServiceID == "" {
		return s.Services.LockAll(ctx, item.LocationID)
	}
	service, err := s.Services.Lock(ctx, item.ServiceID)
	if err != nil {
		return nil, err
	}
	if service.LocationID != item.LocationID {
		return nil, fault.InvalidField("serviceId", "Layanan tidak ada di lokasi ini.")
	}
	return []services.Service{service}, nil
}

func (s *Service) apply(ctx context.Context, item schedules.Exception, mutate func(ctx context.Context) error, review func(before, after schedules.Day) error) (serviceIDs []string, err error) {
	location, err := s.Locations.Get(ctx, item.LocationID)
	if err != nil {
		return nil, err
	}
	zone, err := location.Zone()
	if err != nil {
		return nil, err
	}
	if item.Date < schedules.Today(s.Now(), zone) {
		return nil, schedules.ErrPastDate
	}
	list, err := s.affected(ctx, item)
	if err != nil {
		return nil, err
	}
	rules := make([]schedules.Rules, len(list))
	serviceIDs = make([]string, len(list))
	for index, service := range list {
		rules[index], serviceIDs[index] = service.Rules(), service.ID
	}
	if err := s.Protect(ctx, location, rules, rules, item.Date, mutate, review); err != nil {
		return nil, err
	}
	event := outbox.ServiceUpdated
	if item.Kind == schedules.Closed {
		event = outbox.ServiceClosed
	}
	return serviceIDs, s.Outbox.Append(ctx, outbox.Event{Type: event, LocationID: item.LocationID, ServiceIDs: serviceIDs, ServiceDate: item.Date})
}

// CreateException adds one date exception and reports how many active tickets
// it affects. Those tickets are never cancelled silently.
func (s *Service) CreateException(ctx context.Context, actor auth.Principal, item schedules.Exception, reason string) (schedules.Exception, int, error) {
	if err := actor.Require(auth.SchedulesOverride, item.LocationID); err != nil {
		return item, 0, err
	}
	item.Note = strings.TrimSpace(item.Note)
	if err := item.Validate(); err != nil {
		return item, 0, err
	}
	item.ID, item.CreatedBy, item.CreatedAt = ids.New(), actor.UserID, s.Now()
	item.CreatedByAdmin = actor.Can(auth.SchedulesManage)
	var review func(before, after schedules.Day) error
	if !item.CreatedByAdmin {
		review = func(before, after schedules.Day) error {
			if after.Date == item.Date && !after.Within(before) {
				return schedules.ErrOnlyTighten
			}
			return nil
		}
	}
	active := 0
	err := s.Tx.InTx(ctx, func(ctx context.Context) error {
		serviceIDs, err := s.apply(ctx, item, func(ctx context.Context) error { return s.Repo.InsertException(ctx, item) }, review)
		if err != nil {
			return err
		}
		if active, err = s.Repo.ActiveTickets(ctx, serviceIDs, item.Date); err != nil {
			return err
		}
		return s.Audit.Record(ctx, auditapp.Entry{Action: audit.ActionHolidayUpdated, Actor: auditapp.User(actor.UserID), EntityID: item.ID, LocationID: item.LocationID, Reason: reason,
			After: exceptionSnapshot(item, "ACTIVE")})
	})
	return item, active, err
}

// DeleteException deactivates an exception. A Supervisor may undo only what a
// Supervisor tightened, never an Administrator's decision.
func (s *Service) DeleteException(ctx context.Context, actor auth.Principal, id string) error {
	return s.Tx.InTx(ctx, func(ctx context.Context) error {
		item, err := s.Repo.ExceptionByID(ctx, id)
		if err != nil {
			return err
		}
		if err := actor.RequireResource(auth.SchedulesOverride, item.LocationID); err != nil {
			return err
		}
		if item.CreatedByAdmin && !actor.Can(auth.SchedulesManage) {
			return fault.ErrForbidden
		}
		if _, err := s.apply(ctx, item, func(ctx context.Context) error { return s.Repo.DeactivateException(ctx, id, s.Now()) }, nil); err != nil {
			return err
		}
		return s.Audit.Record(ctx, auditapp.Entry{Action: audit.ActionHolidayUpdated, Actor: auditapp.User(actor.UserID), EntityID: id, LocationID: item.LocationID,
			Reason: string(audit.ReasonApprovedConfigurationChange), Before: exceptionSnapshot(item, "ACTIVE"), After: exceptionSnapshot(item, "INACTIVE")})
	})
}
