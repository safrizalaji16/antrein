// Package transport exposes service administration.
package transport

import (
	"net/http"

	auth "github.com/safrizalaji16/antrein/backend/internal/auth/domain"
	"github.com/safrizalaji16/antrein/backend/internal/platform/fault"
	"github.com/safrizalaji16/antrein/backend/internal/platform/httpserver"
	"github.com/safrizalaji16/antrein/backend/internal/platform/ids"
	servicesapp "github.com/safrizalaji16/antrein/backend/internal/services/app"
	services "github.com/safrizalaji16/antrein/backend/internal/services/domain"
)

type Handler struct{ Service *servicesapp.Service }

func (h Handler) Register(router *httpserver.Router, holding func(auth.Permission) httpserver.Middleware) {
	router.Handle("GET /api/v1/admin/services", h.list, holding(auth.ServicesManage))
	router.Handle("POST /api/v1/admin/services", h.create, holding(auth.ServicesManage))
	router.Handle("PUT /api/v1/admin/services/{id}", h.update, holding(auth.ServicesManage))
}

type input struct {
	LocationID                string           `json:"locationId"`
	Code                      string           `json:"code"`
	Prefix                    string           `json:"prefix"`
	Name                      string           `json:"name"`
	Description               string           `json:"description"`
	Requirements              string           `json:"requirements"`
	ExpectedDurationMinutes   int              `json:"expectedDurationMinutes"`
	DailyCapacity             int              `json:"dailyCapacity"`
	BookingHorizonDays        int              `json:"bookingHorizonDays"`
	RegistrationCutoffMinutes int              `json:"registrationCutoffMinutes"`
	CheckInOpensBeforeMinutes int              `json:"checkInOpensBeforeMinutes"`
	ArrivalToleranceMinutes   int              `json:"arrivalToleranceMinutes"`
	Fields                    []services.Field `json:"fields"`
	Status                    string           `json:"status"`
}

type serviceView struct {
	ID string `json:"id"`
	input
	ActiveTickets int `json:"activeTickets"`
}

func view(s services.Service) serviceView {
	if s.Fields == nil {
		s.Fields = []services.Field{}
	}
	return serviceView{ID: s.ID, ActiveTickets: s.ActiveTickets, input: input{LocationID: s.LocationID, Code: s.Code, Prefix: s.Prefix, Name: s.Name, Description: s.Description,
		Requirements: s.Requirements, ExpectedDurationMinutes: s.DurationMinutes, DailyCapacity: s.Capacity, BookingHorizonDays: s.HorizonDays, RegistrationCutoffMinutes: s.CutoffMinutes,
		CheckInOpensBeforeMinutes: s.OpensBeforeMinutes, ArrivalToleranceMinutes: s.ToleranceMinutes, Fields: s.Fields, Status: s.Status}}
}

func (i input) service() services.Service {
	return services.Service{LocationID: i.LocationID, Code: i.Code, Prefix: i.Prefix, Name: i.Name, Description: i.Description, Requirements: i.Requirements,
		DurationMinutes: i.ExpectedDurationMinutes, Capacity: i.DailyCapacity, HorizonDays: i.BookingHorizonDays, CutoffMinutes: i.RegistrationCutoffMinutes,
		OpensBeforeMinutes: i.CheckInOpensBeforeMinutes, ToleranceMinutes: i.ArrivalToleranceMinutes, Fields: i.Fields, Status: i.Status}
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
	output := make([]serviceView, len(items))
	for index, item := range items {
		output[index] = view(item)
	}
	return httpserver.Data(w, http.StatusOK, output)
}

func (h Handler) create(w http.ResponseWriter, r *http.Request) error {
	var body input
	if err := httpserver.Decode(w, r, &body); err != nil {
		return err
	}
	if !ids.Valid(body.LocationID) {
		return fault.InvalidField("locationId", "Pilih lokasi.")
	}
	service, err := h.Service.Create(r.Context(), auth.PrincipalFrom(r.Context()), body.service())
	if err != nil {
		return err
	}
	return httpserver.Data(w, http.StatusCreated, view(service))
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
	service, err := h.Service.Update(r.Context(), auth.PrincipalFrom(r.Context()), id, body.service())
	if err != nil {
		return err
	}
	return httpserver.Data(w, http.StatusOK, view(service))
}
