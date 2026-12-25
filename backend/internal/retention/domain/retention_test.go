package retention

import (
	"testing"
	"time"
)

func TestCutoffsFollowTheApprovedSchedule(t *testing.T) {
	now := time.Date(2026, 12, 25, 3, 0, 0, 0, time.UTC)
	cutoffs := At(now)
	for name, item := range map[string]struct{ got, want time.Time }{
		"audit 24 months":         {cutoffs.Audit, time.Date(2024, 12, 25, 3, 0, 0, 0, time.UTC)},
		"audit address 90 days":   {cutoffs.AuditAddress, time.Date(2026, 9, 26, 3, 0, 0, 0, time.UTC)},
		"aggregate 36 months":     {cutoffs.Aggregate, time.Date(2023, 12, 25, 3, 0, 0, 0, time.UTC)},
		"ledger 24 months":        {cutoffs.Ledger, time.Date(2024, 12, 25, 3, 0, 0, 0, time.UTC)},
		"published outbox 7 days": {cutoffs.Published, time.Date(2026, 12, 18, 3, 0, 0, 0, time.UTC)},
		"dead letters 30 days":    {cutoffs.DeadLetter, time.Date(2026, 11, 25, 3, 0, 0, 0, time.UTC)},
	} {
		if !item.got.Equal(item.want) {
			t.Errorf("%s = %s, want %s", name, item.got, item.want)
		}
	}
}
