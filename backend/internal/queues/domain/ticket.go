package queues

import (
	"slices"
	"time"
)

// Status is a PRD queue status.
type Status string

const (
	Booked    Status = "BOOKED"
	CheckedIn Status = "CHECKED_IN"
	Called    Status = "CALLED"
	Serving   Status = "SERVING"
	Completed Status = "COMPLETED"
	Skipped   Status = "SKIPPED"
	Cancelled Status = "CANCELLED"
	NoShow    Status = "NO_SHOW"
	Expired   Status = "EXPIRED"
)

// transitions is the only definition of allowed status changes. CALLED to
// CALLED is a recall or reassignment and never changes the queue order.
var transitions = map[Status][]Status{
	Booked:    {CheckedIn, Cancelled, NoShow, Expired},
	CheckedIn: {Called, Cancelled},
	Called:    {Called, Serving, Skipped, NoShow},
	Skipped:   {Called, NoShow},
	Serving:   {Completed},
}

// Terminal reports whether a status can never change again.
func (s Status) Terminal() bool { return len(transitions[s]) == 0 }

// Valid reports whether s is a known status.
func (s Status) Valid() bool {
	_, active := transitions[s]
	return active || slices.Contains([]Status{Completed, Cancelled, NoShow, Expired}, s)
}

// Allows reports whether the state machine permits moving to next.
func (s Status) Allows(next Status) bool { return slices.Contains(transitions[s], next) }

// Source identifies the registration channel. It never affects ordering.
type Source string

const (
	Online Source = "ONLINE"
	WalkIn Source = "WALK_IN"
)

// Method is an approved on-site check-in proof.
type Method string

const (
	MethodQR    Method = "LOCATION_QR"
	MethodStaff Method = "STAFF_ASSISTED"
)

// EventType names one immutable history entry.
type EventType string

const (
	EventCreated          EventType = "queue.created"
	EventCheckedIn        EventType = "queue.checked_in"
	EventCalled           EventType = "queue.called"
	EventRecalled         EventType = "queue.recalled"
	EventServing          EventType = "queue.serving"
	EventCompleted        EventType = "queue.completed"
	EventCancelled        EventType = "queue.cancelled"
	EventSkipped          EventType = "queue.skipped"
	EventRestored         EventType = "queue.restored"
	EventNoShow           EventType = "queue.no_show"
	EventExpired          EventType = "queue.expired"
	EventReassigned       EventType = "queue.reassigned"
	EventDeadlineExtended EventType = "queue.deadline_extended"
)

// Reason codes used directly by domain transitions.
const (
	ReasonThreeCalls      = "UNANSWERED_AFTER_THREE_CALLS"
	ReasonAfterRestore    = "UNANSWERED_AFTER_RESTORE"
	ReasonRestoreExpired  = "RESTORE_WINDOW_EXPIRED"
	ReasonDeadlinePassed  = "CHECK_IN_DEADLINE_PASSED"
	ReasonNoOpportunity   = "NO_CHECK_IN_OPPORTUNITY"
	ReasonCustomerRequest = "CUSTOMER_REQUESTED"
)

// Session is the counter context a call-side transition runs in.
type Session struct {
	ID            string
	CounterID     string
	CounterNumber int
	ServiceIDs    []string
}

// Ticket is one queue ticket with its policy snapshot.
type Ticket struct {
	ID          string
	LocationID  string
	ServiceID   string
	ServiceDate string
	Source      Source
	Sequence    int
	Prefix      string
	Number      string
	BookingCode string

	Status       Status
	StatusReason string
	Policy       Policy

	ServiceStartAt     time.Time
	ServiceEndAt       time.Time
	CheckInOpensAt     time.Time
	CheckInDeadlineAt  time.Time
	DeadlineRevision   int
	DeadlineExtendedAt *time.Time

	BookedAt      time.Time
	CheckedInAt   *time.Time
	CheckInMethod Method
	CalledAt      *time.Time
	LastCalledAt  *time.Time
	ServingAt     *time.Time
	CompletedAt   *time.Time
	SkippedAt     *time.Time
	CancelledAt   *time.Time
	NoShowAt      *time.Time
	ExpiredAt     *time.Time
	TerminalAt    *time.Time

	Cycle          int
	CallsInCycle   int
	CycleStartedAt *time.Time
	TotalCalls     int

	CapacityReleasedAt *time.Time
	CounterID          string
	SessionID          string
	NearTurn           int
	BrowserAlerts      bool

	PublicExpiresAt time.Time
	RetentionDueAt  *time.Time
	Version         int
}

// FormatNumber renders the approved default display format, such as CS-023.
func FormatNumber(prefix string, sequence int) string {
	digits := []byte{}
	for value := sequence; value > 0; value /= 10 {
		digits = append(digits, byte('0'+value%10))
	}
	for len(digits) < 3 {
		digits = append(digits, '0')
	}
	slices.Reverse(digits)
	return prefix + "-" + string(digits)
}

const (
	publicAfterService  = 8 * 24 * time.Hour
	publicAfterTerminal = 7 * 24 * time.Hour
	retention           = 90 * 24 * time.Hour
)

// PublicExpiry is the failsafe capability expiry for a service date.
func PublicExpiry(serviceEnd time.Time) time.Time { return serviceEnd.Add(publicAfterService) }

// move is the single place a status is assigned.
func (t *Ticket) move(next Status, reason string, now time.Time) error {
	if !t.Status.Allows(next) {
		return ErrInvalidTransition
	}
	t.Status, t.StatusReason = next, reason
	if next.Terminal() {
		at := now
		t.TerminalAt = &at
		due := now.Add(retention)
		t.RetentionDueAt = &due
		if expiry := now.Add(publicAfterTerminal); expiry.Before(t.PublicExpiresAt) {
			t.PublicExpiresAt = expiry
		}
	}
	return nil
}

func pointer(at time.Time) *time.Time { return &at }

// CheckIn accepts arrival inside the half-open window [opensAt, deadlineAt).
func (t *Ticket) CheckIn(now time.Time, method Method) error {
	switch {
	case t.Status == CheckedIn || t.Status == Called || t.Status == Serving || t.Status == Skipped:
		return ErrAlreadyCheckedIn
	case t.Status != Booked:
		return ErrTicketFinished
	case now.Before(t.CheckInOpensAt):
		return ErrCheckInNotOpen
	case !now.Before(t.CheckInDeadlineAt):
		return ErrCheckInExpired
	}
	if err := t.move(CheckedIn, "", now); err != nil {
		return err
	}
	t.CheckedInAt, t.CheckInMethod = pointer(now), method
	return nil
}

// Cancel ends an unclaimed ticket. Capacity returns only while registration is
// still open; the caller evaluates that under the service-day lock.
func (t *Ticket) Cancel(now time.Time, reason string, registrationOpen bool) error {
	if t.Status.Terminal() {
		return ErrTicketFinished
	}
	if err := t.move(Cancelled, reason, now); err != nil {
		return ErrCannotCancel
	}
	t.CancelledAt = pointer(now)
	if registrationOpen && t.CapacityReleasedAt == nil {
		t.CapacityReleasedAt = pointer(now)
	}
	return nil
}

func (t *Ticket) assign(session Session) {
	t.SessionID, t.CounterID = session.ID, session.CounterID
}

func (t *Ticket) recordCall(now time.Time) {
	if t.CalledAt == nil {
		t.CalledAt = pointer(now)
	}
	t.LastCalledAt = pointer(now)
	t.CallsInCycle++
	t.TotalCalls++
}

// Call claims an eligible ticket for a counter and creates call number one.
func (t *Ticket) Call(now time.Time, session Session) error {
	if t.Status != CheckedIn {
		return ErrInvalidTransition
	}
	if !slices.Contains(session.ServiceIDs, t.ServiceID) {
		return ErrCounterIncompatible
	}
	if err := t.move(Called, "", now); err != nil {
		return err
	}
	t.assign(session)
	t.Cycle, t.CallsInCycle, t.CycleStartedAt = 0, 0, pointer(now)
	t.recordCall(now)
	return nil
}

func (t *Ticket) owned(sessionID string) error {
	if t.SessionID != sessionID {
		return ErrNotOwned
	}
	return nil
}

// RecallAt returns when the next call is allowed, or false when this cycle
// permits no further call.
func (t *Ticket) RecallAt(now time.Time) (time.Time, bool) {
	if t.Status != Called || t.LastCalledAt == nil || t.CycleStartedAt == nil || t.CallsInCycle >= t.Policy.callLimit(t.Cycle) {
		return time.Time{}, false
	}
	next, closes := t.LastCalledAt.Add(t.Policy.callInterval()), t.CycleStartedAt.Add(t.Policy.callWindow())
	return next, !next.After(closes) && !now.After(closes)
}

// Recall repeats the call without changing ownership or order.
func (t *Ticket) Recall(now time.Time, sessionID string) error {
	if t.Status != Called {
		return ErrInvalidTransition
	}
	if err := t.owned(sessionID); err != nil {
		return err
	}
	if t.CallsInCycle >= t.Policy.callLimit(t.Cycle) {
		return ErrRecallLimit
	}
	next, ok := t.RecallAt(now)
	if !ok {
		return ErrRecallWindowClosed
	}
	if now.Before(next) {
		return ErrRecallTooSoon
	}
	if err := t.move(Called, "", now); err != nil {
		return err
	}
	t.recordCall(now)
	return nil
}

// Skip sets an unanswered ticket aside. exceptional marks a Supervisor
// intervention, which may happen before the third call. A restored ticket can
// never be skipped again.
func (t *Ticket) Skip(now time.Time, reason string, exceptional bool) error {
	if t.Status != Called {
		return ErrInvalidTransition
	}
	if t.Cycle > 0 {
		return ErrSkipAfterRestore
	}
	if t.CallsInCycle < t.Policy.InitialCalls && !exceptional {
		return ErrSkipTooEarly
	}
	if reason == ReasonThreeCalls && t.CallsInCycle < t.Policy.InitialCalls {
		return ErrSkipTooEarly
	}
	if err := t.move(Skipped, reason, now); err != nil {
		return err
	}
	t.SkippedAt = pointer(now)
	t.SessionID, t.CounterID = "", ""
	return nil
}

// RestoreUntil is the exclusive end of the single restore window.
func (t *Ticket) RestoreUntil() *time.Time {
	if t.Status != Skipped || t.SkippedAt == nil {
		return nil
	}
	return pointer(t.SkippedAt.Add(t.Policy.restoreWindow()))
}

// Restore calls a skipped ticket again, once, within the restore window.
func (t *Ticket) Restore(now time.Time, session Session) error {
	if t.Status != Skipped {
		return ErrInvalidTransition
	}
	if until := t.RestoreUntil(); until == nil || !now.Before(*until) {
		return ErrRestoreExpired
	}
	if !slices.Contains(session.ServiceIDs, t.ServiceID) {
		return ErrCounterIncompatible
	}
	if err := t.move(Called, "", now); err != nil {
		return err
	}
	t.assign(session)
	t.Cycle, t.CallsInCycle, t.CycleStartedAt = 1, 0, pointer(now)
	t.recordCall(now)
	return nil
}

// Start begins service at the counter that called the ticket.
func (t *Ticket) Start(now time.Time, sessionID string) error {
	if t.Status != Called {
		return ErrInvalidTransition
	}
	if err := t.owned(sessionID); err != nil {
		return err
	}
	if err := t.move(Serving, "", now); err != nil {
		return err
	}
	t.ServingAt = pointer(now)
	return nil
}

// Complete finishes service. A Supervisor passes the ticket's own session to
// close out work left behind by an absent officer.
func (t *Ticket) Complete(now time.Time, sessionID string) error {
	if t.Status != Serving {
		return ErrInvalidTransition
	}
	if err := t.owned(sessionID); err != nil {
		return err
	}
	if err := t.move(Completed, "", now); err != nil {
		return err
	}
	t.CompletedAt = pointer(now)
	return nil
}

// MarkUnanswered ends a restored ticket whose final calls were not answered.
// exceptional lets a Supervisor act before the second call.
func (t *Ticket) MarkUnanswered(now time.Time, reason string, exceptional bool) error {
	if t.Status != Called {
		return ErrInvalidTransition
	}
	if t.Cycle == 0 {
		return ErrNoShowBeforeRestore
	}
	if t.CallsInCycle < t.Policy.RestoreCalls && (!exceptional || reason == ReasonAfterRestore) {
		return ErrNoShowTooEarly
	}
	return t.absent(now, reason)
}

func (t *Ticket) absent(now time.Time, reason string) error {
	if err := t.move(NoShow, reason, now); err != nil {
		return err
	}
	t.NoShowAt = pointer(now)
	return nil
}

// CloseRestoreWindow is the scheduled SKIPPED to NO_SHOW transition.
func (t *Ticket) CloseRestoreWindow(now time.Time) error {
	if t.Status != Skipped {
		return ErrInvalidTransition
	}
	if until := t.RestoreUntil(); until == nil || now.Before(*until) {
		return ErrInvalidTransition
	}
	return t.absent(now, ReasonRestoreExpired)
}

// CloseCheckIn is the scheduled outcome of a missed deadline: NO_SHOW when the
// customer had a real opportunity to check in, otherwise EXPIRED.
func (t *Ticket) CloseCheckIn(now time.Time, opportunity bool) error {
	if t.Status != Booked || now.Before(t.CheckInDeadlineAt) {
		return ErrInvalidTransition
	}
	if opportunity {
		return t.absent(now, ReasonDeadlinePassed)
	}
	if err := t.move(Expired, ReasonNoOpportunity, now); err != nil {
		return err
	}
	t.ExpiredAt = pointer(now)
	return nil
}

// Promise moves the deadline later when the estimate slips. It never moves the
// deadline earlier and reports whether anything changed.
func (t *Ticket) Promise(estimate *time.Time) bool {
	if t.Status != Booked {
		return false
	}
	_, deadline := t.Policy.Window(t.ServiceStartAt, t.ServiceEndAt, estimate)
	if !deadline.After(t.CheckInDeadlineAt) {
		return false
	}
	t.CheckInDeadlineAt = deadline
	t.DeadlineRevision++
	return true
}

// ExtendDeadline is the one-time Supervisor extension before expiry.
func (t *Ticket) ExtendDeadline(now time.Time, minutes int) error {
	switch {
	case t.Status != Booked:
		return ErrInvalidTransition
	case minutes < 1 || minutes > t.Policy.ExtensionLimitMin:
		return ErrExtensionBounds
	case t.DeadlineExtendedAt != nil:
		return ErrAlreadyExtended
	case !now.Before(t.CheckInDeadlineAt):
		return ErrCheckInExpired
	case !t.CheckInDeadlineAt.Before(t.ServiceEndAt):
		return ErrExtensionAtClosing
	}
	deadline := t.CheckInDeadlineAt.Add(time.Duration(minutes) * time.Minute)
	if deadline.After(t.ServiceEndAt) {
		deadline = t.ServiceEndAt
	}
	t.CheckInDeadlineAt, t.DeadlineExtendedAt = deadline, pointer(now)
	t.DeadlineRevision++
	return nil
}

// Reassign moves a called ticket to another compatible counter. The call
// budget and queue order are unchanged.
func (t *Ticket) Reassign(now time.Time, session Session) error {
	if t.Status != Called {
		return ErrReassignState
	}
	if t.SessionID == session.ID {
		return ErrSameCounter
	}
	if !slices.Contains(session.ServiceIDs, t.ServiceID) {
		return ErrCounterIncompatible
	}
	if err := t.move(Called, "", now); err != nil {
		return err
	}
	t.assign(session)
	return nil
}
