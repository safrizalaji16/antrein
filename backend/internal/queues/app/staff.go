package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	auditapp "github.com/safrizalaji16/antrein/backend/internal/audit/app"
	audit "github.com/safrizalaji16/antrein/backend/internal/audit/domain"
	auth "github.com/safrizalaji16/antrein/backend/internal/auth/domain"
	counters "github.com/safrizalaji16/antrein/backend/internal/counters/domain"
	"github.com/safrizalaji16/antrein/backend/internal/platform/fault"
	"github.com/safrizalaji16/antrein/backend/internal/platform/idempotency"
	"github.com/safrizalaji16/antrein/backend/internal/platform/ids"
	"github.com/safrizalaji16/antrein/backend/internal/platform/outbox"
	queues "github.com/safrizalaji16/antrein/backend/internal/queues/domain"
)

// ErrQueueEmpty means no eligible ticket exists. Nothing is stored for the
// idempotency key, so a later retry can still claim a ticket.
var ErrQueueEmpty = errors.New("no eligible ticket")

func sessionOf(session counters.Session) queues.Session {
	return queues.Session{ID: session.ID, CounterID: session.CounterID, CounterNumber: session.CounterNumber, ServiceIDs: session.Eligible()}
}

// freeSession locks the officer's active session and requires an idle counter.
func (s *Service) freeSession(ctx context.Context, actor auth.Principal) (counters.Session, error) {
	session, err := s.Counters.LockActiveSessionOf(ctx, actor.UserID)
	if errors.Is(err, fault.ErrNotFound) {
		return session, counters.ErrNoSession
	}
	if err != nil {
		return session, err
	}
	if session.Busy {
		return session, queues.ErrCounterBusy
	}
	return session, nil
}

// CallNext atomically claims the FIFO winner for the officer's counter.
func (s *Service) CallNext(ctx context.Context, actor auth.Principal, key string) (StaffTicket, error) {
	if err := actor.Require(auth.QueuesCall, ""); err != nil {
		return StaffTicket{}, err
	}
	result, err := idempotency.Run(ctx, s.Idempotency, idempotency.Request{Scope: "queues.next:" + actor.UserID, Key: key}, func(ctx context.Context) (issued, error) {
		session, err := s.freeSession(ctx, actor)
		if err != nil {
			return issued{}, err
		}
		if err := actor.Require(auth.QueuesCall, session.LocationID); err != nil {
			return issued{}, err
		}
		location, err := s.Locations.Get(ctx, session.LocationID)
		if err != nil {
			return issued{}, err
		}
		today, _, err := s.today(location)
		if err != nil {
			return issued{}, err
		}
		ticket, err := s.Repo.ClaimNext(ctx, session.LocationID, today, session.Eligible())
		if err != nil {
			return issued{}, err
		}
		if ticket == nil {
			return issued{}, ErrQueueEmpty
		}
		return issued{TicketID: ticket.ID}, s.call(ctx, actor, ticket, sessionOf(session), change{event: queues.EventCalled, publish: outbox.QueueCalled, action: audit.ActionQueueCalled}, func(now time.Time) error {
			return ticket.Call(now, sessionOf(session))
		})
	})
	if err != nil {
		return StaffTicket{}, err
	}
	return s.staffByID(ctx, actor, result.TicketID)
}

// call persists a transition that also creates an immutable call record.
func (s *Service) call(ctx context.Context, actor auth.Principal, ticket *queues.Ticket, session queues.Session, c change, apply func(now time.Time) error) error {
	c.actor = auditapp.User(actor.UserID)
	if err := s.transition(ctx, ticket, c, apply); err != nil {
		return err
	}
	return s.Repo.AppendCall(ctx, ticket, session, actor.UserID)
}

// operation is the shared shape of every ticket action by internal users.
type operation struct {
	name       string
	permission auth.Permission
	content    any
	run        func(ctx context.Context, ticket *queues.Ticket) error
	prepare    func(ctx context.Context) error // locks a counter before the ticket
}

func (s *Service) operate(ctx context.Context, actor auth.Principal, id, key string, op operation) (StaffTicket, error) {
	if err := actor.Require(op.permission, ""); err != nil {
		return StaffTicket{}, err
	}
	scope := fmt.Sprintf("queues.%s:%s:%s", op.name, id, actor.UserID)
	_, err := idempotency.Run(ctx, s.Idempotency, idempotency.Request{Scope: scope, Key: key, Fingerprint: op.content}, func(ctx context.Context) (issued, error) {
		if op.prepare != nil {
			if err := op.prepare(ctx); err != nil {
				return issued{}, err
			}
		}
		ticket, err := s.Repo.Lock(ctx, id)
		if err != nil {
			return issued{}, err
		}
		if err := actor.RequireResource(op.permission, ticket.LocationID); err != nil {
			return issued{}, err
		}
		return issued{TicketID: id}, op.run(ctx, ticket)
	})
	if err != nil {
		return StaffTicket{}, err
	}
	return s.staffByID(ctx, actor, id)
}

// ownSession returns the actor's session ID, or the ticket's own session when
// a Supervisor intervenes for an absent officer.
func (s *Service) ownSession(ctx context.Context, actor auth.Principal, ticket *queues.Ticket, intervention bool) (string, error) {
	if intervention && actor.Can(auth.QueuesIntervene) {
		return ticket.SessionID, nil
	}
	session, err := s.Counters.ActiveSessionOf(ctx, actor.UserID)
	if errors.Is(err, fault.ErrNotFound) {
		return "", counters.ErrNoSession
	}
	return session.ID, err
}

func (s *Service) Recall(ctx context.Context, actor auth.Principal, id, key string) (StaffTicket, error) {
	return s.operate(ctx, actor, id, key, operation{name: "recall", permission: auth.QueuesCall, run: func(ctx context.Context, ticket *queues.Ticket) error {
		sessionID, err := s.ownSession(ctx, actor, ticket, false)
		if err != nil {
			return err
		}
		session := queues.Session{ID: sessionID, CounterID: ticket.CounterID}
		return s.call(ctx, actor, ticket, session, change{event: queues.EventRecalled, publish: outbox.QueueRecalled, action: audit.ActionQueueRecalled}, func(now time.Time) error {
			return ticket.Recall(now, sessionID)
		})
	}})
}

func (s *Service) Start(ctx context.Context, actor auth.Principal, id, key string) (StaffTicket, error) {
	return s.operate(ctx, actor, id, key, operation{name: "serve", permission: auth.QueuesServe, run: func(ctx context.Context, ticket *queues.Ticket) error {
		sessionID, err := s.ownSession(ctx, actor, ticket, false)
		if err != nil {
			return err
		}
		return s.transition(ctx, ticket, change{event: queues.EventServing, publish: outbox.QueueServing, action: audit.ActionQueueServingStarted, actor: auditapp.User(actor.UserID)}, func(now time.Time) error {
			return ticket.Start(now, sessionID)
		})
	}})
}

const maxNote = 500

// Complete finishes service with an optional encrypted internal note.
func (s *Service) Complete(ctx context.Context, actor auth.Principal, id, key, note string) (StaffTicket, error) {
	note = strings.TrimSpace(note)
	if utf8.RuneCountInString(note) > maxNote {
		return StaffTicket{}, fault.InvalidField("internalNote", fmt.Sprintf("Catatan maksimal %d karakter.", maxNote))
	}
	return s.operate(ctx, actor, id, key, operation{name: "complete", permission: auth.QueuesServe, content: note, run: func(ctx context.Context, ticket *queues.Ticket) error {
		sessionID, err := s.ownSession(ctx, actor, ticket, true)
		if err != nil {
			return err
		}
		if err := s.transition(ctx, ticket, change{event: queues.EventCompleted, publish: outbox.QueueCompleted, action: audit.ActionQueueCompleted, actor: auditapp.User(actor.UserID)}, func(now time.Time) error {
			return ticket.Complete(now, sessionID)
		}); err != nil {
			return err
		}
		if note == "" {
			return nil
		}
		return s.Repo.SetNote(ctx, id, s.Cipher.Seal(note, noteContext(id)))
	}})
}

// owned rejects officers acting on another counter's ticket. Supervisors may.
func (s *Service) owned(ctx context.Context, actor auth.Principal, ticket *queues.Ticket) error {
	sessionID, err := s.ownSession(ctx, actor, ticket, true)
	if err == nil && sessionID != ticket.SessionID {
		return queues.ErrNotOwned
	}
	return err
}

func (s *Service) Skip(ctx context.Context, actor auth.Principal, id, key, reason string) (StaffTicket, error) {
	return s.operate(ctx, actor, id, key, operation{name: "skip", permission: auth.QueuesSkip, content: reason, run: func(ctx context.Context, ticket *queues.Ticket) error {
		if ticket.Status == queues.Called {
			if err := s.owned(ctx, actor, ticket); err != nil {
				return err
			}
		}
		return s.transition(ctx, ticket, change{event: queues.EventSkipped, publish: outbox.QueueSkipped, action: audit.ActionQueueSkipped, actor: auditapp.User(actor.UserID), reason: reason}, func(now time.Time) error {
			return ticket.Skip(now, reason, actor.Can(auth.QueuesIntervene))
		})
	}})
}

func (s *Service) NoShow(ctx context.Context, actor auth.Principal, id, key, reason string) (StaffTicket, error) {
	return s.operate(ctx, actor, id, key, operation{name: "no_show", permission: auth.QueuesNoShow, content: reason, run: func(ctx context.Context, ticket *queues.Ticket) error {
		if ticket.Status == queues.Called {
			if err := s.owned(ctx, actor, ticket); err != nil {
				return err
			}
		}
		return s.transition(ctx, ticket, change{event: queues.EventNoShow, publish: outbox.QueueNoShow, action: audit.ActionQueueNoShow, actor: auditapp.User(actor.UserID), reason: reason}, func(now time.Time) error {
			return ticket.MarkUnanswered(now, reason, actor.Can(auth.QueuesIntervene))
		})
	}})
}

// Restore calls a skipped ticket again at the actor's own free counter.
func (s *Service) Restore(ctx context.Context, actor auth.Principal, id, key, reason string) (StaffTicket, error) {
	var session queues.Session
	return s.operate(ctx, actor, id, key, operation{name: "restore", permission: auth.QueuesRestore, content: reason,
		prepare: func(ctx context.Context) error {
			own, err := s.freeSession(ctx, actor)
			session = sessionOf(own)
			return err
		},
		run: func(ctx context.Context, ticket *queues.Ticket) error {
			return s.call(ctx, actor, ticket, session, change{event: queues.EventRestored, publish: outbox.QueueCalled, action: audit.ActionQueueRestored, reason: reason}, func(now time.Time) error {
				return ticket.Restore(now, session)
			})
		}})
}

func (s *Service) Cancel(ctx context.Context, actor auth.Principal, id, key, reason string) (StaffTicket, error) {
	return s.operate(ctx, actor, id, key, operation{name: "cancel", permission: auth.QueuesCancel, content: reason, run: func(ctx context.Context, ticket *queues.Ticket) error {
		return s.cancel(ctx, ticket, auditapp.User(actor.UserID), reason)
	}})
}

func (s *Service) assistCheckIn(ctx context.Context, actor auth.Principal, ticket *queues.Ticket, reason string) error {
	return s.checkIn(ctx, ticket, queues.MethodStaff, change{action: audit.ActionQueueCheckInAssisted, actor: auditapp.User(actor.UserID), reason: reason})
}

// AssistCheckIn is the audited fallback for customers without a usable device.
// It follows exactly the same window as the QR.
func (s *Service) AssistCheckIn(ctx context.Context, actor auth.Principal, id, key, reason string) (StaffTicket, error) {
	return s.operate(ctx, actor, id, key, operation{name: "check_in", permission: auth.QueuesCheckIn, content: reason, run: func(ctx context.Context, ticket *queues.Ticket) error {
		return s.assistCheckIn(ctx, actor, ticket, reason)
	}})
}

func (s *Service) ExtendDeadline(ctx context.Context, actor auth.Principal, id, key, reason string, minutes int) (StaffTicket, error) {
	return s.operate(ctx, actor, id, key, operation{name: "extend", permission: auth.QueuesIntervene, content: []any{reason, minutes}, run: func(ctx context.Context, ticket *queues.Ticket) error {
		return s.transition(ctx, ticket, change{event: queues.EventDeadlineExtended, publish: outbox.QueueDeadlineExtended, action: audit.ActionQueueDeadlineExtended, actor: auditapp.User(actor.UserID), reason: reason}, func(now time.Time) error {
			return ticket.ExtendDeadline(now, minutes)
		})
	}})
}

// Reassign moves a called ticket to another officer's free, compatible counter.
func (s *Service) Reassign(ctx context.Context, actor auth.Principal, id, key, reason, targetSessionID string) (StaffTicket, error) {
	var target counters.Session
	return s.operate(ctx, actor, id, key, operation{name: "reassign", permission: auth.QueuesReassign, content: []any{reason, targetSessionID},
		prepare: func(ctx context.Context) (err error) {
			target, err = s.Counters.LockSession(ctx, targetSessionID)
			if errors.Is(err, fault.ErrNotFound) {
				return queues.ErrTargetUnavailable
			}
			return err
		},
		run: func(ctx context.Context, ticket *queues.Ticket) error {
			if ticket.SessionID == target.ID {
				return queues.ErrSameCounter
			}
			if target.LocationID != ticket.LocationID || target.Status != counters.Active || target.Busy {
				return queues.ErrTargetUnavailable
			}
			return s.transition(ctx, ticket, change{event: queues.EventReassigned, publish: outbox.QueueReassigned, action: audit.ActionQueueReassigned, actor: auditapp.User(actor.UserID), reason: reason}, func(now time.Time) error {
				return ticket.Reassign(now, sessionOf(target))
			})
		}})
}

// RotateToken replaces a lost or leaked public link after identity was
// verified in person or by callback. The old link stops working immediately.
func (s *Service) RotateToken(ctx context.Context, actor auth.Principal, id, key, reason string) (WalkInTicket, error) {
	if err := actor.Require(auth.QueuesRecover, ""); err != nil {
		return WalkInTicket{}, err
	}
	scope := fmt.Sprintf("queues.rotate:%s:%s", id, actor.UserID)
	result, err := idempotency.Run(ctx, s.Idempotency, idempotency.Request{Scope: scope, Key: key, Fingerprint: reason}, func(ctx context.Context) (issued, error) {
		ticket, err := s.Repo.Lock(ctx, id)
		if err != nil {
			return issued{}, err
		}
		if err := actor.RequireResource(auth.QueuesRecover, ticket.LocationID); err != nil {
			return issued{}, err
		}
		if !s.Now().Before(ticket.PublicExpiresAt) {
			return issued{}, queues.ErrTicketFinished
		}
		token := ids.Token()
		if err := s.Repo.SetToken(ctx, id, s.tokenDigest(token), s.Now()); err != nil {
			return issued{}, err
		}
		return issued{TicketID: id, Token: token}, s.Audit.Record(ctx, auditapp.Entry{Action: audit.ActionQueueCapabilityRotated, Actor: auditapp.User(actor.UserID), EntityID: id, LocationID: ticket.LocationID, Reason: reason})
	})
	if err != nil {
		return WalkInTicket{}, err
	}
	view, err := s.staffByID(ctx, actor, id)
	return WalkInTicket{PublicID: result.Token, Ticket: view}, err
}

// StaffTicket is the internal read model with masked identity.
type StaffTicket struct {
	ID                string         `json:"id"`
	QueueNumber       string         `json:"queueNumber"`
	BookingCode       string         `json:"bookingCode"`
	CustomerAlias     string         `json:"customerAlias"`
	MaskedPhone       string         `json:"maskedPhone"`
	Status            queues.Status  `json:"status"`
	StatusReason      *string        `json:"statusReason"`
	Source            queues.Source  `json:"source"`
	LocationID        string         `json:"locationId"`
	ServiceID         string         `json:"serviceId"`
	ServiceName       string         `json:"serviceName"`
	VisitDate         string         `json:"visitDate"`
	Counter           *StaffCounter  `json:"counter"`
	BookedAt          time.Time      `json:"bookedAt"`
	CheckInOpensAt    time.Time      `json:"checkInOpensAt"`
	CheckInDeadlineAt time.Time      `json:"checkInDeadlineAt"`
	CheckedInAt       *time.Time     `json:"checkedInAt"`
	LastCalledAt      *time.Time     `json:"lastCalledAt"`
	ServingAt         *time.Time     `json:"servingAt"`
	EndedAt           *time.Time     `json:"endedAt"`
	DurationSeconds   *int           `json:"durationSeconds"`
	Calls             StaffCalls     `json:"calls"`
	RestoreUntil      *time.Time     `json:"restoreUntil"`
	Fields            map[string]any `json:"fields"`
	InternalNote      *string        `json:"internalNote"`
	Actions           []string       `json:"actions"`
	Version           int            `json:"version"`
}

type StaffCounter struct {
	SessionID string `json:"sessionId"`
	Number    int    `json:"number"`
	Name      string `json:"name"`
}

type StaffCalls struct {
	Total        int        `json:"total"`
	InCycle      int        `json:"inCycle"`
	Limit        int        `json:"limit"`
	Restored     bool       `json:"restored"`
	NextRecallAt *time.Time `json:"nextRecallAt"`
}

// actions lists what this user may do now, so the UI never offers a dead end.
// The server still validates every request again.
func (s *Service) actions(actor auth.Principal, r *queues.Record) []string {
	output := []string{}
	add := func(permitted bool, name string) {
		if permitted {
			output = append(output, name)
		}
	}
	now := s.Now()
	own, supervisor := r.OfficerID == actor.UserID, actor.Can(auth.QueuesIntervene)
	switch r.Status {
	case queues.Booked:
		inWindow := !now.Before(r.CheckInOpensAt) && now.Before(r.CheckInDeadlineAt)
		add(actor.Can(auth.QueuesCheckIn) && inWindow, "check-in")
		add(actor.Can(auth.QueuesCancel), "cancel")
		add(supervisor && r.DeadlineExtendedAt == nil && now.Before(r.CheckInDeadlineAt) && r.CheckInDeadlineAt.Before(r.ServiceEndAt), "extend-deadline")
	case queues.CheckedIn:
		add(actor.Can(auth.QueuesCancel), "cancel")
	case queues.Called:
		_, recallable := r.RecallAt(now)
		add(own && actor.Can(auth.QueuesServe), "serve")
		add(own && actor.Can(auth.QueuesCall) && recallable, "recall")
		add(actor.Can(auth.QueuesSkip) && r.Cycle == 0 && (supervisor || own && r.CallsInCycle >= r.Policy.InitialCalls), "skip")
		add(actor.Can(auth.QueuesNoShow) && r.Cycle > 0 && (supervisor || own && r.CallsInCycle >= r.Policy.RestoreCalls), "no-show")
		add(actor.Can(auth.QueuesReassign), "reassign")
	case queues.Serving:
		add(actor.Can(auth.QueuesServe) && (own || supervisor), "complete")
	case queues.Skipped:
		until := r.RestoreUntil()
		add(actor.Can(auth.QueuesRestore) && until != nil && now.Before(*until), "restore")
	}
	add(actor.Can(auth.QueuesRecover) && now.Before(r.PublicExpiresAt), "rotate-token")
	return output
}

func (s *Service) staffView(actor auth.Principal, r *queues.Record) (StaffTicket, error) {
	name, err := s.Cipher.Open(r.NameSealed, nameContext(r.ID))
	if err != nil {
		return StaffTicket{}, fmt.Errorf("open customer name: %w", err)
	}
	phone, err := s.Cipher.Open(r.PhoneSealed, phoneContext(r.ID))
	if err != nil {
		return StaffTicket{}, fmt.Errorf("open customer phone: %w", err)
	}
	output := StaffTicket{
		ID: r.ID, QueueNumber: r.Number, BookingCode: r.BookingCode, CustomerAlias: queues.Alias(name), MaskedPhone: queues.MaskPhone(phone), Status: r.Status, StatusReason: optional(r.StatusReason),
		Source: r.Source, LocationID: r.LocationID, ServiceID: r.ServiceID, ServiceName: r.ServiceName, VisitDate: r.ServiceDate, BookedAt: r.BookedAt,
		CheckInOpensAt: r.CheckInOpensAt, CheckInDeadlineAt: r.CheckInDeadlineAt, CheckedInAt: r.CheckedInAt, LastCalledAt: r.LastCalledAt, ServingAt: r.ServingAt, EndedAt: r.TerminalAt,
		Calls: StaffCalls{Total: r.TotalCalls, InCycle: r.CallsInCycle, Limit: r.Policy.InitialCalls, Restored: r.Cycle > 0}, RestoreUntil: r.RestoreUntil(),
		Fields: map[string]any{}, Actions: s.actions(actor, r), Version: r.Version,
	}
	if r.Cycle > 0 {
		output.Calls.Limit = r.Policy.RestoreCalls
	}
	if next, ok := r.RecallAt(s.Now()); ok {
		output.Calls.NextRecallAt = &next
	}
	if r.CounterID != "" {
		output.Counter = &StaffCounter{SessionID: r.SessionID, Number: r.CounterNumber, Name: r.CounterName}
	}
	if r.ServingAt != nil && r.CompletedAt != nil {
		seconds := int(r.CompletedAt.Sub(*r.ServingAt).Seconds())
		output.DurationSeconds = &seconds
	}
	if len(r.FieldsSealed) > 0 {
		plain, err := s.Cipher.Open(r.FieldsSealed, fieldsContext(r.ID))
		if err != nil {
			return StaffTicket{}, fmt.Errorf("open service answers: %w", err)
		}
		if err := json.Unmarshal([]byte(plain), &output.Fields); err != nil {
			return StaffTicket{}, fmt.Errorf("decode service answers: %w", err)
		}
	}
	if len(r.NoteSealed) > 0 {
		note, err := s.Cipher.Open(r.NoteSealed, noteContext(r.ID))
		if err != nil {
			return StaffTicket{}, fmt.Errorf("open internal note: %w", err)
		}
		output.InternalNote = &note
	}
	return output, nil
}

func (s *Service) staffByID(ctx context.Context, actor auth.Principal, id string) (StaffTicket, error) {
	record, err := s.Repo.Record(ctx, id)
	if err != nil {
		return StaffTicket{}, err
	}
	return s.staffView(actor, &record)
}

// HistoryEntry is one immutable event shown to authorized staff.
type HistoryEntry struct {
	Type           queues.EventType `json:"type"`
	PreviousStatus *string          `json:"previousStatus"`
	NewStatus      queues.Status    `json:"newStatus"`
	ActorType      string           `json:"actorType"`
	ActorName      *string          `json:"actorName"`
	Reason         *string          `json:"reason"`
	CounterNumber  *int             `json:"counterNumber"`
	OccurredAt     time.Time        `json:"occurredAt"`
}

// Detail is one ticket with its history.
type Detail struct {
	StaffTicket
	History []HistoryEntry `json:"history"`
}

func (s *Service) Detail(ctx context.Context, actor auth.Principal, id string) (Detail, error) {
	record, err := s.Repo.Record(ctx, id)
	if err != nil {
		return Detail{}, err
	}
	if err := actor.RequireResource(auth.QueuesRead, record.LocationID); err != nil {
		return Detail{}, err
	}
	view, err := s.staffView(actor, &record)
	if err != nil {
		return Detail{}, err
	}
	events, err := s.Repo.History(ctx, id)
	if err != nil {
		return Detail{}, err
	}
	output := Detail{StaffTicket: view, History: make([]HistoryEntry, len(events))}
	for index, event := range events {
		output.History[index] = HistoryEntry{Type: event.Type, PreviousStatus: optional(string(event.Previous)), NewStatus: event.Next, ActorType: event.ActorType, ActorName: optional(event.ActorName), Reason: optional(event.Reason), OccurredAt: event.At}
		if event.Counter > 0 {
			output.History[index].CounterNumber = &events[index].Counter
		}
	}
	return output, nil
}

// Search narrows the staff list.
type Search struct {
	LocationID string
	Date       string // empty means today at the location
	ServiceID  string
	Statuses   []queues.Status
	Query      string
	AfterTime  time.Time
	AfterID    string
	Limit      int
}

var (
	numberQuery = regexp.MustCompile(`^([A-Z][A-Z0-9]{0,3}?)[- ]?([0-9]{1,6})$`)
	codeQuery   = regexp.MustCompile(`^[2-9A-HJKMNP-Z]{6}$`)
)

// List returns tickets in queue order. Searches match whole values only: PII
// is indexed by keyed digests, so partial phone or name guesses find nothing.
func (s *Service) List(ctx context.Context, actor auth.Principal, search Search) ([]StaffTicket, bool, error) {
	if err := actor.Require(auth.QueuesRead, search.LocationID); err != nil {
		return nil, false, err
	}
	location, err := s.Locations.Get(ctx, search.LocationID)
	if err != nil {
		return nil, false, err
	}
	if search.Date == "" {
		if search.Date, _, err = s.today(location); err != nil {
			return nil, false, err
		}
	}
	filter := queues.Filter{LocationID: search.LocationID, Date: search.Date, ServiceID: search.ServiceID, Statuses: search.Statuses, AfterTime: search.AfterTime, AfterID: search.AfterID, Limit: search.Limit + 1}
	if query := strings.Join(strings.Fields(search.Query), " "); query != "" {
		if err := s.limit("search:"+actor.UserID, searchPerUser); err != nil {
			return nil, false, err
		}
		filter.Searching = true
		upper := strings.ToUpper(query)
		if match := numberQuery.FindStringSubmatch(upper); match != nil {
			sequence := 0
			_, _ = fmt.Sscanf(match[2], "%d", &sequence)
			filter.Number = queues.FormatNumber(match[1], sequence)
		}
		if codeQuery.MatchString(upper) {
			filter.BookingCode = upper
		}
		if phone, ok := queues.NormalizePhone(query); ok {
			filter.PhoneDigest = s.phoneDigest(phone)
		}
		filter.NameDigest = s.nameDigest(strings.ToLower(query))
	}
	records, err := s.Repo.List(ctx, filter)
	if err != nil {
		return nil, false, err
	}
	more := len(records) > search.Limit
	if more {
		records = records[:search.Limit]
	}
	views, err := s.staffViews(actor, records)
	return views, more, err
}

func (s *Service) staffViews(actor auth.Principal, records []queues.Record) ([]StaffTicket, error) {
	output := make([]StaffTicket, len(records))
	for index := range records {
		view, err := s.staffView(actor, &records[index])
		if err != nil {
			return nil, err
		}
		output[index] = view
	}
	return output, nil
}

// Workspace is everything an officer needs at the counter in one response.
type Workspace struct {
	Session  *WorkspaceSession `json:"session"`
	Current  *StaffTicket      `json:"current"`
	Ready    []StaffTicket     `json:"ready"`
	Skipped  []StaffTicket     `json:"skipped"`
	Counts   WorkspaceCounts   `json:"counts"`
	Progress WorkspaceProgress `json:"progress"`
}

type WorkspaceSession struct {
	ID            string    `json:"id"`
	CounterID     string    `json:"counterId"`
	CounterNumber int       `json:"counterNumber"`
	CounterName   string    `json:"counterName"`
	LocationID    string    `json:"locationId"`
	LocationName  string    `json:"locationName"`
	LocationCode  string    `json:"locationCode"`
	Timezone      string    `json:"timezone"`
	ServiceID     *string   `json:"serviceId"`
	Services      []Named   `json:"services"`
	OpenedAt      time.Time `json:"openedAt"`
}

// Named is a reference with a display label.
type Named struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type WorkspaceCounts struct {
	Ready  int `json:"ready"`
	Booked int `json:"booked"`
}

type WorkspaceProgress struct {
	Completed      int `json:"completed"`
	AverageSeconds int `json:"averageSeconds"`
}

const readyPreview = 8

// Workspace loads the actor's counter state, or an empty one without a session.
func (s *Service) Workspace(ctx context.Context, actor auth.Principal) (Workspace, error) {
	output := Workspace{Ready: []StaffTicket{}, Skipped: []StaffTicket{}}
	if err := actor.Require(auth.CountersOperate, ""); err != nil {
		return output, err
	}
	session, err := s.Counters.ActiveSessionOf(ctx, actor.UserID)
	if errors.Is(err, fault.ErrNotFound) {
		return output, nil
	}
	if err != nil {
		return output, err
	}
	location, err := s.Locations.Get(ctx, session.LocationID)
	if err != nil {
		return output, err
	}
	today, _, err := s.today(location)
	if err != nil {
		return output, err
	}
	output.Session = &WorkspaceSession{ID: session.ID, CounterID: session.CounterID, CounterNumber: session.CounterNumber, CounterName: session.CounterName, LocationID: location.ID,
		LocationName: location.Name, LocationCode: location.Code, Timezone: location.Timezone, ServiceID: optional(session.ServiceID), Services: []Named{}, OpenedAt: session.OpenedAt}
	eligible := session.Eligible()
	all, err := s.Services.List(ctx, nil, location.ID)
	if err != nil {
		return output, err
	}
	for _, service := range all {
		if slices.Contains(eligible, service.ID) {
			output.Session.Services = append(output.Session.Services, Named{ID: service.ID, Name: service.Name})
		}
	}
	current, err := s.Repo.AtSession(ctx, session.ID)
	if err != nil {
		return output, err
	}
	if len(current) > 0 {
		view, err := s.staffView(actor, &current[0])
		if err != nil {
			return output, err
		}
		output.Current = &view
	}
	loads, err := s.Repo.Loads(ctx, eligible, today, s.Now())
	if err != nil {
		return output, err
	}
	for _, load := range loads {
		output.Counts.Ready += load.CheckedIn
		output.Counts.Booked += load.Booked
	}
	if output.Ready, err = s.preview(ctx, actor, location.ID, today, eligible, queues.CheckedIn); err != nil {
		return output, err
	}
	if output.Skipped, err = s.preview(ctx, actor, location.ID, today, eligible, queues.Skipped); err != nil {
		return output, err
	}
	summary, err := s.Repo.SessionSummary(ctx, session.ID)
	output.Progress = WorkspaceProgress{Completed: summary.Completed, AverageSeconds: int(summary.AverageDuration.Seconds())}
	return output, err
}

// preview merges the first tickets of several services in FIFO order.
func (s *Service) preview(ctx context.Context, actor auth.Principal, locationID, date string, serviceIDs []string, status queues.Status) ([]StaffTicket, error) {
	var records []queues.Record
	for _, serviceID := range serviceIDs {
		items, err := s.Repo.List(ctx, queues.Filter{LocationID: locationID, Date: date, ServiceID: serviceID, Statuses: []queues.Status{status}, Limit: readyPreview})
		if err != nil {
			return nil, err
		}
		records = append(records, items...)
	}
	slices.SortFunc(records, func(a, b queues.Record) int {
		if order := a.BookedAt.Compare(b.BookedAt); order != 0 {
			return order
		}
		return strings.Compare(a.ID, b.ID)
	})
	return s.staffViews(actor, records[:min(len(records), readyPreview)])
}
