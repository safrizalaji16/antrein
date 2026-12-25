// Package transport exposes counter administration and officer sessions.
package transport

import (
	"net/http"
	"time"

	auth "github.com/safrizalaji16/antrein/backend/internal/auth/domain"
	countersapp "github.com/safrizalaji16/antrein/backend/internal/counters/app"
	counters "github.com/safrizalaji16/antrein/backend/internal/counters/domain"
	"github.com/safrizalaji16/antrein/backend/internal/platform/fault"
	"github.com/safrizalaji16/antrein/backend/internal/platform/httpserver"
	"github.com/safrizalaji16/antrein/backend/internal/platform/ids"
)

type Handler struct{ Service *countersapp.Service }

func (h Handler) Register(router *httpserver.Router, holding func(auth.Permission) httpserver.Middleware) {
	router.Handle("GET /api/v1/admin/counters", h.list, holding(auth.CountersManage))
	router.Handle("POST /api/v1/admin/counters", h.create, holding(auth.CountersManage))
	router.Handle("PUT /api/v1/admin/counters/{id}", h.update, holding(auth.CountersManage))
	router.Handle("GET /api/v1/staff/counters", h.atLocation, holding(auth.CountersOperate))
	router.Handle("POST /api/v1/staff/counter-sessions", h.open, holding(auth.CountersOperate))
	router.Handle("POST /api/v1/staff/counter-sessions/{id}/close", h.close, holding(auth.CountersOperate))
}

// SessionView is shared with the staff workspace response.
type SessionView struct {
	ID            string    `json:"id"`
	CounterID     string    `json:"counterId"`
	CounterNumber int       `json:"counterNumber"`
	CounterName   string    `json:"counterName"`
	LocationID    string    `json:"locationId"`
	OfficerName   string    `json:"officerName"`
	ServiceID     *string   `json:"serviceId"`
	ServiceIDs    []string  `json:"serviceIds"`
	OpenedAt      time.Time `json:"openedAt"`
	Busy          bool      `json:"busy"`
}

func ViewSession(s counters.Session) SessionView {
	output := SessionView{ID: s.ID, CounterID: s.CounterID, CounterNumber: s.CounterNumber, CounterName: s.CounterName, LocationID: s.LocationID, OfficerName: s.OfficerName, ServiceIDs: s.ServiceIDs, OpenedAt: s.OpenedAt, Busy: s.Busy}
	if s.ServiceID != "" {
		output.ServiceID = &s.ServiceID
	}
	return output
}

type counterView struct {
	ID         string       `json:"id"`
	LocationID string       `json:"locationId"`
	Number     int          `json:"number"`
	Name       string       `json:"name"`
	Status     string       `json:"status"`
	ServiceIDs []string     `json:"serviceIds"`
	Session    *SessionView `json:"session"`
}

func view(c counters.Counter) counterView {
	output := counterView{ID: c.ID, LocationID: c.LocationID, Number: c.Number, Name: c.Name, Status: c.Status, ServiceIDs: c.ServiceIDs}
	if c.Session != nil {
		session := ViewSession(*c.Session)
		output.Session = &session
	}
	return output
}

func views(items []counters.Counter) []counterView {
	output := make([]counterView, len(items))
	for index, item := range items {
		output[index] = view(item)
	}
	return output
}

func (h Handler) list(w http.ResponseWriter, r *http.Request) error {
	locationID, err := httpserver.QueryID(r, "locationId")
	if err != nil {
		return err
	}
	items, err := h.Service.List(r.Context(), auth.PrincipalFrom(r.Context()), locationID)
	if err != nil {
		return err
	}
	return httpserver.Data(w, http.StatusOK, views(items))
}

func (h Handler) atLocation(w http.ResponseWriter, r *http.Request) error {
	locationID, err := httpserver.QueryID(r, "locationId")
	if err != nil {
		return err
	}
	if locationID == "" {
		return fault.InvalidField("locationId", "Pilih lokasi.")
	}
	items, err := h.Service.AtLocation(r.Context(), auth.PrincipalFrom(r.Context()), locationID)
	if err != nil {
		return err
	}
	return httpserver.Data(w, http.StatusOK, views(items))
}

type input struct {
	LocationID string   `json:"locationId"`
	Number     int      `json:"number"`
	Name       string   `json:"name"`
	Status     string   `json:"status"`
	ServiceIDs []string `json:"serviceIds"`
}

func (i input) counter() (counters.Counter, error) {
	for _, id := range i.ServiceIDs {
		if !ids.Valid(id) {
			return counters.Counter{}, fault.InvalidField("serviceIds", "Layanan tidak valid.")
		}
	}
	return counters.Counter{LocationID: i.LocationID, Number: i.Number, Name: i.Name, Status: i.Status, ServiceIDs: i.ServiceIDs}, nil
}

func (h Handler) create(w http.ResponseWriter, r *http.Request) error {
	var body input
	if err := httpserver.Decode(w, r, &body); err != nil {
		return err
	}
	if !ids.Valid(body.LocationID) {
		return fault.InvalidField("locationId", "Pilih lokasi.")
	}
	counter, err := body.counter()
	if err != nil {
		return err
	}
	if counter, err = h.Service.Create(r.Context(), auth.PrincipalFrom(r.Context()), counter); err != nil {
		return err
	}
	return httpserver.Data(w, http.StatusCreated, view(counter))
}

func (h Handler) update(w http.ResponseWriter, r *http.Request) error {
	id, err := httpserver.ID(r, "id")
	if err != nil {
		return err
	}
	var body input
	if err := httpserver.Decode(w, r, &body); err != nil {
		return err
	}
	counter, err := body.counter()
	if err != nil {
		return err
	}
	if counter, err = h.Service.Update(r.Context(), auth.PrincipalFrom(r.Context()), id, counter); err != nil {
		return err
	}
	return httpserver.Data(w, http.StatusOK, view(counter))
}

func (h Handler) open(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		CounterID string  `json:"counterId"`
		ServiceID *string `json:"serviceId"`
	}
	if err := httpserver.Decode(w, r, &body); err != nil {
		return err
	}
	serviceID := ""
	if body.ServiceID != nil {
		serviceID = *body.ServiceID
	}
	if !ids.Valid(body.CounterID) {
		return fault.InvalidField("counterId", "Pilih loket.")
	}
	if serviceID != "" && !ids.Valid(serviceID) {
		return fault.InvalidField("serviceId", "Layanan tidak valid.")
	}
	session, err := h.Service.Open(r.Context(), auth.PrincipalFrom(r.Context()), body.CounterID, serviceID)
	if err != nil {
		return err
	}
	return httpserver.Data(w, http.StatusCreated, ViewSession(session))
}

func (h Handler) close(w http.ResponseWriter, r *http.Request) error {
	id, err := httpserver.ID(r, "id")
	if err != nil {
		return err
	}
	if err := h.Service.Close(r.Context(), auth.PrincipalFrom(r.Context()), id); err != nil {
		return err
	}
	return httpserver.NoContent(w)
}
