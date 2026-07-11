// Package metrics provides a minimal in-memory tally reporter so the
// launcher's progress metrics (§13) can be inspected at runtime and surfaced
// to the UI. It implements the subset of tally.BaseStatsReporter we use.
package metrics

import (
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/uber-go/tally/v4"
)

// MemReporter stores the latest counter/gauge values in maps. Safe for
// concurrent use.
type MemReporter struct {
	mu       sync.RWMutex
	counters map[string]int64
	gauges   map[string]float64
}

// New returns a tally root scope backed by an in-memory reporter.
func New() (tally.Scope, *MemReporter) {
	r := &MemReporter{
		counters: map[string]int64{},
		gauges:   map[string]float64{},
	}
	scope, _ := tally.NewRootScope(tally.ScopeOptions{
		Reporter: r,
	}, time.Second)
	return scope, r
}

func key(name string, tags map[string]string) string {
	if len(tags) == 0 {
		return name
	}
	parts := make([]string, 0, len(tags))
	for k, v := range tags {
		parts = append(parts, k+"="+v)
	}
	sort.Strings(parts)
	return name + "{" + strings.Join(parts, ",") + "}"
}

// ReportCounter records a counter delta.
func (r *MemReporter) ReportCounter(name string, tags map[string]string, value int64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.counters[key(name, tags)] += value
}

// ReportGauge records the latest gauge value.
func (r *MemReporter) ReportGauge(name string, tags map[string]string, value float64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.gauges[key(name, tags)] = value
}

// ReportTimer is a no-op (unused by the launcher).
func (r *MemReporter) ReportTimer(name string, tags map[string]string, interval time.Duration) {}

// ReportHistogramValueSamples is a no-op (unused by the launcher).
func (r *MemReporter) ReportHistogramValueSamples(name string, tags map[string]string, buckets tally.Buckets, lower, upper float64, samples int64) {
}

// ReportHistogramDurationSamples is a no-op (unused by the launcher).
func (r *MemReporter) ReportHistogramDurationSamples(name string, tags map[string]string, buckets tally.Buckets, lower, upper time.Duration, samples int64) {
}

// ReportHistogram is a no-op (unused by the launcher).
func (r *MemReporter) ReportHistogram(name string, tags map[string]string, values tally.Buckets) {}

// Flush is a no-op.
func (r *MemReporter) Flush() {}

// Capabilities reports no special capabilities.
func (r *MemReporter) Capabilities() tally.Capabilities { return caps{} }

// Counters returns a snapshot copy of all counter values.
func (r *MemReporter) Counters() map[string]int64 {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make(map[string]int64, len(r.counters))
	for k, v := range r.counters {
		out[k] = v
	}
	return out
}

// Gauges returns a snapshot copy of all gauge values.
func (r *MemReporter) Gauges() map[string]float64 {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make(map[string]float64, len(r.gauges))
	for k, v := range r.gauges {
		out[k] = v
	}
	return out
}

type caps struct{}

func (caps) Reporting() bool { return true }
func (caps) Tagging() bool   { return true }
func (caps) Histogram() bool { return false }
func (caps) Timers() bool    { return false }
