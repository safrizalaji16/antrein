// Package app runs the scheduled deletion job.
package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/safrizalaji16/antrein/backend/internal/platform/clock"
	"github.com/safrizalaji16/antrein/backend/internal/platform/db"
	"github.com/safrizalaji16/antrein/backend/internal/platform/metrics"
	"github.com/safrizalaji16/antrein/backend/internal/platform/secure"
	retention "github.com/safrizalaji16/antrein/backend/internal/retention/domain"
)

type Service struct {
	Repo    retention.Repository
	Tx      db.Transactor
	Ledger  *secure.Digest
	Metrics *metrics.Registry
	Logger  *slog.Logger
	Now     clock.Clock
}

// Run deletes everything that is due. Each step is independent, so one failure
// does not keep other expired data alive, and a rerun continues where it left.
func (s *Service) Run(ctx context.Context) error {
	cutoffs := retention.At(s.Now())
	counts := map[string]int64{}
	var failures []error
	tickets, err := s.tickets(ctx, cutoffs)
	counts["queue_ticket"] = tickets
	if err != nil {
		failures = append(failures, fmt.Errorf("delete tickets: %w", err))
	}
	users, err := s.users(ctx, cutoffs)
	counts["user"] = users
	if err != nil {
		failures = append(failures, fmt.Errorf("anonymize users: %w", err))
	}
	purged, err := s.Repo.Purge(ctx, cutoffs)
	if err != nil {
		failures = append(failures, fmt.Errorf("purge expired records: %w", err))
	}
	total := tickets + users
	attributes := []any{"policy", retention.PolicyVersion, "queue_ticket", tickets, "user", users}
	for class, count := range purged {
		counts[class] = count
		total += count
		attributes = append(attributes, class, count)
	}
	for class, count := range counts {
		s.Metrics.Add("antrein_retention_deleted_total", float64(count), "class", class)
	}
	if len(failures) > 0 {
		s.Metrics.Inc("antrein_retention_failures_total")
		return errors.Join(failures...)
	}
	s.Metrics.Set("antrein_retention_last_success_timestamp", float64(cutoffs.Now.Unix()))
	if total > 0 {
		s.Logger.InfoContext(ctx, "retention run", attributes...)
	}
	return nil
}

func (s *Service) tickets(ctx context.Context, cutoffs retention.Cutoffs) (int64, error) {
	var total int64
	for total < retention.MaxTicketsPerRun {
		count := 0
		err := s.Tx.InTx(ctx, func(ctx context.Context) error {
			due, err := s.Repo.DueTickets(ctx, cutoffs.Now, retention.TicketsPerPass)
			if err != nil || len(due) == 0 {
				count = 0
				return err
			}
			count = len(due)
			if err := s.Repo.Aggregate(ctx, due, cutoffs.Now); err != nil {
				return err
			}
			if err := s.Repo.DeleteTickets(ctx, due); err != nil {
				return err
			}
			return s.Repo.AppendLedger(ctx, "queue_ticket", s.digests(due), cutoffs.Now)
		})
		if err != nil {
			return total, err
		}
		total += int64(count)
		if count < retention.TicketsPerPass {
			break
		}
	}
	return total, nil
}

func (s *Service) users(ctx context.Context, cutoffs retention.Cutoffs) (int64, error) {
	var count int64
	err := s.Tx.InTx(ctx, func(ctx context.Context) error {
		erased, err := s.Repo.AnonymizeUsers(ctx, cutoffs.User, cutoffs.Now, retention.TicketsPerPass)
		count = int64(len(erased))
		if err != nil || count == 0 {
			return err
		}
		return s.Repo.AppendLedger(ctx, "user", s.digests(erased), cutoffs.Now)
	})
	return count, err
}

// digests are keyed, so the ledger alone cannot be matched to a ticket.
func (s *Service) digests(ids []string) [][]byte {
	output := make([][]byte, len(ids))
	for index, id := range ids {
		output[index] = s.Ledger.Sum("deletion", id)
	}
	return output
}
