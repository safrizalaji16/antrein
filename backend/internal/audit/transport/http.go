// Package transport exposes the scoped audit viewer API.
package transport

import (
	"net/http"
	"time"

	auditapp "github.com/safrizalaji16/antrein/backend/internal/audit/app"
	audit "github.com/safrizalaji16/antrein/backend/internal/audit/domain"
	auth "github.com/safrizalaji16/antrein/backend/internal/auth/domain"
	"github.com/safrizalaji16/antrein/backend/internal/platform/httpserver"
)

type Handler struct{ Service *auditapp.Service }

func (h Handler) Register(router *httpserver.Router, internal httpserver.Middleware) {
	router.Handle("GET /api/v1/audit-logs", h.search, internal)
}

type record struct {
	ID          string         `json:"id"`
	Action      string         `json:"action"`
	EntityType  string         `json:"entityType"`
	EntityID    string         `json:"entityId"`
	ActorType   string         `json:"actorType"`
	ActorID     string         `json:"actorId,omitempty"`
	ActorName   string         `json:"actorName,omitempty"`
	SystemActor string         `json:"systemActor,omitempty"`
	LocationID  string         `json:"locationId,omitempty"`
	Reason      string         `json:"reason,omitempty"`
	Before      map[string]any `json:"before"`
	After       map[string]any `json:"after"`
	RequestID   string         `json:"requestId"`
	IPAddress   string         `json:"ipAddress,omitempty"`
	OccurredAt  time.Time      `json:"occurredAt"`
}

func (h Handler) search(w http.ResponseWriter, r *http.Request) error {
	query := r.URL.Query()
	filter := audit.Filter{Action: query.Get("action"), EntityType: query.Get("entityType")}
	var err error
	if filter.LocationID, err = httpserver.QueryID(r, "locationId"); err != nil {
		return err
	}
	if filter.ActorID, err = httpserver.QueryID(r, "actorId"); err != nil {
		return err
	}
	if filter.From, err = httpserver.QueryTime(r, "from"); err != nil {
		return err
	}
	if filter.To, err = httpserver.QueryTime(r, "to"); err != nil {
		return err
	}
	if filter.BeforeTime, filter.BeforeID, err = httpserver.Cursor(r); err != nil {
		return err
	}
	size, err := httpserver.PageSize(r, 25, 100)
	if err != nil {
		return err
	}
	filter.Limit = size + 1
	records, err := h.Service.Search(r.Context(), auth.PrincipalFrom(r.Context()), filter)
	if err != nil {
		return err
	}
	next := ""
	if len(records) > size {
		records = records[:size]
		last := records[size-1]
		next = httpserver.EncodeCursor(last.OccurredAt, last.ID)
	}
	output := make([]record, len(records))
	for index, item := range records {
		output[index] = record{
			ID: item.ID, Action: string(item.Action), EntityType: string(item.Entity), EntityID: item.EntityID, ActorType: string(item.ActorType),
			ActorID: item.ActorID, ActorName: item.ActorName, SystemActor: item.SystemActor, LocationID: item.LocationID, Reason: item.Reason,
			Before: item.Before, After: item.After, RequestID: item.RequestID, IPAddress: item.IPAddress, OccurredAt: item.OccurredAt,
		}
	}
	return httpserver.Page(w, output, next)
}
