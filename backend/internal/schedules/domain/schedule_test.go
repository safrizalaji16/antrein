package schedules

import (
	"testing"
	"time"
)

func zone(t *testing.T, name string) *time.Location {
	t.Helper()
	location, err := time.LoadLocation(name)
	if err != nil {
		t.Fatal(err)
	}
	return location
}

func number(value int) *int { return &value }

func hour(value int) *Clock {
	clock := Clock(value * 60)
	return &clock
}

var (
	rules  = Rules{ServiceID: "a", Capacity: 100, Cutoff: 30 * time.Minute, Horizon: 7}
	weekly = []Weekly{{Weekday: 1, Start: 8 * 60, End: 17 * 60}, {Weekday: 6, Start: 9 * 60, End: 12 * 60, Capacity: number(20)}}
)

func TestServiceDateFollowsLocationTimezone(t *testing.T) {
	// 17:30 UTC on Sunday is already Monday in Jakarta and Jayapura.
	now := time.Date(2026, 12, 6, 17, 30, 0, 0, time.UTC)
	for name, want := range map[string]string{"Asia/Jakarta": "2026-12-07", "Asia/Jayapura": "2026-12-07", "Europe/London": "2026-12-06"} {
		if got := Today(now, zone(t, name)); got != want {
			t.Errorf("%s today = %s, want %s", name, got, want)
		}
	}
	jakarta, jayapura := Resolve("2026-12-07", zone(t, "Asia/Jakarta"), rules, weekly, nil), Resolve("2026-12-07", zone(t, "Asia/Jayapura"), rules, weekly, nil)
	if got := jakarta.StartAt.Sub(jayapura.StartAt); got != 2*time.Hour {
		t.Errorf("08:00 Jakarta is %s after 08:00 Jayapura, want 2h", got)
	}
}

func TestHorizonHasSevenDatesIncludingToday(t *testing.T) {
	now := time.Date(2026, 12, 28, 2, 0, 0, 0, time.UTC)
	dates := Dates(now, zone(t, "Asia/Jakarta"), 7)
	if len(dates) != 7 || dates[0] != "2026-12-28" || dates[6] != "2027-01-03" {
		t.Errorf("dates = %v", dates)
	}
	if len(Dates(now, time.UTC, 0)) != 0 {
		t.Error("a zero horizon must offer no online date")
	}
}

func TestRegistrationCutoffBoundary(t *testing.T) {
	day := Resolve("2026-12-07", zone(t, "Asia/Jakarta"), rules, weekly, nil)
	cutoff := time.Date(2026, 12, 7, 9, 30, 0, 0, time.UTC) // 16:30 local
	if !day.RegistrationClosesAt.Equal(cutoff) {
		t.Fatalf("closes at %v", day.RegistrationClosesAt)
	}
	if !day.RegistrationOpen(cutoff.Add(-time.Nanosecond)) || day.RegistrationOpen(cutoff) {
		t.Error("registration must be open before the cutoff and closed exactly at it")
	}
}

func TestExceptionPrecedence(t *testing.T) {
	const date = "2026-12-07"
	resolve := func(exceptions ...Exception) Day {
		for index := range exceptions {
			exceptions[index].Date = date
		}
		return Resolve(date, zone(t, "Asia/Jakarta"), rules, weekly, exceptions)
	}
	if day := Resolve("2026-12-08", time.UTC, rules, weekly, nil); day.Open {
		t.Error("a weekday without hours is closed")
	}
	if day := Resolve("2026-12-12", time.UTC, rules, weekly, nil); day.Capacity != 20 {
		t.Errorf("weekday capacity = %d", day.Capacity)
	}
	if day := resolve(Exception{Kind: Closed}, Exception{ServiceID: "a", Kind: Override, Start: hour(9), End: hour(10)}); day.Open {
		t.Error("a location closure must beat a service override")
	}
	if day := resolve(Exception{ServiceID: "b", Kind: Closed}); !day.Open {
		t.Error("another service's exception must not apply")
	}
	day := resolve(Exception{Kind: Override, Start: hour(10), End: hour(14), Capacity: number(50)}, Exception{ServiceID: "a", Kind: Override, Capacity: number(30)})
	if !day.Open || day.Capacity != 30 || day.EndAt.Sub(day.StartAt) != 4*time.Hour {
		t.Errorf("merged day = %+v", day)
	}
	day = resolve(Exception{Kind: RegistrationClosed, Note: "Pelatihan petugas"})
	if !day.Open || day.RegistrationOpen(day.StartAt) || day.Note == "" {
		t.Error("closing registration must keep the service itself open")
	}
	if day := Resolve("2026-12-08", time.UTC, rules, weekly, []Exception{{Date: "2026-12-08", Kind: Override, Start: hour(8), End: hour(12)}}); !day.Open {
		t.Error("an override with hours opens an otherwise closed date")
	}
}

func TestSupervisorMayOnlyTighten(t *testing.T) {
	base := Resolve("2026-12-07", time.UTC, rules, weekly, nil)
	with := func(change func(*Day)) Day {
		day := base
		change(&day)
		return day
	}
	for name, day := range map[string]Day{
		"close":         {Date: base.Date},
		"shorter":       with(func(d *Day) { d.EndAt = d.EndAt.Add(-time.Hour) }),
		"less capacity": with(func(d *Day) { d.Capacity = 10 }),
		"registration":  with(func(d *Day) { d.RegistrationClosed = true }),
		"no change":     base,
	} {
		if !day.Within(base) {
			t.Errorf("%s must be allowed", name)
		}
	}
	for name, day := range map[string]Day{
		"longer":        with(func(d *Day) { d.EndAt = d.EndAt.Add(time.Minute) }),
		"earlier":       with(func(d *Day) { d.StartAt = d.StartAt.Add(-time.Minute) }),
		"more capacity": with(func(d *Day) { d.Capacity++ }),
	} {
		if day.Within(base) {
			t.Errorf("%s must be refused", name)
		}
	}
	if base.Within(Day{Date: base.Date}) {
		t.Error("opening a closed day must be refused")
	}
}

func TestValidation(t *testing.T) {
	if ValidateWeekly([]Weekly{{Weekday: 1, Start: 600, End: 600}}) == nil || ValidateWeekly([]Weekly{{Weekday: 1, Start: 1, End: 2}, {Weekday: 1, Start: 3, End: 4}}) == nil || ValidateWeekly([]Weekly{{Weekday: 8, Start: 1, End: 2}}) == nil {
		t.Error("invalid weekly windows were accepted")
	}
	if _, ok := ParseClock("8:00"); ok {
		t.Error("non-canonical clock accepted")
	}
	for _, item := range []Exception{{Date: "2026-02-30", Kind: Closed}, {Date: "2026-12-07", Kind: Override}, {Date: "2026-12-07", Kind: Closed, Capacity: number(5)}, {Date: "2026-12-07", Kind: "PARTY"}} {
		if item.Validate() == nil {
			t.Errorf("%+v accepted", item)
		}
	}
}
