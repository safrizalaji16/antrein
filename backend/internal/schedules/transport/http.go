// Package transport exposes schedule and date-exception administration.
package transport

import (
	"net/http"

	auth "github.com/safrizalaji16/antrein/backend/internal/auth/domain"
	"github.com/safrizalaji16/antrein/backend/internal/platform/fault"
	"github.com/safrizalaji16/antrein/backend/internal/platform/httpserver"
	"github.com/safrizalaji16/antrein/backend/internal/platform/ids"
	schedulesapp "github.com/safrizalaji16/antrein/backend/internal/schedules/app"
	schedules "github.com/safrizalaji16/antrein/backend/internal/schedules/domain"
)

type Handler struct{ Service *schedulesapp.Service }

func (h Handler) Register(router *httpserver.Router, holding func(auth.Permission) httpserver.Middleware) {
	router.Handle("GET /api/v1/admin/services/{id}/schedule", h.weekly, holding(auth.SchedulesOverride))
	router.Handle("PUT /api/v1/admin/services/{id}/schedule", h.replace, holding(auth.SchedulesManage))
	router.Handle("GET /api/v1/admin/holidays", h.exceptions, holding(auth.SchedulesOverride))
	router.Handle("POST /api/v1/admin/holidays", h.create, holding(auth.SchedulesOverride))
	router.Handle("DELETE /api/v1/admin/holidays/{id}", h.remove, holding(auth.SchedulesOverride))
}

type weeklyView struct {
	Weekday   int    `json:"weekday"`
	StartTime string `json:"startTime"`
	EndTime   string `json:"endTime"`
	Capacity  *int   `json:"capacity"`
}

func (h Handler) weekly(w http.ResponseWriter, r *http.Request) error {
	id, err := httpserver.ID(r, "id")
	if err != nil {
		return err
	}
	return h.writeWeekly(w, r, id)
}

func (h Handler) writeWeekly(w http.ResponseWriter, r *http.Request, id string) error {
	items, err := h.Service.Weekly(r.Context(), auth.PrincipalFrom(r.Context()), id)
	if err != nil {
		return err
	}
	days := make([]weeklyView, len(items))
	for index, item := range items {
		days[index] = weeklyView{Weekday: item.Weekday, StartTime: item.Start.String(), EndTime: item.End.String(), Capacity: item.Capacity}
	}
	return httpserver.Data(w, http.StatusOK, map[string]any{"days": days})
}

func (h Handler) replace(w http.ResponseWriter, r *http.Request) error {
	id, err := httpserver.ID(r, "id")
	if err != nil {
		return err
	}
	var body struct {
		Days []weeklyView `json:"days"`
	}
	if err := httpserver.Decode(w, r, &body); err != nil {
		return err
	}
	weekly := make([]schedules.Weekly, len(body.Days))
	for index, day := range body.Days {
		start, startOK := schedules.ParseClock(day.StartTime)
		end, endOK := schedules.ParseClock(day.EndTime)
		if !startOK || !endOK {
			return fault.InvalidField("days", "Gunakan format jam 24 jam, misalnya 08:00.")
		}
		weekly[index] = schedules.Weekly{Weekday: day.Weekday, Start: start, End: end, Capacity: day.Capacity}
	}
	if err := h.Service.ReplaceWeekly(r.Context(), auth.PrincipalFrom(r.Context()), id, weekly); err != nil {
		return err
	}
	return h.writeWeekly(w, r, id)
}

type exceptionView struct {
	ID             string  `json:"id"`
	LocationID     string  `json:"locationId"`
	ServiceID      *string `json:"serviceId"`
	ServiceName    *string `json:"serviceName"`
	Date           string  `json:"date"`
	Kind           string  `json:"kind"`
	StartTime      *string `json:"startTime"`
	EndTime        *string `json:"endTime"`
	Capacity       *int    `json:"capacity"`
	PublicNote     string  `json:"publicNote"`
	CreatedByAdmin bool    `json:"createdByAdmin"`
}

func optional(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func view(item schedules.Exception) exceptionView {
	output := exceptionView{ID: item.ID, LocationID: item.LocationID, ServiceID: optional(item.ServiceID), ServiceName: optional(item.ServiceName), Date: item.Date,
		Kind: string(item.Kind), Capacity: item.Capacity, PublicNote: item.Note, CreatedByAdmin: item.CreatedByAdmin}
	if item.Start != nil && item.End != nil {
		output.StartTime, output.EndTime = optional(item.Start.String()), optional(item.End.String())
	}
	return output
}

func (h Handler) exceptions(w http.ResponseWriter, r *http.Request) error {
	locationID, err := httpserver.QueryID(r, "locationId")
	if err != nil {
		return err
	}
	if locationID == "" {
		return fault.InvalidField("locationId", "Pilih lokasi.")
	}
	items, err := h.Service.Exceptions(r.Context(), auth.PrincipalFrom(r.Context()), locationID)
	if err != nil {
		return err
	}
	output := make([]exceptionView, len(items))
	for index, item := range items {
		output[index] = view(item)
	}
	return httpserver.Data(w, http.StatusOK, output)
}

func (h Handler) create(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		LocationID string  `json:"locationId"`
		ServiceID  *string `json:"serviceId"`
		Date       string  `json:"date"`
		Kind       string  `json:"kind"`
		StartTime  *string `json:"startTime"`
		EndTime    *string `json:"endTime"`
		Capacity   *int    `json:"capacity"`
		PublicNote string  `json:"publicNote"`
		Reason     string  `json:"reason"`
	}
	if err := httpserver.Decode(w, r, &body); err != nil {
		return err
	}
	item := schedules.Exception{LocationID: body.LocationID, Date: body.Date, Kind: schedules.Kind(body.Kind), Capacity: body.Capacity, Note: body.PublicNote}
	problems := fault.Fields{}
	if !ids.Valid(item.LocationID) {
		problems.Add("locationId", "Pilih lokasi.")
	}
	if body.ServiceID != nil {
		if item.ServiceID = *body.ServiceID; !ids.Valid(item.ServiceID) {
			problems.Add("serviceId", "Layanan tidak valid.")
		}
	}
	clock := func(field string, value *string) *schedules.Clock {
		if value == nil {
			return nil
		}
		parsed, ok := schedules.ParseClock(*value)
		if !ok {
			problems.Add(field, "Gunakan format jam 24 jam, misalnya 08:00.")
			return nil
		}
		return &parsed
	}
	item.Start, item.End = clock("startTime", body.StartTime), clock("endTime", body.EndTime)
	if err := problems.Err(); err != nil {
		return err
	}
	created, affected, err := h.Service.CreateException(r.Context(), auth.PrincipalFrom(r.Context()), item, body.Reason)
	if err != nil {
		return err
	}
	return httpserver.Data(w, http.StatusCreated, struct {
		exceptionView
		AffectedTickets int `json:"affectedTickets"`
	}{view(created), affected})
}

func (h Handler) remove(w http.ResponseWriter, r *http.Request) error {
	id, err := httpserver.ID(r, "id")
	if err != nil {
		return err
	}
	if err := h.Service.DeleteException(r.Context(), auth.PrincipalFrom(r.Context()), id); err != nil {
		return err
	}
	return httpserver.NoContent(w)
}
