// Package transport exposes operational reports.
package transport

import (
	"fmt"
	"net/http"

	auth "github.com/safrizalaji16/antrein/backend/internal/auth/domain"
	"github.com/safrizalaji16/antrein/backend/internal/platform/httpserver"
	reportsapp "github.com/safrizalaji16/antrein/backend/internal/reports/app"
	reports "github.com/safrizalaji16/antrein/backend/internal/reports/domain"
)

type Handler struct{ Service *reportsapp.Service }

func (h Handler) Register(router *httpserver.Router, internal httpserver.Middleware) {
	router.Handle("GET /api/v1/reports/queues", h.queues, internal)
	router.Handle("GET /api/v1/reports/queues.csv", h.export, internal)
}

func filter(r *http.Request) (reports.Filter, error) {
	query := r.URL.Query()
	output := reports.Filter{From: query.Get("from"), To: query.Get("to"), Status: query.Get("status")}
	for name, target := range map[string]*string{"locationId": &output.LocationID, "serviceId": &output.ServiceID, "officerId": &output.OfficerID} {
		value, err := httpserver.QueryID(r, name)
		if err != nil {
			return output, err
		}
		*target = value
	}
	return output, nil
}

func (h Handler) queues(w http.ResponseWriter, r *http.Request) error {
	input, err := filter(r)
	if err != nil {
		return err
	}
	output, err := h.Service.Queues(r.Context(), auth.PrincipalFrom(r.Context()), input)
	if err != nil {
		return err
	}
	return httpserver.Data(w, http.StatusOK, output)
}

func (h Handler) export(w http.ResponseWriter, r *http.Request) error {
	input, err := filter(r)
	if err != nil {
		return err
	}
	write, err := h.Service.Export(r.Context(), auth.PrincipalFrom(r.Context()), input)
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="antrein-laporan-%s-%s.csv"`, input.From, input.To))
	w.WriteHeader(http.StatusOK)
	return write(w)
}
