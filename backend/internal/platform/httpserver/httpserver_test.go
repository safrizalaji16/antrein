package httpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/safrizalaji16/antrein/backend/internal/platform/fault"
	"github.com/safrizalaji16/antrein/backend/internal/platform/metrics"
	"github.com/safrizalaji16/antrein/backend/internal/platform/reqctx"
)

func newRouter(t *testing.T, logs *bytes.Buffer) *Router {
	t.Helper()
	origin, _ := url.Parse("https://antrein.example")
	return NewRouter(slog.New(slog.NewJSONHandler(logs, nil)), metrics.New(), origin, []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")})
}

func TestErrorsUseOneEnvelopeAndHideInternals(t *testing.T) {
	var logs bytes.Buffer
	router := newRouter(t, &logs)
	router.Handle("GET /known/{token}", func(http.ResponseWriter, *http.Request) error { return fault.InvalidField("name", "Wajib diisi.") })
	router.Handle("GET /secret", func(http.ResponseWriter, *http.Request) error { return errors.New("pq: relation queue_tickets") })
	router.Handle("GET /panic", func(http.ResponseWriter, *http.Request) error { panic("boom") })

	for path, want := range map[string]struct {
		status int
		code   string
	}{
		"/known/super-secret-capability": {422, "VALIDATION_ERROR"},
		"/secret":                        {500, "INTERNAL_ERROR"},
		"/panic":                         {500, "INTERNAL_ERROR"},
		"/missing":                       {404, "RESOURCE_NOT_FOUND"},
	} {
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest("GET", path, nil))
		var body struct {
			Error struct {
				Code, Message, RequestID string
			}
		}
		if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if response.Code != want.status || body.Error.Code != want.code || body.Error.RequestID != response.Header().Get("X-Request-ID") {
			t.Errorf("%s: status %d body %+v", path, response.Code, body.Error)
		}
		if strings.Contains(response.Body.String(), "queue_tickets") || strings.Contains(response.Body.String(), "boom") {
			t.Errorf("%s leaks internals: %s", path, response.Body)
		}
	}
	if strings.Contains(logs.String(), "super-secret-capability") {
		t.Error("log contains a path capability")
	}
}

// A visitor who leaves is not a server failure, but a slow database is.
func TestCanceledRequestsAreNotServerErrors(t *testing.T) {
	timeout := fmt.Errorf("write failed: %w", os.ErrDeadlineExceeded)
	for name, test := range map[string]struct {
		cause  error
		left   bool
		status int
	}{
		"canceled":                {context.Canceled, true, 499},
		"timeout after leaving":   {timeout, true, 499},
		"timeout while waiting":   {timeout, false, 500},
		"other error after leave": {errors.New("disk full"), true, 500},
	} {
		var logs bytes.Buffer
		router := newRouter(t, &logs)
		router.Handle("GET /", func(http.ResponseWriter, *http.Request) error { return test.cause })
		ctx, cancel := context.WithCancel(t.Context())
		if test.left {
			cancel()
		}
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequestWithContext(ctx, "GET", "/", nil))
		cancel()
		if response.Code != test.status || strings.Contains(logs.String(), `"ERROR"`) != (test.status == 500) {
			t.Errorf("%s: status %d, log %s", name, response.Code, logs.String())
		}
	}
}

func TestDecodeIsStrict(t *testing.T) {
	var target struct {
		Name string `json:"name"`
	}
	for name, test := range map[string]struct {
		contentType, body string
		ok                bool
	}{
		"valid":         {"application/json; charset=utf-8", `{"name":"Ayu"}`, true},
		"unknown field": {"application/json", `{"name":"Ayu","priority":9}`, false},
		"trailing data": {"application/json", `{"name":"Ayu"}{}`, false},
		"form":          {"application/x-www-form-urlencoded", "name=Ayu", false},
		"oversized":     {"application/json", `{"name":"` + strings.Repeat("a", maxBodyBytes) + `"}`, false},
	} {
		request := httptest.NewRequest("POST", "/", strings.NewReader(test.body))
		request.Header.Set("Content-Type", test.contentType)
		if err := Decode(httptest.NewRecorder(), request, &target); (err == nil) != test.ok {
			t.Errorf("%s: Decode() = %v", name, err)
		}
	}
}

func TestCrossOriginMutationsAndStreamsAreRejected(t *testing.T) {
	var logs bytes.Buffer
	router := newRouter(t, &logs)
	ok := func(w http.ResponseWriter, _ *http.Request) error { return NoContent(w) }
	router.Handle("POST /x", ok)
	router.Handle("GET /x", ok)
	for name, test := range map[string]struct {
		method string
		header http.Header
		want   int
	}{
		"same origin":       {"POST", http.Header{"Origin": {"https://antrein.example"}, "Sec-Fetch-Site": {"same-origin"}}, 204},
		"foreign origin":    {"POST", http.Header{"Origin": {"https://evil.example"}}, 403},
		"suffix origin":     {"POST", http.Header{"Origin": {"https://antrein.example.evil.test"}}, 403},
		"wrong port":        {"POST", http.Header{"Origin": {"https://antrein.example:8443"}}, 403},
		"sibling subdomain": {"POST", http.Header{"Sec-Fetch-Site": {"same-site"}}, 403},
		"plain read":        {"GET", http.Header{"Sec-Fetch-Site": {"cross-site"}}, 204},
		"foreign stream":    {"GET", http.Header{"Accept": {"text/event-stream"}, "Sec-Fetch-Site": {"cross-site"}}, 403},
	} {
		request := httptest.NewRequest(test.method, "/x", nil)
		request.Header = test.header
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		if response.Code != test.want {
			t.Errorf("%s: status = %d, want %d", name, response.Code, test.want)
		}
		if response.Header().Get("Access-Control-Allow-Origin") != "" {
			t.Errorf("%s: response opts in to CORS", name)
		}
	}
}

func TestClientIPTrustsOnlyConfiguredProxies(t *testing.T) {
	var logs bytes.Buffer
	router := newRouter(t, &logs)
	var got string
	router.Handle("GET /ip", func(w http.ResponseWriter, r *http.Request) error {
		got = reqctx.From(r.Context()).IP
		return NoContent(w)
	})
	for name, test := range map[string]struct{ remote, forwarded, want string }{
		"direct client cannot spoof": {"203.0.113.9:1", "198.51.100.1", "203.0.113.9"},
		"proxy supplies client":      {"10.0.0.2:1", "198.51.100.1", "198.51.100.1"},
		"spoofed prefix is ignored":  {"10.0.0.2:1", "1.2.3.4, 198.51.100.1", "198.51.100.1"},
		"internal chain":             {"10.0.0.2:1", "198.51.100.1, 10.0.0.9", "198.51.100.1"},
		"garbage header":             {"10.0.0.2:1", "nonsense", "10.0.0.2"},
	} {
		request := httptest.NewRequest("GET", "/ip", nil)
		request.RemoteAddr = test.remote
		request.Header.Set("X-Forwarded-For", test.forwarded)
		router.ServeHTTP(httptest.NewRecorder(), request)
		if got != test.want {
			t.Errorf("%s: IP = %q, want %q", name, got, test.want)
		}
	}
}

func TestConditionalReturnsNotModified(t *testing.T) {
	first := httptest.NewRecorder()
	request := httptest.NewRequest("GET", "/", nil)
	if err := Conditional(first, request, map[string]int{"version": 1}); err != nil {
		t.Fatal(err)
	}
	request.Header.Set("If-None-Match", first.Header().Get("ETag"))
	second := httptest.NewRecorder()
	if err := Conditional(second, request, map[string]int{"version": 1}); err != nil {
		t.Fatal(err)
	}
	if second.Code != http.StatusNotModified || second.Body.Len() != 0 {
		t.Fatalf("status %d body %q", second.Code, second.Body)
	}
}
