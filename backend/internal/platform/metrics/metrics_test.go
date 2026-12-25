package metrics

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestHandlerRendersPrometheusText(t *testing.T) {
	registry := New()
	registry.Inc("antrein_http_requests_total", "route", "GET /x", "status", "200")
	registry.Observe("antrein_http_request_seconds", 30*time.Millisecond, "route", "GET /x")
	registry.Collect(func(r *Registry) { r.Set("antrein_active_streams", 3) })
	response := httptest.NewRecorder()
	registry.Handler().ServeHTTP(response, httptest.NewRequest("GET", "/metrics", nil))
	for _, want := range []string{
		`antrein_http_requests_total{route="GET /x",status="200"} 1`,
		"antrein_active_streams 3",
		`antrein_http_request_seconds_bucket{route="GET /x",le="0.025"} 0`,
		`antrein_http_request_seconds_bucket{route="GET /x",le="0.05"} 1`,
		`antrein_http_request_seconds_count{route="GET /x"} 1`,
	} {
		if !strings.Contains(response.Body.String(), want) {
			t.Errorf("missing %q in:\n%s", want, response.Body.String())
		}
	}
}
