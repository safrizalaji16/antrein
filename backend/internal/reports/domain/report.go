// Package reports defines read-only operational measures. No report contains
// customer identity or ticket capabilities.
package reports

import (
	"context"
	"math"
)

// Filter selects tickets by local service date.
type Filter struct {
	From       string
	To         string
	Locations  []string // nil means every location
	LocationID string
	ServiceID  string
	OfficerID  string
	Status     string
}

// MaxDays bounds one report request.
const MaxDays = 366

// Measures are the shared totals of any grouping.
type Measures struct {
	Created   int `json:"created"`
	Online    int `json:"online"`
	WalkIn    int `json:"walkIn"`
	Completed int `json:"completed"`
	Cancelled int `json:"cancelled"`
	Skipped   int `json:"skipped"`
	NoShow    int `json:"noShow"`
	Expired   int `json:"expired"`

	// Waiting is check-in to service start; service is start to completion.
	AverageWaitSeconds    *int `json:"averageWaitSeconds"`
	MedianWaitSeconds     *int `json:"medianWaitSeconds"`
	AverageServiceSeconds *int `json:"averageServiceSeconds"`
	MedianServiceSeconds  *int `json:"medianServiceSeconds"`
	// The estimate error is the distance, early or late, between the call time
	// estimated at check-in and the first call.
	MedianEstimateErrorSeconds *int `json:"medianEstimateErrorSeconds"`

	Capacity    int      `json:"capacity"`
	Consumed    int      `json:"consumed"`
	Utilization *float64 `json:"utilization"`
	NoShowRate  *float64 `json:"noShowRate"`
}

// Finish derives rates. The no-show rate uses settled tickets only, so tickets
// that are still waiting do not make it look better than it is.
func (m *Measures) Finish() {
	if m.Capacity > 0 {
		m.Utilization = ratio(m.Consumed, m.Capacity)
	}
	if settled := m.Completed + m.NoShow; settled > 0 {
		m.NoShowRate = ratio(m.NoShow, settled)
	}
}

func ratio(part, whole int) *float64 {
	value := math.Round(float64(part)/float64(whole)*1000) / 1000
	return &value
}

// DayRow groups by date and service.
type DayRow struct {
	Date         string `json:"date"`
	LocationName string `json:"locationName"`
	ServiceID    string `json:"serviceId"`
	ServiceName  string `json:"serviceName"`
	Measures
}

// GroupRow is a labelled total.
type GroupRow struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Measures
}

// HourRow counts registrations and arrivals per local hour.
type HourRow struct {
	Hour       int `json:"hour"`
	Registered int `json:"registered"`
	Arrived    int `json:"arrived"`
}

// OfficerRow is counter productivity.
type OfficerRow struct {
	OfficerID             string `json:"officerId"`
	OfficerName           string `json:"officerName"`
	CounterNumber         int    `json:"counterNumber"`
	LocationName          string `json:"locationName"`
	Calls                 int    `json:"calls"`
	Completed             int    `json:"completed"`
	AverageServiceSeconds *int   `json:"averageServiceSeconds"`
	MedianServiceSeconds  *int   `json:"medianServiceSeconds"`
}

// ArchiveRow is a de-identified total kept after ticket deletion. A nil count
// was suppressed because it was below ten.
type ArchiveRow struct {
	Date                  string `json:"date"`
	LocationName          string `json:"locationName"`
	ServiceName           string `json:"serviceName"`
	Created               *int   `json:"created"`
	Completed             *int   `json:"completed"`
	Cancelled             *int   `json:"cancelled"`
	NoShow                *int   `json:"noShow"`
	Online                *int   `json:"online"`
	WalkIn                *int   `json:"walkIn"`
	AverageWaitMinutes    *int   `json:"averageWaitMinutes"`
	AverageServiceMinutes *int   `json:"averageServiceMinutes"`
}

// Tickets holds every grouping of the ticket measures.
type Tickets struct {
	Summary   Measures   `json:"summary"`
	Days      []DayRow   `json:"days"`
	Services  []GroupRow `json:"services"`
	Locations []GroupRow `json:"locations"`
}

// Report is the complete response.
type Report struct {
	From string `json:"from"`
	To   string `json:"to"`
	Tickets
	Hours    []HourRow    `json:"hours"`
	Officers []OfficerRow `json:"officers"`
	Archive  []ArchiveRow `json:"archive"`
}

// Repository runs bounded read-only queries.
type Repository interface {
	Tickets(ctx context.Context, filter Filter) (Tickets, error)
	Hours(ctx context.Context, filter Filter) ([]HourRow, error)
	Officers(ctx context.Context, filter Filter) ([]OfficerRow, error)
	Archive(ctx context.Context, filter Filter) ([]ArchiveRow, error)
}
