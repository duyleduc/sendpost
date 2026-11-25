//go:build loadtest

package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// subscriber is one open SSE stream. It records when each message.created
// event arrived, by message id.
type subscriber struct {
	mu      sync.Mutex
	arrived map[int64]time.Time
	created atomic.Int64
	resync  atomic.Int64
	ready   chan struct{}
	err     atomic.Value // string
}

func (s *subscriber) run(ctx context.Context, e *env, token string) {
	path := fmt.Sprintf("/_/api/v1/projects/%d/events", e.projectID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, e.base+path, nil)
	if err != nil {
		s.err.Store(err.Error())
		close(s.ready)
		return
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := e.hc.Do(req)
	if err != nil {
		s.err.Store(err.Error())
		close(s.ready)
		return
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		s.err.Store(fmt.Sprintf("sse status %d", resp.StatusCode))
		close(s.ready)
		return
	}
	var once sync.Once
	sc := bufio.NewScanner(resp.Body)
	event := ""
	for sc.Scan() {
		line := sc.Text()
		switch {
		case strings.HasPrefix(line, "event: "):
			event = strings.TrimPrefix(line, "event: ")
			if event == "ready" {
				once.Do(func() { close(s.ready) })
			}
		case strings.HasPrefix(line, "data: "):
			now := time.Now()
			switch event {
			case "message.created":
				var ev struct {
					MessageID int64 `json:"message_id"`
				}
				if json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &ev) == nil {
					s.mu.Lock()
					s.arrived[ev.MessageID] = now
					s.mu.Unlock()
					s.created.Add(1)
				}
			case "resync":
				s.resync.Add(1)
			}
		}
	}
	once.Do(func() { close(s.ready) })
}

type probe struct {
	id    int64
	start time.Time
}

// scenarioStream opens SSE subscribers, floods the project with background
// senders and sends tagged probes: each probe is awaited with the wait
// endpoint (latency of the long poll) and its event is looked up in every
// subscriber (latency of the SSE fan-out, send start to event arrival).
func scenarioStream(ctx context.Context, cfg *config, e *env) ([]Summary, []string, error) {
	sctx, cancel := context.WithCancel(ctx)
	defer cancel()

	// Tokens: one for the wait probes, the rest for the subscribers, 10 streams
	// per token at most (the server caps concurrent streams per credential).
	subs := make([]*subscriber, cfg.subscribers)
	for i := range subs {
		subs[i] = &subscriber{arrived: map[int64]time.Time{}, ready: make(chan struct{})}
		tok := e.tokens[min(1+i/10, len(e.tokens)-1)]
		go subs[i].run(sctx, e, tok)
	}
	for i, s := range subs {
		select {
		case <-s.ready:
		case <-time.After(15 * time.Second):
			return nil, nil, fmt.Errorf("subscriber %d not ready after 15s", i)
		}
		if msg, _ := s.err.Load().(string); msg != "" {
			return nil, nil, fmt.Errorf("subscriber %d: %s", i, msg)
		}
	}
	fmt.Printf("stream: %d SSE subscribers ready, %d background senders, %d probes over %s\n", len(subs), cfg.concurrency, cfg.probes, cfg.duration)

	g := newGenerator(cfg.attachmentKB)
	bctx, bcancel := context.WithTimeout(ctx, cfg.duration)
	defer bcancel()
	var bgRec Recorder
	var bgRes senderResult
	bgDone := make(chan struct{})
	go func() {
		defer close(bgDone)
		runSenders(bctx, e, cfg.concurrency, 0, g, &bgRec, &bgRes)
	}()

	probeConn, err := smtpConn(e.smtpAddr, e.smtpUser, e.smtpPass)
	if err != nil {
		return nil, nil, fmt.Errorf("probe sender: %w", err)
	}
	defer func() { _ = probeConn.Close() }()

	var waitRec Recorder
	var probes []probe
	interval := cfg.duration / time.Duration(max(cfg.probes, 1))
	runID := time.Now().UnixNano()
	for i := range cfg.probes {
		if bctx.Err() != nil {
			break
		}
		tag := fmt.Sprintf("probe%dn%d", runID, i)
		type waitOut struct {
			id  int64
			dur time.Duration
			err error
		}
		ch := make(chan waitOut, 1)
		started := time.Now()
		go func() {
			b, err := e.get(sctx, e.tokens[0], fmt.Sprintf("/_/api/v1/projects/%d/wait?timeout=30&q=%s", e.projectID, url.QueryEscape("subject:"+tag)))
			out := waitOut{dur: time.Since(started), err: err}
			if err == nil {
				var r struct {
					Messages []struct {
						ID int64 `json:"id"`
					} `json:"messages"`
					TimedOut bool `json:"timed_out"`
				}
				switch {
				case json.Unmarshal(b, &r) != nil:
					out.err = fmt.Errorf("decode wait response")
				case r.TimedOut || len(r.Messages) == 0:
					out.err = fmt.Errorf("wait timed out")
				default:
					out.id = r.Messages[0].ID
				}
			}
			ch <- out
		}()
		time.Sleep(50 * time.Millisecond) // let the long poll register
		sendStart := time.Now()
		msg := g.build(int64(i), tag)
		if err := probeConn.SendMail("probe@example.test", []string{"dev@example.test"}, strings.NewReader(string(msg))); err != nil {
			waitRec.Observe(0, 0, fmt.Errorf("probe send: %w", err))
			<-ch
			continue
		}
		out := <-ch
		waitRec.Observe(time.Since(sendStart), 0, out.err)
		if out.err == nil {
			probes = append(probes, probe{id: out.id, start: sendStart})
		}
		sleepCtx(bctx, max(interval-time.Since(sendStart), 0))
	}
	<-bgDone
	time.Sleep(2 * time.Second) // let the last events drain
	cancel()

	var sseRec Recorder
	var lost, created, resync int64
	for _, s := range subs {
		s.mu.Lock()
		for _, p := range probes {
			if at, ok := s.arrived[p.id]; ok {
				sseRec.Observe(at.Sub(p.start), 0, nil)
			} else {
				sseRec.Observe(0, 0, fmt.Errorf("probe event %d never arrived", p.id))
				lost++
			}
		}
		s.mu.Unlock()
		created += s.created.Load()
		resync += s.resync.Load()
	}
	sent := bgRes.sent.Load() - int64(bgRec.Summarize("", 0).Errors) + int64(len(probes))
	expected := sent * int64(len(subs))
	notes := []string{
		fmt.Sprintf("stream: %d messages stored under load, %d message.created events delivered to %d subscribers (expected about %d), %d resync events, %d probe events lost",
			sent, created, len(subs), expected, resync, lost),
	}
	return []Summary{
		bgRec.Summarize(fmt.Sprintf("ingest under %d SSE (c=%d)", len(subs), cfg.concurrency), bgRes.elapsed),
		waitRec.Summarize("wait: send start to long poll answer", cfg.duration),
		sseRec.Summarize("sse: send start to event arrival", cfg.duration),
	}, notes, nil
}
