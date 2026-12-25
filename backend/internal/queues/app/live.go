package app

import (
	"context"
	"errors"
	"slices"
	"time"

	auth "github.com/safrizalaji16/antrein/backend/internal/auth/domain"
	locations "github.com/safrizalaji16/antrein/backend/internal/locations/domain"
	"github.com/safrizalaji16/antrein/backend/internal/platform/fault"
	queues "github.com/safrizalaji16/antrein/backend/internal/queues/domain"
	schedules "github.com/safrizalaji16/antrein/backend/internal/schedules/domain"
	services "github.com/safrizalaji16/antrein/backend/internal/services/domain"
)

// DateState explains why a date can or cannot be selected.
type DateState string

const (
	DateOpen               DateState = "OPEN"
	DateFull               DateState = "FULL"
	DateRegistrationClosed DateState = "REGISTRATION_CLOSED"
	DateClosed             DateState = "CLOSED"
)

// DateAvailability is one selectable local date.
type DateAvailability struct {
	Date                 string     `json:"date"`
	State                DateState  `json:"state"`
	Capacity             int        `json:"capacity"`
	Remaining            int        `json:"remaining"`
	StartAt              *time.Time `json:"startAt"`
	EndAt                *time.Time `json:"endAt"`
	RegistrationClosesAt *time.Time `json:"registrationClosesAt"`
	Note                 *string    `json:"note"`
}

// Wait is the current demand estimate for a customer who would join now.
type Wait struct {
	Ahead          int      `json:"ahead"`
	Minutes        *int     `json:"minutes"`
	ActiveCounters int      `json:"activeCounters"`
	Flags          []string `json:"flags"`
}

// CatalogService is a bookable service with its upcoming dates.
type CatalogService struct {
	ID                      string             `json:"id"`
	Code                    string             `json:"code"`
	Name                    string             `json:"name"`
	Description             string             `json:"description"`
	Requirements            string             `json:"requirements"`
	ExpectedDurationMinutes int                `json:"expectedDurationMinutes"`
	Fields                  []services.Field   `json:"fields"`
	Hours                   []OpeningHours     `json:"hours"`
	Dates                   []DateAvailability `json:"dates"`
	Today                   DateAvailability   `json:"today"`
	Wait                    Wait               `json:"wait"`
}

// OpeningHours is one recurring window; weekday follows ISO 8601.
type OpeningHours struct {
	Weekday   int    `json:"weekday"`
	StartTime string `json:"startTime"`
	EndTime   string `json:"endTime"`
}

// Catalog is the public service list of one location.
type Catalog struct {
	Location       TicketLocation   `json:"location"`
	ConsentVersion string           `json:"consentVersion"`
	Services       []CatalogService `json:"services"`
}

func publicLocation(l locations.Location) TicketLocation {
	return TicketLocation{Code: l.Code, Name: l.Name, Address: l.Address, Timezone: l.Timezone, Contact: l.Contact, ArrivalInstructions: l.ArrivalInstructions}
}

func (s *Service) activeLocation(ctx context.Context, code string) (locations.Location, error) {
	location, err := s.Locations.ByCode(ctx, code)
	if errors.Is(err, fault.ErrNotFound) || (err == nil && location.Status != locations.Active) {
		return location, locations.ErrUnavailable
	}
	return location, err
}

// Catalog lists active services with availability for the booking window.
func (s *Service) Catalog(ctx context.Context, code string) (Catalog, error) {
	location, err := s.activeLocation(ctx, code)
	if err != nil {
		return Catalog{}, err
	}
	list, err := s.Services.ActiveAt(ctx, location.ID)
	if err != nil {
		return Catalog{}, err
	}
	views, err := s.catalogServices(ctx, location, list)
	return Catalog{Location: publicLocation(location), ConsentVersion: queues.ConsentVersion, Services: views}, err
}

// Availability is the same read model for one service.
func (s *Service) Availability(ctx context.Context, serviceID string) (Catalog, error) {
	service, err := s.Services.Get(ctx, serviceID)
	if errors.Is(err, fault.ErrNotFound) {
		return Catalog{}, services.ErrUnavailable
	}
	if err != nil {
		return Catalog{}, err
	}
	location, err := s.Locations.Get(ctx, service.LocationID)
	if err != nil {
		return Catalog{}, err
	}
	if service.Status != services.Active || location.Status != locations.Active {
		return Catalog{}, services.ErrUnavailable
	}
	views, err := s.catalogServices(ctx, location, []services.Service{service})
	return Catalog{Location: publicLocation(location), ConsentVersion: queues.ConsentVersion, Services: views}, err
}

func (s *Service) catalogServices(ctx context.Context, location locations.Location, list []services.Service) ([]CatalogService, error) {
	today, zone, err := s.today(location)
	if err != nil {
		return nil, err
	}
	serviceIDs := make([]string, len(list))
	for index, service := range list {
		serviceIDs[index] = service.ID
	}
	weekly, err := s.Schedules.Weekly(ctx, serviceIDs)
	if err != nil {
		return nil, err
	}
	exceptions, err := s.Schedules.Exceptions(ctx, location.ID, today, "")
	if err != nil {
		return nil, err
	}
	consumed, err := s.Schedules.Consumed(ctx, serviceIDs, today)
	if err != nil {
		return nil, err
	}
	loads, err := s.Repo.Loads(ctx, serviceIDs, today, s.Now())
	if err != nil {
		return nil, err
	}
	now := s.Now()
	output := make([]CatalogService, len(list))
	for index, service := range list {
		view := CatalogService{ID: service.ID, Code: service.Code, Name: service.Name, Description: service.Description, Requirements: service.Requirements,
			ExpectedDurationMinutes: service.DurationMinutes, Fields: service.Fields, Hours: []OpeningHours{}, Dates: []DateAvailability{}}
		if view.Fields == nil {
			view.Fields = []services.Field{}
		}
		for _, item := range weekly[service.ID] {
			view.Hours = append(view.Hours, OpeningHours{Weekday: item.Weekday, StartTime: item.Start.String(), EndTime: item.End.String()})
		}
		resolve := func(date string) (schedules.Day, DateAvailability) {
			day := schedules.Resolve(date, zone, service.Rules(), weekly[service.ID], exceptions)
			return day, availability(day, consumed[service.ID][date], now)
		}
		for _, date := range schedules.Dates(now, zone, service.HorizonDays) {
			_, item := resolve(date)
			view.Dates = append(view.Dates, item)
		}
		day, item := resolve(today)
		view.Today = item
		view.Wait = wait(loads[service.ID], day, now)
		output[index] = view
	}
	return output, nil
}

func availability(day schedules.Day, consumed int, now time.Time) DateAvailability {
	output := DateAvailability{Date: day.Date, State: DateOpen, Note: optional(day.Note)}
	if !day.Open {
		output.State = DateClosed
		return output
	}
	output.Capacity, output.Remaining = day.Capacity, max(day.Capacity-consumed, 0)
	output.StartAt, output.EndAt, output.RegistrationClosesAt = &day.StartAt, &day.EndAt, &day.RegistrationClosesAt
	switch {
	case !day.RegistrationOpen(now):
		output.State = DateRegistrationClosed
	case output.Remaining == 0:
		output.State = DateFull
	}
	return output
}

func wait(load queues.ServiceLoad, day schedules.Day, now time.Time) Wait {
	output := Wait{Ahead: load.Booked + load.CheckedIn, ActiveCounters: load.ActiveCounters, Flags: []string{}}
	if !day.Open {
		return output
	}
	estimate := load.Estimate(now, day.StartAt, output.Ahead)
	output.Flags = flags(load, estimate, day.EndAt)
	if estimate != nil {
		minutes := int(estimate.Sub(now).Round(time.Minute).Minutes())
		output.Minutes = &minutes
	}
	return output
}

// Display is the public board: numbers and counters only.
type Display struct {
	Location DisplayLocation `json:"location"`
	Current  []DisplayCall   `json:"current"`
	Recent   []DisplayCall   `json:"recent"`
}

type DisplayLocation struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	Timezone string `json:"timezone"`
}

type DisplayCall struct {
	CallID        string        `json:"callId"`
	Number        string        `json:"number"`
	CounterNumber int           `json:"counterNumber"`
	CounterName   string        `json:"counterName"`
	Status        queues.Status `json:"status"`
	CallNumber    int           `json:"callNumber"`
	CalledAt      time.Time     `json:"calledAt"`
}

func displayCalls(items []queues.CalledNumber) []DisplayCall {
	output := make([]DisplayCall, len(items))
	for index, item := range items {
		output[index] = DisplayCall{CallID: item.CallID, Number: item.Number, CounterNumber: item.CounterNumber, CounterName: item.CounterName, Status: item.Status, CallNumber: item.CallNumber, CalledAt: item.At}
	}
	return output
}

func (s *Service) Display(ctx context.Context, code string) (Display, error) {
	location, err := s.activeLocation(ctx, code)
	if err != nil {
		return Display{}, err
	}
	today, _, err := s.today(location)
	if err != nil {
		return Display{}, err
	}
	current, recent, err := s.Repo.DisplayCalls(ctx, location.ID, today, location.DisplayRecentLimit)
	return Display{Location: DisplayLocation{Code: location.Code, Name: location.Name, Timezone: location.Timezone}, Current: displayCalls(current), Recent: displayCalls(recent)}, err
}

// DisplayScope resolves the realtime scope of a public display.
func (s *Service) DisplayScope(ctx context.Context, code string) (string, error) {
	location, err := s.activeLocation(ctx, code)
	return location.ID, err
}

// Operations is the live supervisor view of one location.
type Operations struct {
	Date     string              `json:"date"`
	Timezone string              `json:"timezone"`
	Totals   map[string]int      `json:"totals"`
	Services []OperationsService `json:"services"`
	Counters []OperationsCounter `json:"counters"`
	Skipped  []StaffTicket       `json:"skipped"`
}

type OperationsService struct {
	ID                 string         `json:"id"`
	Name               string         `json:"name"`
	State              DateState      `json:"state"`
	Capacity           int            `json:"capacity"`
	Consumed           int            `json:"consumed"`
	Counts             map[string]int `json:"counts"`
	ActiveCounters     int            `json:"activeCounters"`
	EstimatedMinutes   *int           `json:"estimatedMinutes"`
	MedianMinutes      *float64       `json:"medianServiceMinutes"`
	OldestWaitingSince *time.Time     `json:"oldestWaitingSince"`
	EndAt              *time.Time     `json:"endAt"`
	Flags              []string       `json:"flags"`
}

type OperationsCounter struct {
	ID          string       `json:"id"`
	Number      int          `json:"number"`
	Name        string       `json:"name"`
	SessionID   *string      `json:"sessionId"`
	OfficerName *string      `json:"officerName"`
	OpenedAt    *time.Time   `json:"openedAt"`
	ServiceIDs  []string     `json:"serviceIds"`
	Ticket      *StaffTicket `json:"ticket"`
}

func (s *Service) Operations(ctx context.Context, actor auth.Principal, locationID string) (Operations, error) {
	if err := actor.Require(auth.OperationsRead, locationID); err != nil {
		return Operations{}, err
	}
	location, err := s.Locations.Get(ctx, locationID)
	if err != nil {
		return Operations{}, err
	}
	today, _, err := s.today(location)
	if err != nil {
		return Operations{}, err
	}
	output := Operations{Date: today, Timezone: location.Timezone, Totals: map[string]int{}, Services: []OperationsService{}, Counters: []OperationsCounter{}}
	counts, err := s.Repo.Counts(ctx, locationID, today)
	if err != nil {
		return output, err
	}
	list, err := s.Services.ActiveAt(ctx, locationID)
	if err != nil {
		return output, err
	}
	catalog, err := s.catalogServices(ctx, location, list)
	if err != nil {
		return output, err
	}
	serviceIDs := make([]string, len(list))
	for index, service := range list {
		serviceIDs[index] = service.ID
	}
	loads, err := s.Repo.Loads(ctx, serviceIDs, today, s.Now())
	if err != nil {
		return output, err
	}
	for _, service := range catalog {
		load := loads[service.ID]
		view := OperationsService{ID: service.ID, Name: service.Name, State: service.Today.State, Capacity: service.Today.Capacity, Consumed: load.Consumed, Counts: map[string]int{},
			ActiveCounters: load.ActiveCounters, EstimatedMinutes: service.Wait.Minutes, OldestWaitingSince: load.OldestWaitAt, EndAt: service.Today.EndAt, Flags: service.Wait.Flags}
		if load.Sample >= queues.MinimumSample {
			minutes := float64(int(load.Median.Minutes()*10)) / 10
			view.MedianMinutes = &minutes
		}
		output.Services = append(output.Services, view)
	}
	for _, item := range counts {
		output.Totals[string(item.Status)] += item.Count
		if index := slices.IndexFunc(output.Services, func(service OperationsService) bool { return service.ID == item.ServiceID }); index >= 0 {
			output.Services[index].Counts[string(item.Status)] = item.Count
		}
	}
	if output.Counters, err = s.operationsCounters(ctx, actor, locationID); err != nil {
		return output, err
	}
	skipped, err := s.Repo.List(ctx, queues.Filter{LocationID: locationID, Date: today, Statuses: []queues.Status{queues.Skipped}, Limit: 50})
	if err != nil {
		return output, err
	}
	output.Skipped, err = s.staffViews(actor, skipped)
	return output, err
}

func (s *Service) operationsCounters(ctx context.Context, actor auth.Principal, locationID string) ([]OperationsCounter, error) {
	list, err := s.Counters.List(ctx, nil, locationID)
	if err != nil {
		return nil, err
	}
	output := []OperationsCounter{}
	for _, counter := range list {
		if counter.Status != "ACTIVE" {
			continue
		}
		view := OperationsCounter{ID: counter.ID, Number: counter.Number, Name: counter.Name, ServiceIDs: counter.ServiceIDs}
		if session := counter.Session; session != nil {
			view.SessionID, view.OfficerName, view.OpenedAt, view.ServiceIDs = &session.ID, &session.OfficerName, &session.OpenedAt, session.Eligible()
			if session.Busy {
				records, err := s.Repo.AtSession(ctx, session.ID)
				if err != nil {
					return nil, err
				}
				if len(records) > 0 {
					ticket, err := s.staffView(actor, &records[0])
					if err != nil {
						return nil, err
					}
					view.Ticket = &ticket
				}
			}
		}
		output = append(output, view)
	}
	return output, nil
}
