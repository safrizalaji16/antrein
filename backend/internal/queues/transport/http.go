// Package transport maps queue use cases to HTTP. It never touches queue state.
package transport

import (
	"errors"
	"net/http"
	"strings"

	auth "github.com/safrizalaji16/antrein/backend/internal/auth/domain"
	"github.com/safrizalaji16/antrein/backend/internal/platform/fault"
	"github.com/safrizalaji16/antrein/backend/internal/platform/httpserver"
	"github.com/safrizalaji16/antrein/backend/internal/platform/ids"
	queuesapp "github.com/safrizalaji16/antrein/backend/internal/queues/app"
	queues "github.com/safrizalaji16/antrein/backend/internal/queues/domain"
	schedules "github.com/safrizalaji16/antrein/backend/internal/schedules/domain"
)

type Handler struct{ Service *queuesapp.Service }

func (h Handler) Register(router *httpserver.Router, internal httpserver.Middleware) {
	router.Handle("GET /api/v1/locations/{code}/services", h.catalog)
	router.Handle("GET /api/v1/services/{id}/availability", h.availability)
	router.Handle("GET /api/v1/displays/{code}", h.display)
	router.Handle("POST /api/v1/queues", h.book)
	router.Handle("GET /api/v1/queues/{publicId}", h.ticket)
	router.Handle("POST /api/v1/queues/{publicId}/check-in", h.checkIn)
	router.Handle("POST /api/v1/queues/{publicId}/cancel", h.cancelOwn)

	router.Handle("GET /api/v1/staff/workspace", h.workspace, internal)
	router.Handle("GET /api/v1/staff/operations", h.operations, internal)
	router.Handle("GET /api/v1/staff/locations/{id}/check-in-challenge", h.challenge, internal)
	router.Handle("GET /api/v1/staff/queues", h.list, internal)
	router.Handle("POST /api/v1/staff/queues", h.walkIn, internal)
	router.Handle("POST /api/v1/staff/queues/next", h.next, internal)
	router.Handle("GET /api/v1/staff/queues/{id}", h.detail, internal)
	router.Handle("POST /api/v1/staff/queues/{id}/check-in", h.act(func(a action) (any, error) {
		return h.Service.AssistCheckIn(a.r.Context(), a.actor, a.id, a.key, a.body.Reason)
	}), internal)
	router.Handle("POST /api/v1/staff/queues/{id}/recall", h.act(func(a action) (any, error) {
		return h.Service.Recall(a.r.Context(), a.actor, a.id, a.key)
	}), internal)
	router.Handle("POST /api/v1/staff/queues/{id}/serve", h.act(func(a action) (any, error) {
		return h.Service.Start(a.r.Context(), a.actor, a.id, a.key)
	}), internal)
	router.Handle("POST /api/v1/staff/queues/{id}/complete", h.act(func(a action) (any, error) {
		return h.Service.Complete(a.r.Context(), a.actor, a.id, a.key, a.body.InternalNote)
	}), internal)
	router.Handle("POST /api/v1/staff/queues/{id}/skip", h.act(func(a action) (any, error) {
		return h.Service.Skip(a.r.Context(), a.actor, a.id, a.key, a.body.Reason)
	}), internal)
	router.Handle("POST /api/v1/staff/queues/{id}/restore", h.act(func(a action) (any, error) {
		return h.Service.Restore(a.r.Context(), a.actor, a.id, a.key, a.body.Reason)
	}), internal)
	router.Handle("POST /api/v1/staff/queues/{id}/no-show", h.act(func(a action) (any, error) {
		return h.Service.NoShow(a.r.Context(), a.actor, a.id, a.key, a.body.Reason)
	}), internal)
	router.Handle("POST /api/v1/staff/queues/{id}/cancel", h.act(func(a action) (any, error) {
		return h.Service.Cancel(a.r.Context(), a.actor, a.id, a.key, a.body.Reason)
	}), internal)
	router.Handle("POST /api/v1/staff/queues/{id}/extend-deadline", h.act(func(a action) (any, error) {
		return h.Service.ExtendDeadline(a.r.Context(), a.actor, a.id, a.key, a.body.Reason, a.body.Minutes)
	}), internal)
	router.Handle("POST /api/v1/staff/queues/{id}/reassign", h.act(func(a action) (any, error) {
		if !ids.Valid(a.body.TargetSessionID) {
			return nil, fault.InvalidField("targetSessionId", "Pilih loket tujuan.")
		}
		return h.Service.Reassign(a.r.Context(), a.actor, a.id, a.key, a.body.Reason, a.body.TargetSessionID)
	}), internal)
	router.Handle("POST /api/v1/staff/queues/{id}/rotate-token", h.act(func(a action) (any, error) {
		return h.Service.RotateToken(a.r.Context(), a.actor, a.id, a.key, a.body.Reason)
	}), internal)
}

// action is one decoded staff command. Every body is a JSON object; each
// endpoint reads only its documented properties.
type action struct {
	r     *http.Request
	actor auth.Principal
	id    string
	key   string
	body  struct {
		Reason          string `json:"reason"`
		InternalNote    string `json:"internalNote"`
		Minutes         int    `json:"minutes"`
		TargetSessionID string `json:"targetSessionId"`
	}
}

func key(r *http.Request) string { return r.Header.Get("Idempotency-Key") }

func (h Handler) act(run func(action) (any, error)) httpserver.Handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		id, err := httpserver.ID(r, "id")
		if err != nil {
			return err
		}
		command := action{r: r, actor: auth.PrincipalFrom(r.Context()), id: id, key: key(r)}
		if err := httpserver.Decode(w, r, &command.body); err != nil {
			return err
		}
		result, err := run(command)
		if err != nil {
			return err
		}
		return httpserver.Data(w, http.StatusOK, result)
	}
}

func (h Handler) catalog(w http.ResponseWriter, r *http.Request) error {
	output, err := h.Service.Catalog(r.Context(), r.PathValue("code"))
	if err != nil {
		return err
	}
	return httpserver.Conditional(w, r, output)
}

func (h Handler) availability(w http.ResponseWriter, r *http.Request) error {
	id, err := httpserver.ID(r, "id")
	if err != nil {
		return err
	}
	output, err := h.Service.Availability(r.Context(), id)
	if err != nil {
		return err
	}
	return httpserver.Conditional(w, r, output)
}

func (h Handler) display(w http.ResponseWriter, r *http.Request) error {
	output, err := h.Service.Display(r.Context(), r.PathValue("code"))
	if err != nil {
		return err
	}
	return httpserver.Conditional(w, r, output)
}

func (h Handler) registration(w http.ResponseWriter, r *http.Request) (queuesapp.Registration, error) {
	var body queuesapp.Registration
	if err := httpserver.Decode(w, r, &body); err != nil {
		return body, err
	}
	if !ids.Valid(body.ServiceID) {
		return body, fault.InvalidField("serviceId", "Pilih layanan.")
	}
	return body, nil
}

func (h Handler) book(w http.ResponseWriter, r *http.Request) error {
	body, err := h.registration(w, r)
	if err != nil {
		return err
	}
	output, err := h.Service.Book(r.Context(), key(r), body)
	if err != nil {
		return err
	}
	return httpserver.Data(w, http.StatusCreated, output)
}

func (h Handler) walkIn(w http.ResponseWriter, r *http.Request) error {
	body, err := h.registration(w, r)
	if err != nil {
		return err
	}
	output, err := h.Service.RegisterWalkIn(r.Context(), auth.PrincipalFrom(r.Context()), key(r), body)
	if err != nil {
		return err
	}
	return httpserver.Data(w, http.StatusCreated, output)
}

func (h Handler) ticket(w http.ResponseWriter, r *http.Request) error {
	output, err := h.Service.Ticket(r.Context(), r.PathValue("publicId"))
	if err != nil {
		return err
	}
	return httpserver.Conditional(w, r, output)
}

func (h Handler) checkIn(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		Challenge string `json:"challenge"`
	}
	if err := httpserver.Decode(w, r, &body); err != nil {
		return err
	}
	output, err := h.Service.CheckInByQR(r.Context(), r.PathValue("publicId"), key(r), body.Challenge)
	if err != nil {
		return err
	}
	return httpserver.Data(w, http.StatusOK, output)
}

func (h Handler) cancelOwn(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		Confirm bool `json:"confirm"`
	}
	if err := httpserver.Decode(w, r, &body); err != nil {
		return err
	}
	if !body.Confirm {
		return fault.InvalidField("confirm", "Konfirmasi pembatalan terlebih dahulu.")
	}
	output, err := h.Service.CancelOwn(r.Context(), r.PathValue("publicId"), key(r))
	if err != nil {
		return err
	}
	return httpserver.Data(w, http.StatusOK, output)
}

func (h Handler) workspace(w http.ResponseWriter, r *http.Request) error {
	output, err := h.Service.Workspace(r.Context(), auth.PrincipalFrom(r.Context()))
	if err != nil {
		return err
	}
	return httpserver.Conditional(w, r, output)
}

func locationID(r *http.Request) (string, error) {
	id, err := httpserver.QueryID(r, "locationId")
	if err == nil && id == "" {
		err = fault.InvalidField("locationId", "Pilih lokasi.")
	}
	return id, err
}

func (h Handler) operations(w http.ResponseWriter, r *http.Request) error {
	id, err := locationID(r)
	if err != nil {
		return err
	}
	output, err := h.Service.Operations(r.Context(), auth.PrincipalFrom(r.Context()), id)
	if err != nil {
		return err
	}
	return httpserver.Conditional(w, r, output)
}

func (h Handler) challenge(w http.ResponseWriter, r *http.Request) error {
	id, err := httpserver.ID(r, "id")
	if err != nil {
		return err
	}
	output, err := h.Service.IssueChallenge(r.Context(), auth.PrincipalFrom(r.Context()), id)
	if err != nil {
		return err
	}
	return httpserver.Data(w, http.StatusOK, output)
}

func (h Handler) next(w http.ResponseWriter, r *http.Request) error {
	output, err := h.Service.CallNext(r.Context(), auth.PrincipalFrom(r.Context()), key(r))
	if errors.Is(err, queuesapp.ErrQueueEmpty) {
		return httpserver.NoContent(w)
	}
	if err != nil {
		return err
	}
	return httpserver.Data(w, http.StatusOK, output)
}

func (h Handler) detail(w http.ResponseWriter, r *http.Request) error {
	id, err := httpserver.ID(r, "id")
	if err != nil {
		return err
	}
	output, err := h.Service.Detail(r.Context(), auth.PrincipalFrom(r.Context()), id)
	if err != nil {
		return err
	}
	return httpserver.Data(w, http.StatusOK, output)
}

func (h Handler) list(w http.ResponseWriter, r *http.Request) error {
	query := r.URL.Query()
	search := queuesapp.Search{Date: query.Get("date"), Query: query.Get("q")}
	var err error
	if search.LocationID, err = locationID(r); err != nil {
		return err
	}
	if search.ServiceID, err = httpserver.QueryID(r, "serviceId"); err != nil {
		return err
	}
	if search.Date != "" && !schedules.ValidDate(search.Date) {
		return fault.InvalidField("date", "Tanggal tidak valid.")
	}
	if len(search.Query) > 100 {
		return fault.InvalidField("q", "Kata kunci terlalu panjang.")
	}
	if raw := query.Get("status"); raw != "" {
		for value := range strings.SplitSeq(raw, ",") {
			status := queues.Status(value)
			if !status.Valid() {
				return fault.InvalidField("status", "Status tidak dikenal.")
			}
			search.Statuses = append(search.Statuses, status)
		}
	}
	if search.Limit, err = httpserver.PageSize(r, 50, 100); err != nil {
		return err
	}
	if search.AfterTime, search.AfterID, err = httpserver.Cursor(r); err != nil {
		return err
	}
	items, more, err := h.Service.List(r.Context(), auth.PrincipalFrom(r.Context()), search)
	if err != nil {
		return err
	}
	next := ""
	if more {
		last := items[len(items)-1]
		next = httpserver.EncodeCursor(last.BookedAt, last.ID)
	}
	return httpserver.Page(w, items, next)
}
