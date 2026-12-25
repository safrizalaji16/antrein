package app

import (
	"strings"
	"testing"

	auth "github.com/safrizalaji16/antrein/backend/internal/auth/domain"
	reports "github.com/safrizalaji16/antrein/backend/internal/reports/domain"
)

func TestOfficerReportsAreLimitedToOwnWork(t *testing.T) {
	officer := auth.Principal{UserID: "me", Permissions: []string{string(auth.ReportsReadOwn)}, LocationIDs: []string{"loc"}}
	filter := reports.Filter{LocationID: "loc"}
	if err := authorize(officer, &filter); err != nil || filter.OfficerID != "me" || len(filter.Locations) != 1 {
		t.Fatalf("filter = %+v, err = %v", filter, err)
	}
	for _, denied := range []reports.Filter{{OfficerID: "other"}, {LocationID: "elsewhere"}} {
		if authorize(officer, &denied) == nil {
			t.Errorf("%+v must be refused", denied)
		}
	}
	if authorize(auth.Principal{}, &reports.Filter{}) == nil {
		t.Error("a user without report permission must be refused")
	}
}

func TestRangeValidation(t *testing.T) {
	for _, filter := range []reports.Filter{{}, {From: "2026-12-02", To: "2026-12-01"}, {From: "2025-01-01", To: "2026-12-01"}, {From: "2026-12-01", To: "2026-12-01", Status: "WAITING"}} {
		if _, _, err := validate(filter); err == nil {
			t.Errorf("%+v must be rejected", filter)
		}
	}
	if _, _, err := validate(reports.Filter{From: "2026-01-01", To: "2026-12-31"}); err != nil {
		t.Errorf("a full year must be accepted: %v", err)
	}
}

func TestCSVNeutralizesFormulas(t *testing.T) {
	var output strings.Builder
	if err := writeCSV(&output, []reports.DayRow{{Date: "2026-12-07", LocationName: "=HYPERLINK(\"x\")", ServiceName: "Layanan, Umum"}}); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(output.String(), "\n")
	if !strings.HasPrefix(lines[1], `2026-12-07,"'=HYPERLINK(""x"")","Layanan, Umum",0,`) {
		t.Errorf("row = %s", lines[1])
	}
	if strings.Count(lines[0], ",") != strings.Count(strings.ReplaceAll(lines[1], "Layanan, Umum", ""), ",") {
		t.Error("header and row must have the same number of columns")
	}
}
