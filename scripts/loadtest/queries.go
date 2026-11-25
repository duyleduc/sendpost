//go:build loadtest

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/url"
	"sync"
	"time"
)

// op is one measured read. path gets a per-request random number generator so
// the searched values vary and no single plan or cache line is measured.
type op struct {
	name string
	path func(rng *rand.Rand) string
}

func queryOps(e *env, n int, deepCursor string, ids []int64) []op {
	nat := fmt.Sprintf("/_/api/v1/projects/%d", e.projectID)
	rnd := func(rng *rand.Rand) int { return 1 + rng.IntN(n) }
	q := func(s string) string { return url.QueryEscape(s) }
	ops := []op{
		{"native list first page", func(*rand.Rand) string { return nat + "/messages?limit=50" }},
	}
	if deepCursor != "" {
		ops = append(ops, op{"native list deep cursor (90%)", func(*rand.Rand) string {
			return nat + "/messages?limit=50&cursor=" + q(deepCursor)
		}})
	}
	ops = append(ops,
		op{"native search from (selective)", func(r *rand.Rand) string {
			return nat + "/messages?q=" + q(fmt.Sprintf("from:sender%d@example.test", r.IntN(500)))
		}},
		op{"native search subject (selective)", func(r *rand.Rand) string {
			return nat + "/messages?q=" + q(fmt.Sprintf(`subject:"Order #%d "`, rnd(r)))
		}},
		op{"native search subject (broad)", func(*rand.Rand) string { return nat + "/messages?q=" + q("subject:Invoice") }},
		op{"native search body (selective)", func(r *rand.Rand) string {
			return nat + "/messages?q=" + q(fmt.Sprintf("body:ref%dx", rnd(r)))
		}},
		op{"native search body (broad)", func(*rand.Rand) string { return nat + "/messages?q=" + q("body:invoice") }},
		op{"native search free text", func(r *rand.Rand) string {
			return nat + "/messages?q=" + q(fmt.Sprintf("ref%dx", rnd(r)))
		}},
		op{"compat list first page", func(*rand.Rand) string { return "/api/v1/messages?limit=50" }},
		op{"compat list deep offset", func(r *rand.Rand) string {
			return fmt.Sprintf("/api/v1/messages?limit=50&start=%d", n*9/10+r.IntN(max(n/20, 1)))
		}},
		op{"compat search from (selective)", func(r *rand.Rand) string {
			return "/api/v1/search?query=" + q(fmt.Sprintf("from:sender%d@example.test", r.IntN(500)))
		}},
		op{"compat search subject (selective)", func(r *rand.Rand) string {
			return "/api/v1/search?query=" + q(fmt.Sprintf(`subject:"Order #%d "`, rnd(r)))
		}},
		op{"compat search subject (broad)", func(*rand.Rand) string { return "/api/v1/search?query=" + q("subject:Invoice") }},
		op{"compat search free text (body)", func(r *rand.Rand) string {
			return "/api/v1/search?query=" + q(fmt.Sprintf("ref%dx", rnd(r)))
		}},
	)
	if len(ids) > 0 {
		pick := func(r *rand.Rand) int64 { return ids[r.IntN(len(ids))] }
		ops = append(ops,
			op{"native message get", func(r *rand.Rand) string { return fmt.Sprintf("%s/messages/%d", nat, pick(r)) }},
			op{"compat message get", func(r *rand.Rand) string { return fmt.Sprintf("/api/v1/message/%d", pick(r)) }},
		)
	}
	return ops
}

// sampleIDs picks real message ids at random offsets of the listing.
func sampleIDs(ctx context.Context, e *env, n, count int) ([]int64, error) {
	rng := rand.New(rand.NewPCG(7, 7))
	var ids []int64
	for range count {
		b, err := e.get(ctx, e.token, fmt.Sprintf("/api/v1/messages?limit=1&start=%d", rng.IntN(n)))
		if err != nil {
			return nil, err
		}
		var out struct {
			Messages []struct {
				ID string `json:"ID"`
			} `json:"messages"`
		}
		if err := json.Unmarshal(b, &out); err != nil {
			return nil, fmt.Errorf("decode listing: %w", err)
		}
		for _, m := range out.Messages {
			var id int64
			if _, err := fmt.Sscan(m.ID, &id); err == nil {
				ids = append(ids, id)
			}
		}
	}
	return ids, nil
}

// deepCursor walks the native listing to about 90% of the project and returns
// the cursor there. Empty when the walk fails.
func deepCursor(ctx context.Context, e *env, n int) string {
	nat := fmt.Sprintf("/_/api/v1/projects/%d/messages?limit=200", e.projectID)
	cursor := ""
	for range n * 9 / 10 / 200 {
		path := nat
		if cursor != "" {
			path += "&cursor=" + url.QueryEscape(cursor)
		}
		b, err := e.get(ctx, e.token, path)
		if err != nil {
			return ""
		}
		var page struct {
			NextCursor string `json:"next_cursor"`
		}
		if json.Unmarshal(b, &page) != nil || page.NextCursor == "" {
			return ""
		}
		cursor = page.NextCursor
	}
	return cursor
}

// scenarioQuery seeds the project and measures reads.
func scenarioQuery(ctx context.Context, cfg *config, e *env) ([]Summary, []string, error) {
	var notes []string
	if !cfg.skipSeed {
		msg, err := seedProject(ctx, cfg, e)
		if err != nil {
			return nil, nil, err
		}
		fmt.Println(msg)
		notes = append(notes, msg)
	}
	n := cfg.seedCount

	ids, err := sampleIDs(ctx, e, n, 200)
	if err != nil {
		return nil, nil, fmt.Errorf("sample ids: %w", err)
	}
	cursor := deepCursor(ctx, e, n)
	fmt.Printf("query: %d requests per operation, %d clients, %d sampled ids\n", cfg.requests, cfg.queryConc, len(ids))

	var out []Summary
	for _, o := range queryOps(e, n, cursor, ids) {
		out = append(out, measure(ctx, cfg, e, o))
		s := out[len(out)-1]
		fmt.Printf("  %-36s p50 %7sms p95 %7sms errors %d\n", s.Name, ms(s.P50), ms(s.P95), s.Errors)
	}
	return out, notes, nil
}

// measure runs one op: a warm-up, then requests spread over the clients.
func measure(ctx context.Context, cfg *config, e *env, o op) Summary {
	warm := rand.New(rand.NewPCG(99, 1))
	for range 10 {
		_, _ = e.get(ctx, e.token, o.path(warm))
	}
	var rec Recorder
	var wg sync.WaitGroup
	jobs := make(chan struct{}, cfg.requests)
	for range cfg.requests {
		jobs <- struct{}{}
	}
	close(jobs)
	start := time.Now()
	for w := range cfg.queryConc {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rng := rand.New(rand.NewPCG(uint64(w)+1, 42))
			for range jobs {
				if ctx.Err() != nil {
					return
				}
				p := o.path(rng)
				t0 := time.Now()
				b, err := e.get(ctx, e.token, p)
				rec.Observe(time.Since(t0), len(b), err)
			}
		}()
	}
	wg.Wait()
	return rec.Summarize(o.name, time.Since(start))
}
