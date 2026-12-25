// Package transport exposes public and administrative location endpoints.
package transport

import (
	"net/http"

	auth "github.com/safrizalaji16/antrein/backend/internal/auth/domain"
	locationsapp "github.com/safrizalaji16/antrein/backend/internal/locations/app"
	locations "github.com/safrizalaji16/antrein/backend/internal/locations/domain"
	"github.com/safrizalaji16/antrein/backend/internal/platform/httpserver"
)

type Handler struct{ Service *locationsapp.Service }

func (h Handler) Register(router *httpserver.Router, internal httpserver.Middleware) {
	router.Handle("GET /api/v1/locations", h.public)
	router.Handle("GET /api/v1/staff/locations", h.assigned, internal)
	router.Handle("GET /api/v1/admin/locations", h.list, internal)
	router.Handle("POST /api/v1/admin/locations", h.create, internal)
	router.Handle("PUT /api/v1/admin/locations/{id}", h.update, internal)
}

type publicView struct {
	Code                string `json:"code"`
	Name                string `json:"name"`
	Address             string `json:"address"`
	Timezone            string `json:"timezone"`
	Contact             string `json:"contact"`
	ArrivalInstructions string `json:"arrivalInstructions"`
}

type internalView struct {
	ID string `json:"id"`
	publicView
	AllowMultiServiceTickets bool   `json:"allowMultiServiceTickets"`
	DisplayRecentLimit       int    `json:"displayRecentLimit"`
	Status                   string `json:"status"`
}

func public(l locations.Location) publicView {
	return publicView{Code: l.Code, Name: l.Name, Address: l.Address, Timezone: l.Timezone, Contact: l.Contact, ArrivalInstructions: l.ArrivalInstructions}
}

func internalLocation(l locations.Location) internalView {
	return internalView{ID: l.ID, publicView: public(l), AllowMultiServiceTickets: l.AllowMultiService, DisplayRecentLimit: l.DisplayRecentLimit, Status: l.Status}
}

func each[In, Out any](items []In, convert func(In) Out) []Out {
	output := make([]Out, len(items))
	for index, item := range items {
		output[index] = convert(item)
	}
	return output
}

func (h Handler) public(w http.ResponseWriter, r *http.Request) error {
	items, err := h.Service.Public(r.Context())
	if err != nil {
		return err
	}
	return httpserver.Conditional(w, r, each(items, public))
}

func (h Handler) assigned(w http.ResponseWriter, r *http.Request) error {
	items, err := h.Service.Assigned(r.Context(), auth.PrincipalFrom(r.Context()))
	if err != nil {
		return err
	}
	return httpserver.Data(w, http.StatusOK, each(items, internalLocation))
}

func (h Handler) list(w http.ResponseWriter, r *http.Request) error {
	items, err := h.Service.List(r.Context(), auth.PrincipalFrom(r.Context()))
	if err != nil {
		return err
	}
	return httpserver.Data(w, http.StatusOK, each(items, internalLocation))
}

type input struct {
	Code                     string `json:"code"`
	Name                     string `json:"name"`
	Address                  string `json:"address"`
	Timezone                 string `json:"timezone"`
	Contact                  string `json:"contact"`
	ArrivalInstructions      string `json:"arrivalInstructions"`
	AllowMultiServiceTickets bool   `json:"allowMultiServiceTickets"`
	DisplayRecentLimit       int    `json:"displayRecentLimit"`
	Status                   string `json:"status"`
}

func (i input) location() locations.Location {
	return locations.Location{Code: i.Code, Name: i.Name, Address: i.Address, Timezone: i.Timezone, Contact: i.Contact, ArrivalInstructions: i.ArrivalInstructions,
		AllowMultiService: i.AllowMultiServiceTickets, DisplayRecentLimit: i.DisplayRecentLimit, Status: i.Status}
}

func (h Handler) create(w http.ResponseWriter, r *http.Request) error {
	var body input
	if err := httpserver.Decode(w, r, &body); err != nil {
		return err
	}
	location, err := h.Service.Create(r.Context(), auth.PrincipalFrom(r.Context()), body.location())
	if err != nil {
		return err
	}
	return httpserver.Data(w, http.StatusCreated, internalLocation(location))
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
	location, err := h.Service.Update(r.Context(), auth.PrincipalFrom(r.Context()), id, body.location())
	if err != nil {
		return err
	}
	return httpserver.Data(w, http.StatusOK, internalLocation(location))
}
