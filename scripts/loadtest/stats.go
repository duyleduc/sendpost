//go:build loadtest

package main

import (
	"fmt"
	"io"
	"slices"
	"sync"
	"time"
)

// Recorder collects the latency of operations and counts failures.
type Recorder struct {
	mu       sync.Mutex
	lat      []time.Duration
	errs     int
	firstErr string
	bytes    int64
}

// Observe records one operation. A failed operation counts as an error and
// its latency is not part of the percentiles.
func (r *Recorder) Observe(d time.Duration, size int, err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err != nil {
		r.errs++
		if r.firstErr == "" {
			r.firstErr = err.Error()
		}
		return
	}
	r.lat = append(r.lat, d)
	r.bytes += int64(size)
}

// Summary is the aggregated result of a Recorder.
type Summary struct {
	Name     string        `json:"name"`
	OK       int           `json:"ok"`
	Errors   int           `json:"errors"`
	FirstErr string        `json:"first_error,omitempty"`
	Elapsed  time.Duration `json:"elapsed_ns"`
	PerSec   float64       `json:"per_sec"`
	Mean     time.Duration `json:"mean_ns"`
	P50      time.Duration `json:"p50_ns"`
	P95      time.Duration `json:"p95_ns"`
	P99      time.Duration `json:"p99_ns"`
	Max      time.Duration `json:"max_ns"`
	AvgBytes int64         `json:"avg_bytes"`
}

// Summarize aggregates the recorded operations over the wall clock elapsed.
func (r *Recorder) Summarize(name string, elapsed time.Duration) Summary {
	r.mu.Lock()
	defer r.mu.Unlock()
	s := Summary{Name: name, OK: len(r.lat), Errors: r.errs, FirstErr: r.firstErr, Elapsed: elapsed}
	if len(r.lat) == 0 {
		return s
	}
	sorted := slices.Clone(r.lat)
	slices.Sort(sorted)
	var sum time.Duration
	for _, d := range sorted {
		sum += d
	}
	s.Mean = sum / time.Duration(len(sorted))
	s.P50, s.P95, s.P99 = Percentile(sorted, 50), Percentile(sorted, 95), Percentile(sorted, 99)
	s.Max = sorted[len(sorted)-1]
	s.AvgBytes = r.bytes / int64(len(sorted))
	if elapsed > 0 {
		s.PerSec = float64(len(sorted)) / elapsed.Seconds()
	}
	return s
}

// Percentile returns the nearest-rank percentile p (0..100) of sorted values.
func Percentile(sorted []time.Duration, p float64) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	rank := int(p/100*float64(len(sorted)) + 0.999999999)
	rank = min(max(rank, 1), len(sorted))
	return sorted[rank-1]
}

func ms(d time.Duration) string { return fmt.Sprintf("%.1f", float64(d)/float64(time.Millisecond)) }

// printSummaries writes an aligned table.
func printSummaries(w io.Writer, list []Summary) {
	_, _ = fmt.Fprintf(w, "%-34s %7s %6s %9s %8s %8s %8s %8s\n", "operation", "ok", "err", "per_sec", "p50_ms", "p95_ms", "p99_ms", "max_ms")
	for _, s := range list {
		_, _ = fmt.Fprintf(w, "%-34s %7d %6d %9.1f %8s %8s %8s %8s\n",
			s.Name, s.OK, s.Errors, s.PerSec, ms(s.P50), ms(s.P95), ms(s.P99), ms(s.Max))
		if s.FirstErr != "" {
			_, _ = fmt.Fprintf(w, "    first error: %s\n", s.FirstErr)
		}
	}
}
