// Package queues owns the queue state machine and every approved timing,
// ordering, and capacity rule. It performs no I/O and reads no clock.
package queues

import "time"

// PolicyVersion identifies the approved operating policy.
const PolicyVersion = "QUEUE_POLICY_V1"

// ConsentVersion identifies the privacy notice customers accept.
const ConsentVersion = "PRIVACY_POLICY_V1"

// Policy is the immutable rule snapshot stored on each ticket. Later
// configuration changes never rewrite it.
type Policy struct {
	Version            string   `json:"version"`
	HorizonDays        int      `json:"horizonDays"`
	CutoffMinutes      int      `json:"cutoffMinutes"`
	CapacityMode       string   `json:"capacityMode"`
	Capacity           int      `json:"capacity"`
	PriorityMode       string   `json:"priorityMode"`
	Mechanisms         []string `json:"checkInMechanisms"`
	OpensBeforeMinutes int      `json:"checkInOpensBeforeMinutes"`
	ToleranceMinutes   int      `json:"arrivalToleranceMinutes"`
	InitialCalls       int      `json:"initialCalls"`
	RestoreCalls       int      `json:"restoreCalls"`
	CallIntervalSec    int      `json:"callIntervalSeconds"`
	CallWindowSec      int      `json:"callWindowSeconds"`
	RestoreWindowSec   int      `json:"restoreWindowSeconds"`
	ExtensionLimitMin  int      `json:"extensionLimitMinutes"`
}

// NewPolicy builds the QUEUE_POLICY_V1 snapshot for a service configuration.
func NewPolicy(horizonDays, cutoffMinutes, capacity, opensBeforeMinutes, toleranceMinutes int) Policy {
	return Policy{
		Version: PolicyVersion, HorizonDays: horizonDays, CutoffMinutes: cutoffMinutes, CapacityMode: "SHARED", Capacity: capacity, PriorityMode: "DISABLED",
		Mechanisms: []string{string(MethodQR), string(MethodStaff)}, OpensBeforeMinutes: opensBeforeMinutes, ToleranceMinutes: toleranceMinutes,
		InitialCalls: 3, RestoreCalls: 2, CallIntervalSec: 60, CallWindowSec: 300, RestoreWindowSec: 900, ExtensionLimitMin: 30,
	}
}

func (p Policy) callLimit(cycle int) int {
	if cycle == 0 {
		return p.InitialCalls
	}
	return p.RestoreCalls
}

func (p Policy) callInterval() time.Duration  { return time.Duration(p.CallIntervalSec) * time.Second }
func (p Policy) callWindow() time.Duration    { return time.Duration(p.CallWindowSec) * time.Second }
func (p Policy) restoreWindow() time.Duration { return time.Duration(p.RestoreWindowSec) * time.Second }

// ChallengeTTL is the maximum validity of an on-site QR challenge.
const ChallengeTTL = 5 * time.Minute

// Window computes the check-in interval for an estimate. Without a usable
// estimate the whole service day is offered.
func (p Policy) Window(serviceStart, serviceEnd time.Time, estimate *time.Time) (opens, deadline time.Time) {
	if estimate == nil {
		return serviceStart, serviceEnd
	}
	opens = estimate.Add(-time.Duration(p.OpensBeforeMinutes) * time.Minute)
	if opens.Before(serviceStart) {
		opens = serviceStart
	}
	deadline = estimate.Add(time.Duration(p.ToleranceMinutes) * time.Minute)
	if deadline.After(serviceEnd) {
		deadline = serviceEnd
	}
	if opens.After(deadline) {
		opens = deadline
	}
	return opens, deadline
}

// Load is the current demand and supply of one service day.
type Load struct {
	Booked         int
	CheckedIn      int
	InService      int // called or serving
	ActiveCounters int
	Duration       time.Duration // effective service duration
}

// Flags explain an estimate without pretending precision.
const (
	FlagNoActiveCounter  = "NO_ACTIVE_COUNTER"
	FlagMayExceedClosing = "MAY_EXCEED_CLOSING"
)

// Estimate applies ahead × duration ÷ active counters. It returns nil when no
// compatible counter is open, because dividing by an imagined counter would
// imply progress that is not happening.
func (l Load) Estimate(now, serviceStart time.Time, ahead int) *time.Time {
	if l.ActiveCounters < 1 || l.Duration <= 0 {
		return nil
	}
	start := now
	if serviceStart.After(start) {
		start = serviceStart
	}
	wait := (time.Duration(max(ahead, 0))*l.Duration + time.Duration(l.ActiveCounters) - 1) / time.Duration(l.ActiveCounters)
	// Minute precision is honest for an estimate and keeps polling responses stable.
	estimate := start.Add(wait + time.Minute - 1).Truncate(time.Minute)
	return &estimate
}

// EffectiveDuration prefers the recent median and falls back to configuration
// when the sample is too small to be meaningful.
func EffectiveDuration(median time.Duration, sample int, configured time.Duration) time.Duration {
	if sample >= MinimumSample && median > 0 {
		return median
	}
	return configured
}

// Sample bounds for the rolling median.
const (
	MinimumSample = 5
	SampleSize    = 20
	SampleDays    = 14
)

// NearTurn returns the most urgent threshold newly crossed, or zero. notified
// is the lowest threshold already recorded for the ticket, zero when none.
func NearTurn(ahead, notified int) int {
	for _, threshold := range []int{2, 5} {
		if ahead <= threshold && (notified == 0 || threshold < notified) {
			return threshold
		}
	}
	return 0
}
