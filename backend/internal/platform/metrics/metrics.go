// Package metrics is a small Prometheus text-format registry. Antrein needs a
// handful of counters, gauges, and histograms, so no client library is added.
// Label values must be bounded vocabulary: never PII, tokens, or raw paths.
package metrics

import (
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

var durationBuckets = []float64{0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10}

type histogram struct {
	counts []uint64
	sum    float64
	total  uint64
}

// Registry stores process metrics.
type Registry struct {
	mu         sync.Mutex
	counters   map[string]map[string]float64
	gauges     map[string]map[string]float64
	histograms map[string]map[string]*histogram
	collectors []func(*Registry)
}

func New() *Registry {
	return &Registry{
		counters:   map[string]map[string]float64{},
		gauges:     map[string]map[string]float64{},
		histograms: map[string]map[string]*histogram{},
	}
}

// labels renders alternating name/value pairs in Prometheus syntax.
func labels(pairs []string) string {
	if len(pairs) == 0 {
		return ""
	}
	rendered := make([]string, 0, len(pairs)/2)
	for index := 0; index+1 < len(pairs); index += 2 {
		rendered = append(rendered, fmt.Sprintf("%s=%q", pairs[index], pairs[index+1]))
	}
	return strings.Join(rendered, ",")
}

func (r *Registry) Inc(name string, pairs ...string) { r.Add(name, 1, pairs...) }

func (r *Registry) Add(name string, value float64, pairs ...string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.counters[name] == nil {
		r.counters[name] = map[string]float64{}
	}
	r.counters[name][labels(pairs)] += value
}

func (r *Registry) Set(name string, value float64, pairs ...string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.gauges[name] == nil {
		r.gauges[name] = map[string]float64{}
	}
	r.gauges[name][labels(pairs)] = value
}

func (r *Registry) Observe(name string, duration time.Duration, pairs ...string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.histograms[name] == nil {
		r.histograms[name] = map[string]*histogram{}
	}
	key := labels(pairs)
	item := r.histograms[name][key]
	if item == nil {
		item = &histogram{counts: make([]uint64, len(durationBuckets))}
		r.histograms[name][key] = item
	}
	seconds := duration.Seconds()
	for index, bound := range durationBuckets {
		if seconds <= bound {
			item.counts[index]++
		}
	}
	item.sum += seconds
	item.total++
}

// Collect registers a callback that refreshes gauges right before a scrape.
func (r *Registry) Collect(collector func(*Registry)) { r.collectors = append(r.collectors, collector) }

func sortedKeys[V any](items map[string]V) []string {
	keys := make([]string, 0, len(items))
	for key := range items {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func series(name, key string) string {
	if key == "" {
		return name
	}
	return name + "{" + key + "}"
}

func (r *Registry) write(w io.Writer) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, group := range []struct {
		kind   string
		values map[string]map[string]float64
	}{{"counter", r.counters}, {"gauge", r.gauges}} {
		for _, name := range sortedKeys(group.values) {
			_, _ = fmt.Fprintf(w, "# TYPE %s %s\n", name, group.kind)
			for _, key := range sortedKeys(group.values[name]) {
				_, _ = fmt.Fprintf(w, "%s %g\n", series(name, key), group.values[name][key])
			}
		}
	}
	for _, name := range sortedKeys(r.histograms) {
		_, _ = fmt.Fprintf(w, "# TYPE %s histogram\n", name)
		for _, key := range sortedKeys(r.histograms[name]) {
			item := r.histograms[name][key]
			prefix := key
			if prefix != "" {
				prefix += ","
			}
			for index, bound := range durationBuckets {
				_, _ = fmt.Fprintf(w, "%s_bucket{%sle=\"%g\"} %d\n", name, prefix, bound, item.counts[index])
			}
			_, _ = fmt.Fprintf(w, "%s_bucket{%sle=\"+Inf\"} %d\n", name, prefix, item.total)
			_, _ = fmt.Fprintf(w, "%s %g\n%s %d\n", series(name+"_sum", key), item.sum, series(name+"_count", key), item.total)
		}
	}
}

// Handler serves the registry. It must only be bound to a private listener.
func (r *Registry) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		for _, collector := range r.collectors {
			collector(r)
		}
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		r.write(w)
	})
}
