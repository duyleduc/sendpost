//go:build loadtest

package main

import (
	"errors"
	"testing"
	"time"
)

func TestPercentile(t *testing.T) {
	var s []time.Duration
	for i := 1; i <= 100; i++ {
		s = append(s, time.Duration(i)*time.Millisecond)
	}
	tests := []struct {
		p    float64
		want time.Duration
	}{{50, 50 * time.Millisecond}, {95, 95 * time.Millisecond}, {99, 99 * time.Millisecond}, {100, 100 * time.Millisecond}, {0, time.Millisecond}}
	for _, tc := range tests {
		if got := Percentile(s, tc.p); got != tc.want {
			t.Errorf("p%v = %v, want %v", tc.p, got, tc.want)
		}
	}
	if Percentile(nil, 50) != 0 {
		t.Error("empty input must give 0")
	}
}

func TestRecorderSummarize(t *testing.T) {
	var r Recorder
	r.Observe(10*time.Millisecond, 100, nil)
	r.Observe(30*time.Millisecond, 300, nil)
	r.Observe(0, 0, errors.New("boom"))
	s := r.Summarize("x", 2*time.Second)
	if s.OK != 2 || s.Errors != 1 || s.FirstErr != "boom" || s.PerSec != 1 || s.AvgBytes != 200 || s.Max != 30*time.Millisecond {
		t.Errorf("summary %+v", s)
	}
	if got := (&Recorder{}).Summarize("e", time.Second); got.OK != 0 || got.P99 != 0 {
		t.Errorf("empty summary %+v", got)
	}
}

func TestBuildMessage(t *testing.T) {
	g := newGenerator(4)
	raw := string(g.build(42, "probe-x"))
	for _, want := range []string{"Subject: ", "probe-x", "multipart/mixed", "text/plain", "text/html", "Content-Disposition: attachment", "ref42x"} {
		if !contains(raw, want) {
			t.Errorf("message lacks %q", want)
		}
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
