// Package clock provides an injectable source of server time.
package clock

import "time"

// Clock returns the current instant in UTC.
type Clock func() time.Time

// System is the production clock. PostgreSQL stores microseconds, so values are
// truncated to survive a round trip unchanged.
func System() time.Time { return time.Now().UTC().Truncate(time.Microsecond) }
