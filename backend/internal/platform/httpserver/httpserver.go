// Package httpserver holds the shared HTTP contract: routing, request context,
// strict decoding, the response/error envelopes, and server lifecycle.
package httpserver

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"mime"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"github.com/safrizalaji16/antrein/backend/internal/platform/fault"
	"github.com/safrizalaji16/antrein/backend/internal/platform/ids"
	"github.com/safrizalaji16/antrein/backend/internal/platform/metrics"
	"github.com/safrizalaji16/antrein/backend/internal/platform/reqctx"
)

const maxBodyBytes = 64 << 10

// Handler returns errors instead of writing them, so every failure uses one
// envelope and is logged exactly once.
type Handler func(w http.ResponseWriter, r *http.Request) error

// Middleware decorates a Handler.
type Middleware func(Handler) Handler

// Router registers method-aware routes and records them for contract tests.
type Router struct {
	mux     *http.ServeMux
	logger  *slog.Logger
	metrics *metrics.Registry
	origin  string
	proxies []netip.Prefix
	routes  []string
}

func NewRouter(logger *slog.Logger, registry *metrics.Registry, publicURL *url.URL, proxies []netip.Prefix) *Router {
	return &Router{mux: http.NewServeMux(), logger: logger, metrics: registry, origin: publicURL.String(), proxies: proxies}
}

// Handle registers a route. Middleware runs in the order given.
func (rt *Router) Handle(pattern string, handler Handler, middleware ...Middleware) {
	for index := len(middleware) - 1; index >= 0; index-- {
		handler = middleware[index](handler)
	}
	rt.routes = append(rt.routes, pattern)
	rt.mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
		if err := handler(w, r); err != nil {
			rt.writeError(w, r, err)
		}
	})
}

// Routes lists registered patterns for the OpenAPI conformance test.
func (rt *Router) Routes() []string { return append([]string(nil), rt.routes...) }

type recorder struct {
	http.ResponseWriter
	status int
	cause  error
}

func (w *recorder) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *recorder) Write(body []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(body)
}

// Unwrap lets http.ResponseController reach the connection for SSE.
func (w *recorder) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func (rt *Router) ServeHTTP(writer http.ResponseWriter, r *http.Request) {
	started := time.Now()
	requestID := r.Header.Get("X-Request-ID")
	if !ids.Valid(requestID) {
		requestID = ids.New()
	}
	w := &recorder{ResponseWriter: writer}
	r = r.WithContext(reqctx.With(r.Context(), reqctx.Meta{
		RequestID: requestID,
		IP:        rt.clientIP(r),
		UserAgent: truncate(r.UserAgent(), 200),
	}))
	header := w.Header()
	header.Set("X-Request-ID", requestID)
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("Referrer-Policy", "no-referrer")
	header.Set("X-Frame-Options", "DENY")
	header.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
	header.Set("Cache-Control", "no-store")

	defer func() {
		if recovered := recover(); recovered != nil {
			if recovered == http.ErrAbortHandler { //nolint:errorlint // sentinel panic value
				panic(recovered)
			}
			rt.logger.ErrorContext(r.Context(), "panic", "requestId", requestID, "panic", fmt.Sprint(recovered), "stack", string(debug.Stack()))
			if w.status == 0 {
				rt.writeError(w, r, errors.New("panic"))
			}
		}
		rt.observe(r, w, requestID, time.Since(started))
	}()

	if crossOrigin(r, rt.origin) {
		rt.writeError(w, r, fault.New(fault.KindForbidden, "CROSS_ORIGIN_REJECTED", "Permintaan lintas situs ditolak."))
		return
	}
	if _, pattern := rt.mux.Handler(r); pattern == "" {
		rt.writeError(w, r, fault.ErrNotFound)
		return
	}
	rt.mux.ServeHTTP(w, r)
}

// crossOrigin rejects foreign browser requests for mutations and event streams.
// The API is same-origin only (ADR-0003), so no CORS header is ever emitted.
func crossOrigin(r *http.Request, origin string) bool {
	mutation := r.Method != http.MethodGet && r.Method != http.MethodHead
	stream := strings.Contains(r.Header.Get("Accept"), "text/event-stream")
	if !mutation && !stream {
		return false
	}
	if value := r.Header.Get("Origin"); value != "" && value != origin {
		return true
	}
	site := r.Header.Get("Sec-Fetch-Site")
	return site == "cross-site" || site == "same-site"
}

func (rt *Router) observe(r *http.Request, w *recorder, requestID string, elapsed time.Duration) {
	route := r.Pattern
	if route == "" {
		route = "unmatched"
	}
	status := strconv.Itoa(w.status)
	rt.metrics.Inc("antrein_http_requests_total", "route", route, "status", status)
	if !strings.HasPrefix(w.Header().Get("Content-Type"), "text/event-stream") {
		rt.metrics.Observe("antrein_http_request_seconds", elapsed, "route", route)
	}
	if route == "GET /healthz" || route == "GET /readyz" {
		return
	}
	// The route template is logged, never the path: ticket capabilities live there.
	attributes := []any{"requestId", requestID, "route", route, "status", w.status, "durationMs", elapsed.Milliseconds()}
	if w.status >= 500 {
		rt.logger.ErrorContext(r.Context(), "request failed", append(attributes, "error", fmt.Sprint(w.cause))...)
		return
	}
	rt.logger.InfoContext(r.Context(), "request", attributes...)
}

func (rt *Router) clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return ""
	}
	peer, err := netip.ParseAddr(host)
	if err != nil {
		return ""
	}
	peer = peer.Unmap()
	trusted := func(address netip.Addr) bool {
		for _, prefix := range rt.proxies {
			if prefix.Contains(address) {
				return true
			}
		}
		return false
	}
	if !trusted(peer) {
		return peer.String()
	}
	// Walk from the nearest hop and stop at the first address we do not operate.
	hops := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
	for index := len(hops) - 1; index >= 0; index-- {
		address, err := netip.ParseAddr(strings.TrimSpace(hops[index]))
		if err != nil {
			break
		}
		if address = address.Unmap(); !trusted(address) {
			return address.String()
		}
	}
	return peer.String()
}

var statuses = map[fault.Kind]int{
	fault.KindInvalid:      http.StatusUnprocessableEntity,
	fault.KindUnauthorized: http.StatusUnauthorized,
	fault.KindForbidden:    http.StatusForbidden,
	fault.KindNotFound:     http.StatusNotFound,
	fault.KindConflict:     http.StatusConflict,
	fault.KindRateLimited:  http.StatusTooManyRequests,
	fault.KindUnavailable:  http.StatusServiceUnavailable,
}

type errorBody struct {
	Code      string            `json:"code"`
	Message   string            `json:"message"`
	Details   map[string]string `json:"details"`
	RequestID string            `json:"requestId"`
}

func (rt *Router) writeError(w http.ResponseWriter, r *http.Request, err error) {
	if recorded, ok := w.(*recorder); ok {
		recorded.cause = err
		if recorded.status != 0 {
			return
		}
	}
	body := errorBody{Code: "INTERNAL_ERROR", Message: "Terjadi gangguan pada server. Silakan coba lagi.", RequestID: reqctx.From(r.Context()).RequestID}
	status := http.StatusInternalServerError
	var known *fault.Error
	switch {
	case errors.As(err, &known):
		if mapped, ok := statuses[known.Kind]; ok {
			status = mapped
		}
		body.Code, body.Message, body.Details = known.Code, known.Message, known.Fields
		if known.RetryAfter > 0 {
			w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(known.RetryAfter.Seconds()))))
		}
	case errors.Is(err, context.Canceled) || timedOut(err) && r.Context().Err() != nil:
		status = 499 // the client left; nothing is wrong with the server
	}
	writeJSON(w, status, map[string]any{"error": body})
}

// timedOut recognizes how a database connection reports a canceled request.
func timedOut(err error) bool {
	var network net.Error
	return errors.As(err, &network) && network.Timeout()
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	encoded, err := json.Marshal(body)
	if err != nil {
		panic(fmt.Sprintf("encode response: %v", err))
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(encoded)
}

// Data writes the {"data": ...} envelope.
func Data(w http.ResponseWriter, status int, data any) error {
	writeJSON(w, status, map[string]any{"data": data})
	return nil
}

// Page writes a list with an opaque continuation cursor.
func Page(w http.ResponseWriter, data any, nextCursor string) error {
	var next *string
	if nextCursor != "" {
		next = &nextCursor
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": data, "page": map[string]any{"nextCursor": next}})
	return nil
}

// Conditional writes a read model with an ETag and honors If-None-Match, which
// keeps the three-second polling fallback cheap. The response stays `no-store`:
// clients hold the validator in memory and no cache keeps personal data.
func Conditional(w http.ResponseWriter, r *http.Request, data any) error {
	encoded, err := json.Marshal(map[string]any{"data": data})
	if err != nil {
		return fmt.Errorf("encode response: %w", err)
	}
	sum := sha256.Sum256(encoded)
	etag := `"` + base64.RawURLEncoding.EncodeToString(sum[:12]) + `"`
	w.Header().Set("ETag", etag)
	if r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return nil
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(encoded)
	return nil
}

// NoContent writes 204.
func NoContent(w http.ResponseWriter) error {
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// Decode reads one strict JSON object. Unknown fields are rejected so clients
// cannot believe an unsupported field, such as priority, was honored.
func Decode(w http.ResponseWriter, r *http.Request, target any) error {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		return fault.New(fault.KindInvalid, "UNSUPPORTED_CONTENT_TYPE", "Permintaan harus menggunakan JSON.")
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return fault.New(fault.KindInvalid, "MALFORMED_REQUEST", "Format permintaan tidak valid.")
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return fault.New(fault.KindInvalid, "MALFORMED_REQUEST", "Format permintaan tidak valid.")
	}
	return nil
}

// ID reads a UUIDv7 path parameter; malformed identifiers look like missing ones.
func ID(r *http.Request, name string) (string, error) {
	value := r.PathValue(name)
	if !ids.Valid(value) {
		return "", fault.ErrNotFound
	}
	return value, nil
}

// QueryID reads an optional UUIDv7 query parameter.
func QueryID(r *http.Request, name string) (string, error) {
	value := r.URL.Query().Get(name)
	if value != "" && !ids.Valid(value) {
		return "", fault.InvalidField(name, "ID tidak valid.")
	}
	return value, nil
}

// PageSize reads a bounded page size.
func PageSize(r *http.Request, fallback, maximum int) (int, error) {
	raw := r.URL.Query().Get("pageSize")
	if raw == "" {
		return fallback, nil
	}
	size, err := strconv.Atoi(raw)
	if err != nil || size < 1 || size > maximum {
		return 0, fault.InvalidField("pageSize", fmt.Sprintf("Ukuran halaman harus 1 sampai %d.", maximum))
	}
	return size, nil
}

func truncate(value string, limit int) string {
	if len(value) > limit {
		return strings.ToValidUTF8(value[:limit], "")
	}
	return value
}

// Serve runs an HTTP server until ctx ends, then drains within grace. drain is
// called first so long-lived streams can tell clients to reconnect.
func Serve(ctx context.Context, server *http.Server, grace time.Duration, drain func()) error {
	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", server.Addr)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	failed := make(chan error, 1)
	go func() { failed <- server.Serve(listener) }()
	select {
	case err := <-failed:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}
	if drain != nil {
		drain()
	}
	shutdown, cancel := context.WithTimeout(context.WithoutCancel(ctx), grace)
	defer cancel()
	if err := server.Shutdown(shutdown); err != nil {
		return fmt.Errorf("graceful shutdown: %w", err)
	}
	return nil
}

// NewServer applies the reviewed timeouts. SSE handlers extend their own write
// deadline through http.ResponseController.
func NewServer(address string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              address,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       2 * time.Minute,
		MaxHeaderBytes:    32 << 10,
	}
}

// QueryTime reads an optional RFC 3339 instant.
func QueryTime(r *http.Request, name string) (time.Time, error) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return time.Time{}, nil
	}
	value, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return time.Time{}, fault.InvalidField(name, "Waktu tidak valid.")
	}
	return value.UTC(), nil
}

// EncodeCursor builds an opaque keyset cursor.
func EncodeCursor(at time.Time, id string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(at.UTC().Format(time.RFC3339Nano) + "|" + id))
}

// Cursor decodes the optional keyset cursor.
func Cursor(r *http.Request) (time.Time, string, error) {
	raw := r.URL.Query().Get("cursor")
	if raw == "" {
		return time.Time{}, "", nil
	}
	invalid := fault.InvalidField("cursor", "Penanda halaman tidak valid.")
	decoded, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return time.Time{}, "", invalid
	}
	instant, id, found := strings.Cut(string(decoded), "|")
	at, err := time.Parse(time.RFC3339Nano, instant)
	if !found || err != nil || !ids.Valid(id) {
		return time.Time{}, "", invalid
	}
	return at, id, nil
}
