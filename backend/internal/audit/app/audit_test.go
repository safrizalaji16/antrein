package app

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	audit "github.com/safrizalaji16/antrein/backend/internal/audit/domain"
	"github.com/safrizalaji16/antrein/backend/internal/platform/ids"
	"github.com/safrizalaji16/antrein/backend/internal/platform/metrics"
	"github.com/safrizalaji16/antrein/backend/internal/platform/reqctx"
)

type brokenStore struct{ audit.Repository }

var errDisk = errors.New("disk full")

func (brokenStore) Insert(context.Context, audit.Record) error { return errDisk }

// A change without its audit row must fail, and operators must see which action failed.
func TestFailedAuditWriteStopsTheChangeAndIsCounted(t *testing.T) {
	registry := metrics.New()
	service := &Service{Repo: brokenStore{}, Metrics: registry, Now: time.Now}
	err := service.Record(reqctx.With(context.Background(), reqctx.Meta{RequestID: ids.New()}), Entry{Action: audit.ActionQueueCalled, Actor: User("018f0000-0000-7000-8000-000000000001"), EntityID: "018f0000-0000-7000-8000-000000000002", LocationID: "018f0000-0000-7000-8000-000000000003"})
	if !errors.Is(err, errDisk) {
		t.Fatalf("error = %v", err)
	}
	text := httptest.NewRecorder()
	registry.Handler().ServeHTTP(text, httptest.NewRequest("GET", "/metrics", nil))
	if want := `antrein_audit_failures_total{action="` + string(audit.ActionQueueCalled) + `"} 1`; !strings.Contains(text.Body.String(), want) {
		t.Errorf("metrics lack %s:\n%s", want, text.Body.String())
	}
}
