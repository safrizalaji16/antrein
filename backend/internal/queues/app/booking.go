package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	auditapp "github.com/safrizalaji16/antrein/backend/internal/audit/app"
	audit "github.com/safrizalaji16/antrein/backend/internal/audit/domain"
	auth "github.com/safrizalaji16/antrein/backend/internal/auth/domain"
	locations "github.com/safrizalaji16/antrein/backend/internal/locations/domain"
	"github.com/safrizalaji16/antrein/backend/internal/platform/fault"
	"github.com/safrizalaji16/antrein/backend/internal/platform/idempotency"
	"github.com/safrizalaji16/antrein/backend/internal/platform/ids"
	"github.com/safrizalaji16/antrein/backend/internal/platform/outbox"
	"github.com/safrizalaji16/antrein/backend/internal/platform/reqctx"
	queues "github.com/safrizalaji16/antrein/backend/internal/queues/domain"
	schedules "github.com/safrizalaji16/antrein/backend/internal/schedules/domain"
	services "github.com/safrizalaji16/antrein/backend/internal/services/domain"
)

// Registration is the normalized request for one ticket.
type Registration struct {
	ServiceID      string         `json:"serviceId"`
	VisitDate      string         `json:"visitDate"`
	FullName       string         `json:"fullName"`
	Phone          string         `json:"phone"`
	Fields         map[string]any `json:"fields"`
	Consent        bool           `json:"consent"`
	ConsentVersion string         `json:"consentVersion"`
	CheckIn        bool           `json:"checkIn"` // walk-in only
}

// issued is stored for idempotent replay. The raw token exists only inside the
// encrypted idempotency record and the first response.
type issued struct {
	TicketID string `json:"ticketId"`
	Token    string `json:"token,omitempty"`
}

// Issued is a new ticket with its one-time capability.
type Issued struct {
	PublicID string       `json:"publicId"`
	Ticket   PublicTicket `json:"ticket"`
}

// Book registers an online customer.
func (s *Service) Book(ctx context.Context, key string, input Registration) (Issued, error) {
	input.CheckIn = false
	if err := s.limit("book_ip:"+reqctx.From(ctx).IP, bookPerAddress); err != nil {
		return Issued{}, err
	}
	result, err := s.register(ctx, "queues.create:public", key, input, queues.Online, nil)
	s.countBooking(queues.Online, err)
	if err != nil {
		return Issued{}, err
	}
	view, err := s.publicByID(ctx, result.TicketID)
	return Issued{PublicID: result.Token, Ticket: view}, err
}

// WalkInTicket is returned to the officer who registered the customer.
type WalkInTicket struct {
	PublicID string      `json:"publicId"`
	Ticket   StaffTicket `json:"ticket"`
}

// RegisterWalkIn uses the same capacity, sequence, and rules as online booking.
func (s *Service) RegisterWalkIn(ctx context.Context, actor auth.Principal, key string, input Registration) (WalkInTicket, error) {
	if err := actor.Require(auth.QueuesWalkIn, ""); err != nil {
		return WalkInTicket{}, err
	}
	result, err := s.register(ctx, "queues.create:"+actor.UserID, key, input, queues.WalkIn, &actor)
	s.countBooking(queues.WalkIn, err)
	if err != nil {
		return WalkInTicket{}, err
	}
	view, err := s.staffByID(ctx, actor, result.TicketID)
	return WalkInTicket{PublicID: result.Token, Ticket: view}, err
}

func (s *Service) countBooking(source queues.Source, err error) {
	outcome := "created"
	if err != nil {
		outcome = "INTERNAL_ERROR"
		var known *fault.Error
		if errors.As(err, &known) {
			outcome = known.Code
		}
	}
	s.Metrics.Inc("antrein_bookings_total", "source", string(source), "outcome", outcome)
}

func (s *Service) register(ctx context.Context, scope, key string, input Registration, source queues.Source, actor *auth.Principal) (issued, error) {
	customer, err := queues.NewCustomer(input.FullName, input.Phone)
	if err != nil {
		return issued{}, err
	}
	if !input.Consent || input.ConsentVersion != queues.ConsentVersion {
		return issued{}, queues.ErrConsent
	}
	if !schedules.ValidDate(input.VisitDate) {
		return issued{}, fault.InvalidField("visitDate", "Pilih tanggal kunjungan.")
	}
	phone := s.phoneDigest(customer.Phone)
	if actor == nil {
		if err := s.limit("book_phone:"+fmt.Sprintf("%x", phone[:8]), bookPerPhone); err != nil {
			return issued{}, err
		}
	}
	input.FullName, input.Phone = customer.Name, customer.Phone
	return idempotency.Run(ctx, s.Idempotency, idempotency.Request{Scope: scope, Key: key, Fingerprint: input}, func(ctx context.Context) (issued, error) {
		return s.issue(ctx, input, customer, phone, source, actor)
	})
}

// issue performs every check and the insert under the same locks, so two
// requests can neither share a number nor both take the last slot.
func (s *Service) issue(ctx context.Context, input Registration, customer queues.Customer, phone []byte, source queues.Source, actor *auth.Principal) (issued, error) {
	service, location, day, err := s.open(ctx, input, source, actor)
	if err != nil {
		return issued{}, err
	}
	answers, err := service.Answers(input.Fields)
	if err != nil {
		return issued{}, err
	}
	if err := s.Repo.LockIdentity(ctx, location.ID, day.Date, phone); err != nil {
		return issued{}, err
	}
	active, err := s.Repo.ActiveServicesOf(ctx, location.ID, day.Date, phone)
	if err != nil {
		return issued{}, err
	}
	if slices.Contains(active, service.ID) {
		return issued{}, queues.ErrDuplicateTicket
	}
	if len(active) > 0 && !location.AllowMultiService {
		return issued{}, queues.ErrOtherService
	}
	if err := s.Repo.LockDay(ctx, location.ID, service.ID, day.Date, s.Now()); err != nil {
		return issued{}, err
	}
	// Waiting for the lock may have crossed the cutoff.
	now := s.Now()
	if !day.RegistrationOpen(now) {
		return issued{}, queues.ErrRegistrationClosed
	}
	consumed, err := s.Repo.Consumed(ctx, service.ID, day.Date)
	if err != nil {
		return issued{}, err
	}
	if consumed >= day.Capacity {
		return issued{}, queues.ErrCapacityFull
	}
	sequence, err := s.Repo.NextSequence(ctx, service.ID, day.Date, now)
	if err != nil {
		return issued{}, err
	}
	ticket, err := s.draft(ctx, service, location, day, source, sequence, now)
	if err != nil {
		return issued{}, err
	}
	token := ids.Token()
	draft := queues.Draft{Ticket: ticket, TokenDigest: s.tokenDigest(token), PhoneDigest: phone, ConsentVersion: queues.ConsentVersion,
		NameSealed: s.Cipher.Seal(customer.Name, nameContext(ticket.ID)), PhoneSealed: s.Cipher.Seal(customer.Phone, phoneContext(ticket.ID))}
	for _, term := range queues.SearchTerms(customer.Name) {
		draft.NameDigests = append(draft.NameDigests, s.nameDigest(term))
	}
	if len(answers) > 0 {
		encoded, err := json.Marshal(answers)
		if err != nil {
			return issued{}, fmt.Errorf("encode service answers: %w", err)
		}
		draft.FieldsSealed = s.Cipher.Seal(string(encoded), fieldsContext(ticket.ID))
	}
	if err := s.Repo.Insert(ctx, draft); err != nil {
		return issued{}, err
	}
	registrar := auditapp.Customer(ticket.ID)
	if actor != nil {
		registrar = auditapp.User(actor.UserID)
	}
	after := ticketSnapshot(ticket)
	after["source"], after["service_id"], after["location_id"] = string(source), service.ID, location.ID
	if err := s.record(ctx, ticket, change{event: queues.EventCreated, publish: outbox.QueueCreated, action: audit.ActionQueueRegistered, actor: registrar, after: after}); err != nil {
		return issued{}, err
	}
	if input.CheckIn && actor != nil && !now.Before(ticket.CheckInOpensAt) {
		if err := s.assistCheckIn(ctx, *actor, ticket, string(audit.ReasonStaffAssistance)); err != nil {
			return issued{}, err
		}
	}
	return issued{TicketID: ticket.ID, Token: token}, nil
}

// open loads configuration under a shared lock and checks that registration is
// possible for this source and date.
func (s *Service) open(ctx context.Context, input Registration, source queues.Source, actor *auth.Principal) (services.Service, locations.Location, schedules.Day, error) {
	fail := func(err error) (services.Service, locations.Location, schedules.Day, error) {
		return services.Service{}, locations.Location{}, schedules.Day{}, err
	}
	service, err := s.Services.Share(ctx, input.ServiceID)
	if errors.Is(err, fault.ErrNotFound) {
		return fail(services.ErrUnavailable)
	}
	if err != nil {
		return fail(err)
	}
	if actor != nil {
		if err := actor.Require(auth.QueuesWalkIn, service.LocationID); err != nil {
			return fail(err)
		}
	}
	location, err := s.Locations.Share(ctx, service.LocationID)
	if err != nil {
		return fail(err)
	}
	if service.Status != services.Active || location.Status != locations.Active {
		return fail(services.ErrUnavailable)
	}
	today, zone, err := s.today(location)
	if err != nil {
		return fail(err)
	}
	if source == queues.WalkIn && input.VisitDate != today {
		return fail(queues.ErrWalkInDate)
	}
	if source == queues.Online && !slices.Contains(schedules.Dates(s.Now(), zone, service.HorizonDays), input.VisitDate) {
		return fail(queues.ErrOutsideHorizon)
	}
	day, err := s.day(ctx, location, service, input.VisitDate)
	if err != nil {
		return fail(err)
	}
	if !day.Open {
		return fail(queues.ErrServiceClosed)
	}
	if !day.RegistrationOpen(s.Now()) {
		return fail(queues.ErrRegistrationClosed)
	}
	return service, location, day, nil
}

func (s *Service) draft(ctx context.Context, service services.Service, location locations.Location, day schedules.Day, source queues.Source, sequence int, now time.Time) (*queues.Ticket, error) {
	today, _, err := s.today(location)
	if err != nil {
		return nil, err
	}
	load, err := s.load(ctx, service.ID, day.Date, today)
	if err != nil {
		return nil, err
	}
	policy := queues.NewPolicy(service.HorizonDays, service.CutoffMinutes, day.Capacity, service.OpensBeforeMinutes, service.ToleranceMinutes)
	opens, deadline := policy.Window(day.StartAt, day.EndAt, load.Estimate(now, day.StartAt, load.Booked+load.CheckedIn))
	code := ids.BookingCode()
	for range 5 {
		taken, err := s.Repo.BookingCodeTaken(ctx, location.ID, day.Date, code)
		if err != nil {
			return nil, err
		}
		if !taken {
			break
		}
		code = ids.BookingCode()
	}
	return &queues.Ticket{
		ID: ids.New(), LocationID: location.ID, ServiceID: service.ID, ServiceDate: day.Date, Source: source, Sequence: sequence, Prefix: service.Prefix,
		Number: queues.FormatNumber(service.Prefix, sequence), BookingCode: code, Status: queues.Booked, Policy: policy,
		ServiceStartAt: day.StartAt, ServiceEndAt: day.EndAt, CheckInOpensAt: opens, CheckInDeadlineAt: deadline, BookedAt: now,
		PublicExpiresAt: queues.PublicExpiry(day.EndAt), Version: 1,
	}, nil
}
