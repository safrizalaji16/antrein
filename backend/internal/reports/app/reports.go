// Package app authorizes reports and audits exports.
package app

import (
	"context"
	"encoding/csv"
	"io"
	"strconv"
	"strings"
	"time"

	auditapp "github.com/safrizalaji16/antrein/backend/internal/audit/app"
	audit "github.com/safrizalaji16/antrein/backend/internal/audit/domain"
	auth "github.com/safrizalaji16/antrein/backend/internal/auth/domain"
	"github.com/safrizalaji16/antrein/backend/internal/platform/fault"
	"github.com/safrizalaji16/antrein/backend/internal/platform/ids"
	queues "github.com/safrizalaji16/antrein/backend/internal/queues/domain"
	reports "github.com/safrizalaji16/antrein/backend/internal/reports/domain"
)

type Service struct {
	Repo  reports.Repository
	Audit *auditapp.Service
}

// authorize narrows the filter to the caller's scope. An officer without the
// location report permission sees only their own productivity.
func authorize(actor auth.Principal, filter *reports.Filter) error {
	if !actor.Can(auth.ReportsRead) {
		if err := actor.Require(auth.ReportsReadOwn, filter.LocationID); err != nil {
			return err
		}
		if filter.OfficerID != "" && filter.OfficerID != actor.UserID {
			return fault.ErrForbidden
		}
		filter.OfficerID = actor.UserID
	} else if err := actor.Require(auth.ReportsRead, filter.LocationID); err != nil {
		return err
	}
	filter.Locations = actor.Scope()
	return nil
}

func validate(filter reports.Filter) (from, to time.Time, err error) {
	problems := fault.Fields{}
	from, fromErr := time.Parse(time.DateOnly, filter.From)
	to, toErr := time.Parse(time.DateOnly, filter.To)
	switch {
	case fromErr != nil:
		problems.Add("from", "Pilih tanggal awal.")
	case toErr != nil:
		problems.Add("to", "Pilih tanggal akhir.")
	case to.Before(from):
		problems.Add("to", "Tanggal akhir harus sama atau setelah tanggal awal.")
	case to.Sub(from) >= reports.MaxDays*24*time.Hour:
		problems.Add("to", "Rentang laporan maksimal 366 hari.")
	}
	if filter.Status != "" && !queues.Status(filter.Status).Valid() {
		problems.Add("status", "Status tidak dikenal.")
	}
	return from, to, problems.Err()
}

// Queues returns the interactive report.
func (s *Service) Queues(ctx context.Context, actor auth.Principal, filter reports.Filter) (reports.Report, error) {
	output := reports.Report{From: filter.From, To: filter.To}
	if err := authorize(actor, &filter); err != nil {
		return output, err
	}
	if _, _, err := validate(filter); err != nil {
		return output, err
	}
	var err error
	if output.Tickets, err = s.Repo.Tickets(ctx, filter); err != nil {
		return output, err
	}
	if output.Hours, err = s.Repo.Hours(ctx, filter); err != nil {
		return output, err
	}
	if output.Officers, err = s.Repo.Officers(ctx, filter); err != nil {
		return output, err
	}
	output.Archive = []reports.ArchiveRow{}
	if filter.OfficerID == "" && filter.Status == "" {
		output.Archive, err = s.Repo.Archive(ctx, filter)
	}
	return output, err
}

var header = []string{"tanggal", "lokasi", "layanan", "tiket_terbit", "daring", "di_tempat", "selesai", "dibatalkan", "pernah_dilewati", "tidak_hadir", "kedaluwarsa",
	"rata_rata_tunggu_detik", "median_tunggu_detik", "rata_rata_layanan_detik", "median_layanan_detik", "median_selisih_perkiraan_detik", "kapasitas", "kapasitas_terpakai", "utilisasi", "rasio_tidak_hadir"}

// Export prepares an audited CSV. The audit row is committed before any byte
// is released, so an unaudited export cannot exist.
func (s *Service) Export(ctx context.Context, actor auth.Principal, filter reports.Filter) (func(w io.Writer) error, error) {
	if err := actor.Require(auth.ReportsRead, filter.LocationID); err != nil {
		return nil, err
	}
	if err := authorize(actor, &filter); err != nil {
		return nil, err
	}
	from, to, err := validate(filter)
	if err != nil {
		return nil, err
	}
	tickets, err := s.Repo.Tickets(ctx, filter)
	if err != nil {
		return nil, err
	}
	after := map[string]any{"format": "CSV", "range_start": from, "range_end": to}
	if filter.LocationID != "" {
		after["location_id"] = filter.LocationID
	}
	if err := s.Audit.Record(ctx, auditapp.Entry{Action: audit.ActionReportExported, Actor: auditapp.User(actor.UserID), EntityID: ids.New(), LocationID: filter.LocationID,
		Reason: string(audit.ReasonApprovedOperationalReport), After: after}); err != nil {
		return nil, err
	}
	return func(w io.Writer) error { return writeCSV(w, tickets.Days) }, nil
}

// safeCell stops spreadsheet programs from evaluating a name as a formula.
func safeCell(value string) string {
	if value != "" && strings.ContainsRune("=+-@\t\r", rune(value[0])) {
		return "'" + value
	}
	return value
}

func writeCSV(w io.Writer, rows []reports.DayRow) error {
	// The byte order mark lets spreadsheet programs detect UTF-8.
	if _, err := io.WriteString(w, "\ufeff"); err != nil {
		return err
	}
	number := func(value *int) string {
		if value == nil {
			return ""
		}
		return strconv.Itoa(*value)
	}
	share := func(value *float64) string {
		if value == nil {
			return ""
		}
		return strconv.FormatFloat(*value, 'f', 3, 64)
	}
	output := csv.NewWriter(w)
	_ = output.Write(header)
	for _, row := range rows {
		_ = output.Write([]string{row.Date, safeCell(row.LocationName), safeCell(row.ServiceName), strconv.Itoa(row.Created), strconv.Itoa(row.Online), strconv.Itoa(row.WalkIn),
			strconv.Itoa(row.Completed), strconv.Itoa(row.Cancelled), strconv.Itoa(row.Skipped), strconv.Itoa(row.NoShow), strconv.Itoa(row.Expired),
			number(row.AverageWaitSeconds), number(row.MedianWaitSeconds), number(row.AverageServiceSeconds), number(row.MedianServiceSeconds), number(row.MedianEstimateErrorSeconds),
			strconv.Itoa(row.Capacity), strconv.Itoa(row.Consumed), share(row.Utilization), share(row.NoShowRate)})
	}
	output.Flush()
	return output.Error()
}
