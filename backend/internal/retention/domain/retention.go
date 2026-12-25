// Package retention encodes the PRIVACY_POLICY_V1 deletion schedule. Ticket
// due dates are stamped when a ticket reaches a terminal status; everything
// else is deleted by age.
package retention

import (
	"context"
	"time"
)

const day = 24 * time.Hour

// PolicyVersion identifies the approved schedule.
const PolicyVersion = "PRIVACY_POLICY_V1"

// Reason is the catalogued ledger reason for scheduled deletion.
const Reason = "RETENTION_EXPIRED"

// MinimumCell is the smallest count kept in de-identified aggregates.
const MinimumCell = 10

const (
	NotificationAge  = 90 * day
	UserAge          = 90 * day
	AuditAddressAge  = 90 * day
	PublishedAge     = 7 * day
	DeadLetterAge    = 30 * day
	SequenceAge      = 90 * day
	ScopeAge         = 30 * day
	SessionAge       = 7 * day
	RealtimeAge      = time.Hour
	auditMonths      = 24
	aggregateMonths  = 36
	ledgerMonths     = 24
	TicketsPerPass   = 200
	MaxTicketsPerRun = 20_000
)

// Cutoffs are the instants before which each data class is deleted.
type Cutoffs struct {
	Now          time.Time
	Notification time.Time
	User         time.Time
	AuditAddress time.Time
	Audit        time.Time
	Published    time.Time
	DeadLetter   time.Time
	Sequence     time.Time
	Scope        time.Time
	Session      time.Time
	Realtime     time.Time
	Aggregate    time.Time
	Ledger       time.Time
}

// At computes every cutoff for one run.
func At(now time.Time) Cutoffs {
	return Cutoffs{
		Now: now, Notification: now.Add(-NotificationAge), User: now.Add(-UserAge), AuditAddress: now.Add(-AuditAddressAge),
		Audit: now.AddDate(0, -auditMonths, 0), Published: now.Add(-PublishedAge), DeadLetter: now.Add(-DeadLetterAge), Sequence: now.Add(-SequenceAge),
		Scope: now.Add(-ScopeAge), Session: now.Add(-SessionAge), Realtime: now.Add(-RealtimeAge),
		Aggregate: now.AddDate(0, -aggregateMonths, 0), Ledger: now.AddDate(0, -ledgerMonths, 0),
	}
}

// Repository deletes expired rows.
type Repository interface {
	// DueTickets locks tickets past retention that have no active legal hold.
	DueTickets(ctx context.Context, now time.Time, limit int) ([]string, error)
	// Aggregate stores suppressed daily totals for the affected service days.
	Aggregate(ctx context.Context, ticketIDs []string, now time.Time) error
	DeleteTickets(ctx context.Context, ticketIDs []string) error
	AppendLedger(ctx context.Context, subjectType string, digests [][]byte, now time.Time) error
	// AnonymizeUsers erases accounts deactivated before the cutoff.
	AnonymizeUsers(ctx context.Context, before, now time.Time, limit int) ([]string, error)
	// Purge deletes the age-based classes and returns counts per class.
	Purge(ctx context.Context, cutoffs Cutoffs) (map[string]int64, error)
}
