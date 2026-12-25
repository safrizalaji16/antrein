// Package transport exposes the customer's notification preference.
package transport

import (
	"net/http"

	notificationsapp "github.com/safrizalaji16/antrein/backend/internal/notifications/app"
	"github.com/safrizalaji16/antrein/backend/internal/platform/httpserver"
)

type Handler struct{ Service *notificationsapp.Service }

func (h Handler) Register(router *httpserver.Router) {
	router.Handle("PUT /api/v1/queues/{publicId}/notification-preference", h.preference)
	router.Handle("POST /api/v1/queues/{publicId}/notifications/{id}/ack", h.acknowledge)
}

func (h Handler) preference(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		BrowserEnabled bool `json:"browserEnabled"`
	}
	if err := httpserver.Decode(w, r, &body); err != nil {
		return err
	}
	if err := h.Service.SetPreference(r.Context(), r.PathValue("publicId"), body.BrowserEnabled); err != nil {
		return err
	}
	return httpserver.NoContent(w)
}

func (h Handler) acknowledge(w http.ResponseWriter, r *http.Request) error {
	id, err := httpserver.ID(r, "id")
	if err != nil {
		return err
	}
	var body struct {
		Outcome string `json:"outcome"`
	}
	if err := httpserver.Decode(w, r, &body); err != nil {
		return err
	}
	if err := h.Service.Acknowledge(r.Context(), r.PathValue("publicId"), id, body.Outcome); err != nil {
		return err
	}
	return httpserver.NoContent(w)
}
