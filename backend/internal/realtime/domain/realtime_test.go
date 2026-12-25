package realtime

import (
	"slices"
	"strings"
	"testing"
)

func TestRoutesStayInsideTheirScope(t *testing.T) {
	scopes := func(event Pending, dates ...string) []string {
		var output []string
		for _, route := range Routes(event, dates) {
			output = append(output, route.Scope)
		}
		return output
	}
	called := Pending{Type: "queue.called", LocationID: "loc", ServiceIDs: []string{"svc"}, ServiceDate: "2026-12-07"}
	if got := scopes(called, "2026-12-08"); !slices.Equal(got, []string{"location:loc", "display:loc", "service-day:svc:2026-12-07"}) {
		t.Errorf("called routes = %v", got)
	}
	created := Pending{Type: "queue.created", LocationID: "loc", ServiceIDs: []string{"svc"}, ServiceDate: "2026-12-07"}
	if got := scopes(created); slices.ContainsFunc(got, func(scope string) bool { return strings.HasPrefix(scope, "display:") }) {
		t.Errorf("a registration must not wake public displays: %v", got)
	}
	opened := Pending{Type: "counter.opened", LocationID: "loc", ServiceIDs: []string{"a", "b"}}
	if got := scopes(opened, "2026-12-07"); len(got) != 3 {
		t.Errorf("counter routes = %v", got)
	}
}
