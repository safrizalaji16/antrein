package queues

import (
	"errors"
	"slices"
	"testing"
	"time"
)

var day = time.Date(2026, 12, 7, 1, 0, 0, 0, time.UTC) // 08:00 in Jakarta

func at(minutes int) time.Time { return day.Add(time.Duration(minutes) * time.Minute) }

var (
	counterA = Session{ID: "session-a", CounterID: "counter-a", ServiceIDs: []string{"service"}}
	counterB = Session{ID: "session-b", CounterID: "counter-b", ServiceIDs: []string{"service"}}
	counterX = Session{ID: "session-x", CounterID: "counter-x", ServiceIDs: []string{"other"}}
)

func booked() *Ticket {
	return &Ticket{ID: "ticket", ServiceID: "service", Status: Booked, Policy: NewPolicy(7, 30, 100, 60, 15),
		ServiceStartAt: at(0), ServiceEndAt: at(480), CheckInOpensAt: at(0), CheckInDeadlineAt: at(135), BookedAt: at(-60), PublicExpiresAt: PublicExpiry(at(480))}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func wantErr(t *testing.T, got, want error) {
	t.Helper()
	if !errors.Is(got, want) {
		t.Fatalf("error = %v, want %v", got, want)
	}
}

func called(t *testing.T) *Ticket {
	t.Helper()
	ticket := booked()
	must(t, ticket.CheckIn(at(10), MethodQR))
	must(t, ticket.Call(at(20), counterA))
	return ticket
}

func skipped(t *testing.T) *Ticket {
	t.Helper()
	ticket := called(t)
	must(t, ticket.Recall(at(21), counterA.ID))
	must(t, ticket.Recall(at(22), counterA.ID))
	must(t, ticket.Skip(at(23), ReasonThreeCalls, false))
	return ticket
}

func TestTransitionMatrixMatchesApprovedPolicy(t *testing.T) {
	all := []Status{Booked, CheckedIn, Called, Serving, Completed, Skipped, Cancelled, NoShow, Expired}
	allowed := map[Status][]Status{
		Booked: {CheckedIn, Cancelled, NoShow, Expired}, CheckedIn: {Called, Cancelled}, Called: {Called, Serving, Skipped, NoShow},
		Skipped: {Called, NoShow}, Serving: {Completed},
	}
	for _, from := range all {
		for _, to := range all {
			if got, want := from.Allows(to), slices.Contains(allowed[from], to); got != want {
				t.Errorf("%s -> %s allowed = %v, want %v", from, to, got, want)
			}
		}
		if got, want := from.Terminal(), slices.Contains([]Status{Completed, Cancelled, NoShow, Expired}, from); got != want {
			t.Errorf("%s terminal = %v, want %v", from, got, want)
		}
		if !from.Valid() {
			t.Errorf("%s must be a known status", from)
		}
	}
	if Status("NEAR_TURN").Valid() {
		t.Error("invented statuses must be rejected")
	}
}

func TestCheckInWindowIsHalfOpen(t *testing.T) {
	ticket := booked()
	ticket.CheckInOpensAt = at(75)
	wantErr(t, ticket.CheckIn(at(75).Add(-time.Second), MethodQR), ErrCheckInNotOpen)
	wantErr(t, ticket.CheckIn(at(135), MethodQR), ErrCheckInExpired)
	must(t, ticket.CheckIn(at(75), MethodStaff))
	if ticket.Status != CheckedIn || ticket.CheckInMethod != MethodStaff || !ticket.CheckedInAt.Equal(at(75)) {
		t.Fatalf("check-in not recorded: %+v", ticket)
	}
	wantErr(t, ticket.CheckIn(at(76), MethodQR), ErrAlreadyCheckedIn)
	edge := booked()
	must(t, edge.CheckIn(at(135).Add(-time.Nanosecond), MethodQR))
}

func TestRecallNeedsOneMinuteAndStopsAtThreeCalls(t *testing.T) {
	ticket := called(t)
	wantErr(t, ticket.Recall(at(20).Add(59*time.Second), counterA.ID), ErrRecallTooSoon)
	wantErr(t, ticket.Recall(at(21), counterB.ID), ErrNotOwned)
	wantErr(t, ticket.Skip(at(21), ReasonThreeCalls, false), ErrSkipTooEarly)
	must(t, ticket.Recall(at(21), counterA.ID))
	must(t, ticket.Recall(at(22), counterA.ID))
	wantErr(t, ticket.Recall(at(23), counterA.ID), ErrRecallLimit)
	if ticket.TotalCalls != 3 || ticket.Status != Called {
		t.Fatalf("calls = %d, status = %s", ticket.TotalCalls, ticket.Status)
	}
	must(t, ticket.Skip(at(23), ReasonThreeCalls, false))
	if ticket.CounterID != "" || ticket.SessionID != "" {
		t.Error("a skipped ticket must release its counter")
	}
}

func TestRecallWindowClosesAfterFiveMinutes(t *testing.T) {
	ticket := called(t)
	must(t, ticket.Recall(at(25), counterA.ID))
	wantErr(t, ticket.Recall(at(26), counterA.ID), ErrRecallWindowClosed)
	late := called(t)
	wantErr(t, late.Recall(at(25).Add(time.Second), counterA.ID), ErrRecallWindowClosed)
	wantErr(t, late.Skip(at(26), "OPERATIONAL_FLOW", false), ErrSkipTooEarly)
	must(t, late.Skip(at(26), "OPERATIONAL_FLOW", true))
}

func TestRestoreHappensOnceWithinFifteenMinutes(t *testing.T) {
	ticket := skipped(t) // skipped at minute 23
	wantErr(t, ticket.CloseRestoreWindow(at(38).Add(-time.Second)), ErrInvalidTransition)
	wantErr(t, ticket.Restore(at(38), counterA), ErrRestoreExpired)
	wantErr(t, ticket.Restore(at(30), counterX), ErrCounterIncompatible)
	must(t, ticket.Restore(at(38).Add(-time.Second), counterB))
	if ticket.TotalCalls != 4 || ticket.CallsInCycle != 1 || ticket.CounterID != counterB.CounterID {
		t.Fatalf("restore state: %+v", ticket)
	}
	wantErr(t, ticket.Skip(at(40), ReasonThreeCalls, true), ErrSkipAfterRestore)
	wantErr(t, ticket.MarkUnanswered(at(39), ReasonAfterRestore, false), ErrNoShowTooEarly)
	must(t, ticket.Recall(at(39), counterB.ID))
	wantErr(t, ticket.Recall(at(41), counterB.ID), ErrRecallLimit)
	must(t, ticket.MarkUnanswered(at(41), ReasonAfterRestore, false))
	if ticket.Status != NoShow || ticket.TotalCalls != 5 {
		t.Fatalf("status = %s, calls = %d", ticket.Status, ticket.TotalCalls)
	}
}

func TestExpiredRestoreWindowBecomesNoShow(t *testing.T) {
	ticket := skipped(t)
	must(t, ticket.CloseRestoreWindow(at(38)))
	if ticket.Status != NoShow || ticket.StatusReason != ReasonRestoreExpired {
		t.Fatalf("status = %s, reason = %s", ticket.Status, ticket.StatusReason)
	}
}

func TestNoShowIsNotAShortcutForTheInitialCallCycle(t *testing.T) {
	wantErr(t, called(t).MarkUnanswered(at(30), "CUSTOMER_ABSENT", true), ErrNoShowBeforeRestore)
	restored := skipped(t)
	must(t, restored.Restore(at(30), counterA))
	wantErr(t, restored.MarkUnanswered(at(31), ReasonAfterRestore, true), ErrNoShowTooEarly)
	must(t, restored.MarkUnanswered(at(31), "CUSTOMER_ABSENT", true))
}

func TestCancellationReleasesCapacityOnlyWhileRegistrationIsOpen(t *testing.T) {
	open := booked()
	must(t, open.Cancel(at(10), ReasonCustomerRequest, true))
	if open.CapacityReleasedAt == nil {
		t.Error("cancellation before cutoff must release capacity")
	}
	closed := booked()
	must(t, closed.CheckIn(at(10), MethodQR))
	must(t, closed.Cancel(at(11), ReasonCustomerRequest, false))
	if closed.CapacityReleasedAt != nil {
		t.Error("cancellation after cutoff must keep capacity consumed")
	}
	wantErr(t, closed.Cancel(at(12), ReasonCustomerRequest, true), ErrTicketFinished)
	wantErr(t, called(t).Cancel(at(21), ReasonCustomerRequest, true), ErrCannotCancel)
	wantErr(t, skipped(t).Cancel(at(24), ReasonCustomerRequest, true), ErrCannotCancel)
}

func TestServiceLifecycleAndTerminalRetention(t *testing.T) {
	ticket := called(t)
	wantErr(t, ticket.Start(at(21), counterB.ID), ErrNotOwned)
	wantErr(t, ticket.Complete(at(21), counterA.ID), ErrInvalidTransition)
	must(t, ticket.Start(at(21), counterA.ID))
	wantErr(t, ticket.Skip(at(22), ReasonThreeCalls, true), ErrInvalidTransition)
	must(t, ticket.Complete(at(30), counterA.ID))
	if !ticket.TerminalAt.Equal(at(30)) || !ticket.RetentionDueAt.Equal(at(30).AddDate(0, 0, 90)) || !ticket.PublicExpiresAt.Equal(at(30).AddDate(0, 0, 7)) {
		t.Fatalf("terminal markers: %+v", ticket)
	}
	for name, action := range map[string]func() error{
		"call":     func() error { return ticket.Call(at(31), counterA) },
		"start":    func() error { return ticket.Start(at(31), counterA.ID) },
		"restore":  func() error { return ticket.Restore(at(31), counterA) },
		"cancel":   func() error { return ticket.Cancel(at(31), ReasonCustomerRequest, true) },
		"check-in": func() error { return ticket.CheckIn(at(31), MethodQR) },
		"no-show":  func() error { return ticket.MarkUnanswered(at(31), ReasonAfterRestore, true) },
		"extend":   func() error { return ticket.ExtendDeadline(at(31), 10) },
		"reassign": func() error { return ticket.Reassign(at(31), counterB) },
	} {
		if action() == nil {
			t.Errorf("%s must be rejected on a terminal ticket", name)
		}
	}
	if ticket.Status != Completed {
		t.Fatalf("terminal status changed to %s", ticket.Status)
	}
}

func TestScheduledCheckInOutcome(t *testing.T) {
	early := booked()
	wantErr(t, early.CloseCheckIn(at(135).Add(-time.Second), true), ErrInvalidTransition)
	missed := booked()
	must(t, missed.CloseCheckIn(at(135), true))
	if missed.Status != NoShow || missed.StatusReason != ReasonDeadlinePassed {
		t.Fatalf("missed deadline = %s (%s)", missed.Status, missed.StatusReason)
	}
	none := booked()
	must(t, none.CloseCheckIn(at(135), false))
	if none.Status != Expired || none.StatusReason != ReasonNoOpportunity {
		t.Fatalf("no opportunity = %s (%s)", none.Status, none.StatusReason)
	}
	arrived := booked()
	must(t, arrived.CheckIn(at(10), MethodQR))
	wantErr(t, arrived.CloseCheckIn(at(500), true), ErrInvalidTransition)
}

func TestPromisedDeadlineNeverMovesEarlier(t *testing.T) {
	ticket := booked()
	earlier, later, beyond := at(60), at(200), at(475)
	if ticket.Promise(&earlier) || !ticket.CheckInDeadlineAt.Equal(at(135)) {
		t.Fatal("an earlier estimate must not shorten the promise")
	}
	if !ticket.Promise(&later) || !ticket.CheckInDeadlineAt.Equal(at(215)) || ticket.DeadlineRevision != 1 {
		t.Fatalf("deadline = %v", ticket.CheckInDeadlineAt)
	}
	if !ticket.Promise(&beyond) || !ticket.CheckInDeadlineAt.Equal(at(480)) {
		t.Fatal("the deadline must stop at service end")
	}
	unknown := booked()
	if !unknown.Promise(nil) || !unknown.CheckInDeadlineAt.Equal(at(480)) {
		t.Fatal("a lost estimate must fall back to service end")
	}
}

func TestSupervisorExtensionIsBoundedAndSingleUse(t *testing.T) {
	ticket := booked()
	wantErr(t, ticket.ExtendDeadline(at(100), 31), ErrExtensionBounds)
	wantErr(t, ticket.ExtendDeadline(at(135), 10), ErrCheckInExpired)
	must(t, ticket.ExtendDeadline(at(100), 30))
	if !ticket.CheckInDeadlineAt.Equal(at(165)) {
		t.Fatalf("deadline = %v", ticket.CheckInDeadlineAt)
	}
	wantErr(t, ticket.ExtendDeadline(at(101), 5), ErrAlreadyExtended)
	closing := booked()
	closing.CheckInDeadlineAt = at(470)
	must(t, closing.ExtendDeadline(at(100), 30))
	if !closing.CheckInDeadlineAt.Equal(at(480)) {
		t.Error("an extension must not pass service end")
	}
}

func TestReassignKeepsCallBudget(t *testing.T) {
	ticket := called(t)
	wantErr(t, ticket.Reassign(at(21), counterA), ErrSameCounter)
	wantErr(t, ticket.Reassign(at(21), counterX), ErrCounterIncompatible)
	must(t, ticket.Reassign(at(21), counterB))
	if ticket.TotalCalls != 1 || ticket.Status != Called || ticket.CounterID != counterB.CounterID {
		t.Fatalf("reassigned state: %+v", ticket)
	}
	must(t, ticket.Start(at(22), counterB.ID))
	wantErr(t, ticket.Reassign(at(23), counterA), ErrReassignState)
}

func TestEstimateAndWindow(t *testing.T) {
	load := Load{ActiveCounters: 2, Duration: 10 * time.Minute}
	if got := load.Estimate(at(30), at(0), 5); got == nil || !got.Equal(at(55)) {
		t.Fatalf("estimate = %v, want minute 55", got)
	}
	if got := load.Estimate(at(-60), at(0), 0); got == nil || !got.Equal(at(0)) {
		t.Fatalf("estimate before opening = %v, want service start", got)
	}
	if (Load{Duration: time.Minute}).Estimate(at(0), at(0), 3) != nil {
		t.Fatal("no active counter must yield no estimate")
	}
	policy := NewPolicy(7, 30, 100, 60, 15)
	estimate := at(120)
	opens, deadline := policy.Window(at(0), at(480), &estimate)
	if !opens.Equal(at(60)) || !deadline.Equal(at(135)) {
		t.Fatalf("window = %v - %v", opens, deadline)
	}
	soon := at(20)
	if opens, _ = policy.Window(at(0), at(480), &soon); !opens.Equal(at(0)) {
		t.Fatal("the window cannot open before service start")
	}
	late := at(600)
	if opens, deadline = policy.Window(at(0), at(480), &late); !deadline.Equal(at(480)) || opens.After(deadline) {
		t.Fatalf("late window = %v - %v", opens, deadline)
	}
	if opens, deadline = policy.Window(at(0), at(480), nil); !opens.Equal(at(0)) || !deadline.Equal(at(480)) {
		t.Fatal("without an estimate the whole service day is offered")
	}
	if EffectiveDuration(4*time.Minute, 4, 9*time.Minute) != 9*time.Minute || EffectiveDuration(4*time.Minute, 5, 9*time.Minute) != 4*time.Minute {
		t.Fatal("the median needs the minimum sample")
	}
}

func TestNearTurnThresholds(t *testing.T) {
	for _, test := range []struct{ ahead, notified, want int }{
		{6, 0, 0}, {5, 0, 5}, {4, 5, 0}, {2, 5, 2}, {1, 0, 2}, {0, 2, 0}, {5, 2, 0},
	} {
		if got := NearTurn(test.ahead, test.notified); got != test.want {
			t.Errorf("NearTurn(%d, %d) = %d, want %d", test.ahead, test.notified, got, test.want)
		}
	}
}

func TestQueueNumberFormat(t *testing.T) {
	for sequence, want := range map[int]string{1: "CS-001", 23: "CS-023", 999: "CS-999", 1000: "CS-1000"} {
		if got := FormatNumber("CS", sequence); got != want {
			t.Errorf("FormatNumber(%d) = %s, want %s", sequence, got, want)
		}
	}
}

func TestPhoneNormalization(t *testing.T) {
	for input, want := range map[string]string{
		"0812-3456-7890": "+6281234567890", "+62 812 3456 7890": "+6281234567890", "62812 3456 7890": "+6281234567890",
		"812.3456.7890": "+6281234567890", "+62 0812 3456 7890": "+6281234567890", "+14155552671": "+14155552671",
	} {
		if got, ok := NormalizePhone(input); !ok || got != want {
			t.Errorf("NormalizePhone(%q) = %q, %v", input, got, ok)
		}
	}
	for _, input := range []string{"", "0812", "abc", "0812345678901234567", "0812+345678", "00628123"} {
		if got, ok := NormalizePhone(input); ok {
			t.Errorf("NormalizePhone(%q) accepted %q", input, got)
		}
	}
}

func TestCustomerPrivacyForms(t *testing.T) {
	customer, err := NewCustomer("  Siti   Nur'aini  Rahma ", "081234567890")
	must(t, err)
	if customer.Name != "Siti Nur'aini Rahma" || Alias(customer.Name) != "Siti R." || Alias("Budi") != "Budi" {
		t.Errorf("name = %q, alias = %q", customer.Name, Alias(customer.Name))
	}
	if got := MaskPhone(customer.Phone); got != "••••••7890" {
		t.Errorf("mask = %q", got)
	}
	if got := SearchTerms(customer.Name); !slices.Equal(got, []string{"siti nur'aini rahma", "siti", "nur'aini", "rahma"}) {
		t.Errorf("terms = %q", got)
	}
	for _, name := range []string{"", "A", "12345", "<script>", "Budi 08123"} {
		if _, err := NewCustomer(name, "081234567890"); err == nil {
			t.Errorf("name %q must be rejected", name)
		}
	}
}
