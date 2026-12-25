package app

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
	"time"

	auditapp "github.com/safrizalaji16/antrein/backend/internal/audit/app"
	audit "github.com/safrizalaji16/antrein/backend/internal/audit/domain"
	auth "github.com/safrizalaji16/antrein/backend/internal/auth/domain"
	"github.com/safrizalaji16/antrein/backend/internal/platform/idempotency"
	"github.com/safrizalaji16/antrein/backend/internal/platform/outbox"
	queues "github.com/safrizalaji16/antrein/backend/internal/queues/domain"
	schedules "github.com/safrizalaji16/antrein/backend/internal/schedules/domain"
)

// Challenge is a short-lived on-site proof. It names a location and a moment,
// never a ticket or a customer.
type Challenge struct {
	Value     string    `json:"challenge"`
	ExpiresAt time.Time `json:"expiresAt"`
}

const challengeSkew = 5 * time.Second

// IssueChallenge signs a fresh on-site QR payload for authorized staff.
func (s *Service) IssueChallenge(ctx context.Context, actor auth.Principal, locationID string) (Challenge, error) {
	if err := actor.RequireResource(auth.QueuesCheckIn, locationID); err != nil {
		return Challenge{}, err
	}
	if _, err := s.Locations.Get(ctx, locationID); err != nil {
		return Challenge{}, err
	}
	nonce := make([]byte, 9)
	if _, err := rand.Read(nonce); err != nil {
		return Challenge{}, fmt.Errorf("read challenge nonce: %w", err)
	}
	now := s.Now().Truncate(time.Second)
	value := strings.Join([]string{"1", locationID, strconv.FormatInt(now.Unix(), 36), base64.RawURLEncoding.EncodeToString(nonce)}, ".")
	return Challenge{Value: s.QR.Sign(value), ExpiresAt: now.Add(queues.ChallengeTTL)}, nil
}

func (s *Service) verifyChallenge(signed, locationID string, now time.Time) error {
	if len(signed) > 256 {
		return queues.ErrProofInvalid
	}
	value, ok := s.QR.Verify(signed)
	if !ok {
		return queues.ErrProofInvalid
	}
	parts := strings.Split(value, ".")
	if len(parts) != 4 || parts[0] != "1" {
		return queues.ErrProofInvalid
	}
	seconds, err := strconv.ParseInt(parts[2], 36, 64)
	if err != nil {
		return queues.ErrProofInvalid
	}
	if issuedAt := time.Unix(seconds, 0); now.Before(issuedAt.Add(-challengeSkew)) || !now.Before(issuedAt.Add(queues.ChallengeTTL)) {
		return queues.ErrProofExpired
	}
	if parts[1] != locationID {
		return queues.ErrProofLocation
	}
	return nil
}

// CheckInByQR lets a customer prove presence with the on-site QR.
func (s *Service) CheckInByQR(ctx context.Context, token, key, challenge string) (PublicTicket, error) {
	id, err := s.resolve(ctx, token, mutatePerToken)
	if err != nil {
		return PublicTicket{}, err
	}
	result, err := idempotency.Run(ctx, s.Idempotency, idempotency.Request{Scope: "queues.check_in:" + id, Key: key, Fingerprint: challenge}, func(ctx context.Context) (issued, error) {
		ticket, err := s.Repo.Lock(ctx, id)
		if err != nil {
			return issued{}, err
		}
		if err := s.verifyChallenge(challenge, ticket.LocationID, s.Now()); err != nil {
			return issued{}, err
		}
		return issued{TicketID: id}, s.checkIn(ctx, ticket, queues.MethodQR, change{action: audit.ActionQueueCheckedIn, actor: auditapp.Customer(id)})
	})
	if err != nil {
		return PublicTicket{}, err
	}
	return s.publicByID(ctx, result.TicketID)
}

// checkIn makes a ticket eligible and keeps the estimate of that moment, so that
// reports can compare it with the actual call.
func (s *Service) checkIn(ctx context.Context, ticket *queues.Ticket, method queues.Method, c change) error {
	c.event, c.publish = queues.EventCheckedIn, outbox.QueueCheckedIn
	if err := s.transition(ctx, ticket, c, func(now time.Time) error { return ticket.CheckIn(now, method) }); err != nil {
		return err
	}
	estimate, _, err := s.estimate(ctx, ticket)
	if err != nil || estimate == nil {
		return err
	}
	return s.Repo.SetEstimate(ctx, ticket.ID, *estimate)
}

// registrationOpen decides capacity release under the service-day lock.
func (s *Service) registrationOpen(ctx context.Context, ticket *queues.Ticket) (bool, error) {
	service, err := s.Services.Share(ctx, ticket.ServiceID)
	if err != nil {
		return false, err
	}
	location, err := s.Locations.Get(ctx, ticket.LocationID)
	if err != nil {
		return false, err
	}
	if err := s.Repo.LockDay(ctx, ticket.LocationID, ticket.ServiceID, ticket.ServiceDate, s.Now()); err != nil {
		return false, err
	}
	if service.Status != "ACTIVE" || location.Status != "ACTIVE" {
		return false, nil
	}
	day, err := s.day(ctx, location, service, ticket.ServiceDate)
	return day.RegistrationOpen(s.Now()), err
}

func (s *Service) cancel(ctx context.Context, ticket *queues.Ticket, actor auditapp.Actor, reason string) error {
	open, err := s.registrationOpen(ctx, ticket)
	if err != nil {
		return err
	}
	after := map[string]any{}
	return s.transition(ctx, ticket, change{event: queues.EventCancelled, publish: outbox.QueueCancelled, action: audit.ActionQueueCancelled, actor: actor, reason: reason, after: after}, func(now time.Time) error {
		err := ticket.Cancel(now, reason, open)
		after["status"], after["capacity_released"] = string(ticket.Status), ticket.CapacityReleasedAt != nil
		return err
	})
}

// CancelOwn cancels the customer's own unclaimed ticket.
func (s *Service) CancelOwn(ctx context.Context, token, key string) (PublicTicket, error) {
	id, err := s.resolve(ctx, token, mutatePerToken)
	if err != nil {
		return PublicTicket{}, err
	}
	if _, err := idempotency.Run(ctx, s.Idempotency, idempotency.Request{Scope: "queues.cancel:" + id, Key: key}, func(ctx context.Context) (issued, error) {
		ticket, err := s.Repo.Lock(ctx, id)
		if err != nil {
			return issued{}, err
		}
		return issued{TicketID: id}, s.cancel(ctx, ticket, auditapp.Customer(id), queues.ReasonCustomerRequest)
	}); err != nil {
		return PublicTicket{}, err
	}
	return s.publicByID(ctx, id)
}

// Ticket returns the authoritative public read model.
func (s *Service) Ticket(ctx context.Context, token string) (PublicTicket, error) {
	id, err := s.resolve(ctx, token, readPerToken)
	if err != nil {
		return PublicTicket{}, err
	}
	return s.publicByID(ctx, id)
}

// ResolveTicket exchanges a public capability for the internal ticket ID.
func (s *Service) ResolveTicket(ctx context.Context, token string) (string, error) {
	return s.resolve(ctx, token, mutatePerToken)
}

// TicketScope resolves the realtime scope of a public capability.
func (s *Service) TicketScope(ctx context.Context, token string) (ticketID, serviceID, date string, err error) {
	id, err := s.resolve(ctx, token, mutatePerToken)
	if err != nil {
		return "", "", "", err
	}
	record, err := s.Repo.Record(ctx, id)
	return id, record.ServiceID, record.ServiceDate, err
}

// PublicTicket is the customer read model. It intentionally has no name, no
// phone, and no internal ticket identifier.
type PublicTicket struct {
	QueueNumber  string         `json:"queueNumber"`
	BookingCode  string         `json:"bookingCode"`
	Status       queues.Status  `json:"status"`
	StatusReason *string        `json:"statusReason"`
	Source       queues.Source  `json:"source"`
	VisitDate    string         `json:"visitDate"`
	Location     TicketLocation `json:"location"`
	Service      TicketService  `json:"service"`
	BookedAt     time.Time      `json:"bookedAt"`
	CheckedInAt  *time.Time     `json:"checkedInAt"`
	ServingAt    *time.Time     `json:"servingAt"`
	CompletedAt  *time.Time     `json:"completedAt"`
	EndedAt      *time.Time     `json:"endedAt"`
	CheckIn      TicketCheckIn  `json:"checkIn"`
	Queue        *TicketQueue   `json:"queue"`
	Call         *TicketCall    `json:"call"`
	RestoreUntil *time.Time     `json:"restoreUntil"`
	CanCancel    bool           `json:"canCancel"`
	Alerts       TicketAlerts   `json:"alerts"`
	Version      int            `json:"version"`
}

type TicketLocation struct {
	Code                string `json:"code"`
	Name                string `json:"name"`
	Address             string `json:"address"`
	Timezone            string `json:"timezone"`
	Contact             string `json:"contact"`
	ArrivalInstructions string `json:"arrivalInstructions"`
}

type TicketService struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Requirements string    `json:"requirements"`
	StartAt      time.Time `json:"startAt"`
	EndAt        time.Time `json:"endAt"`
}

type TicketCheckIn struct {
	OpensAt          time.Time `json:"opensAt"`
	DeadlineAt       time.Time `json:"deadlineAt"`
	DeadlineRevision int       `json:"deadlineRevision"`
	Mechanisms       []string  `json:"mechanisms"`
}

type TicketQueue struct {
	Ahead           int             `json:"ahead"`
	EstimatedCallAt *time.Time      `json:"estimatedCallAt"`
	ActiveCounters  int             `json:"activeCounters"`
	Flags           []string        `json:"flags"`
	Current         []CurrentNumber `json:"current"`
}

type CurrentNumber struct {
	Number        string        `json:"number"`
	CounterNumber int           `json:"counterNumber"`
	Status        queues.Status `json:"status"`
}

type TicketCall struct {
	CallID        string    `json:"callId"`
	CallNumber    int       `json:"callNumber"`
	CounterNumber int       `json:"counterNumber"`
	CounterName   string    `json:"counterName"`
	CalledAt      time.Time `json:"calledAt"`
}

type TicketAlerts struct {
	BrowserEnabled bool    `json:"browserEnabled"`
	Recent         []Alert `json:"recent"`
}

func optional(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func flags(load queues.ServiceLoad, estimate *time.Time, serviceEnd time.Time) []string {
	output := []string{}
	if load.ActiveCounters == 0 {
		output = append(output, queues.FlagNoActiveCounter)
	}
	if estimate != nil && estimate.After(serviceEnd) {
		output = append(output, queues.FlagMayExceedClosing)
	}
	return output
}

func (s *Service) publicByID(ctx context.Context, id string) (PublicTicket, error) {
	record, err := s.Repo.Record(ctx, id)
	if err != nil {
		return PublicTicket{}, err
	}
	output := PublicTicket{
		QueueNumber: record.Number, BookingCode: record.BookingCode, Status: record.Status, StatusReason: optional(record.StatusReason), Source: record.Source, VisitDate: record.ServiceDate,
		Location: TicketLocation{Code: record.LocationCode, Name: record.LocationName, Address: record.Address, Timezone: record.Timezone, Contact: record.Contact, ArrivalInstructions: record.Arrival},
		Service:  TicketService{ID: record.ServiceID, Name: record.ServiceName, Requirements: record.Requirements, StartAt: record.ServiceStartAt, EndAt: record.ServiceEndAt},
		BookedAt: record.BookedAt, CheckedInAt: record.CheckedInAt, ServingAt: record.ServingAt, CompletedAt: record.CompletedAt, EndedAt: record.TerminalAt,
		CheckIn:      TicketCheckIn{OpensAt: record.CheckInOpensAt, DeadlineAt: record.CheckInDeadlineAt, DeadlineRevision: record.DeadlineRevision, Mechanisms: record.Policy.Mechanisms},
		RestoreUntil: record.RestoreUntil(), CanCancel: record.Status.Allows(queues.Cancelled), Version: record.Version,
	}
	if record.Status == queues.Called || record.Status == queues.Serving {
		output.Call = &TicketCall{CallID: record.LastCallID, CallNumber: record.LastCallNumber, CounterNumber: record.CounterNumber, CounterName: record.CounterName, CalledAt: *record.LastCalledAt}
	}
	if !record.Status.Terminal() {
		if output.Queue, err = s.queueState(ctx, &record); err != nil {
			return PublicTicket{}, err
		}
	}
	recent, err := s.Alerts.Recent(ctx, id)
	output.Alerts = TicketAlerts{BrowserEnabled: record.BrowserAlerts, Recent: recent}
	return output, err
}

func (s *Service) queueState(ctx context.Context, record *queues.Record) (*TicketQueue, error) {
	zone, err := time.LoadLocation(record.Timezone)
	if err != nil {
		return nil, err
	}
	load, err := s.load(ctx, record.ServiceID, record.ServiceDate, schedules.Today(s.Now(), zone))
	if err != nil {
		return nil, err
	}
	ahead, err := s.Repo.Ahead(ctx, &record.Ticket)
	if err != nil {
		return nil, err
	}
	current, err := s.Repo.CurrentNumbers(ctx, record.ServiceID, record.ServiceDate, 3)
	if err != nil {
		return nil, err
	}
	output := &TicketQueue{Ahead: ahead, ActiveCounters: load.ActiveCounters, Flags: []string{}, Current: make([]CurrentNumber, len(current))}
	for index, item := range current {
		output.Current[index] = CurrentNumber{Number: item.Number, CounterNumber: item.CounterNumber, Status: item.Status}
	}
	if record.Status == queues.Booked || record.Status == queues.CheckedIn {
		output.EstimatedCallAt = load.Estimate(s.Now(), record.ServiceStartAt, ahead)
		output.Flags = flags(load, output.EstimatedCallAt, record.ServiceEndAt)
	}
	return output, nil
}
