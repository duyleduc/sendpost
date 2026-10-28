package api_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/sandpost-mail/sandpost/internal/api"
)

// Without an event bus the poll can not work: say so instead of hanging.
func TestWaitWithoutBusIs501(t *testing.T) {
	a := newApp(t, func(d *api.Deps) { d.Bus = nil })
	p := a.project("one")
	for _, q := range []string{"timeout=0", "timeout=5"} {
		if resp, body := a.do(http.MethodGet, pp(p.ID, "/wait?%s", q), nil); resp.StatusCode != http.StatusNotImplemented {
			t.Errorf("%s: %d %s", q, resp.StatusCode, body)
		}
	}
}

// Other project events (a comment) must neither end the poll nor count as a match.
func TestWaitIgnoresCommentEvents(t *testing.T) {
	a := newApp(t)
	p := a.project("one")
	mid := a.send(p.ID, "", "first", "x")

	done := make(chan waitResult, 1)
	go func() {
		var r waitResult
		a.mustJSON(http.MethodGet, pp(p.ID, "/wait?timeout=20&after_id=%d", mid), nil, http.StatusOK, &r)
		done <- r
	}()
	time.Sleep(300 * time.Millisecond)
	a.mustJSON(http.MethodPost, pp(p.ID, "/messages/%d/comments", mid), map[string]string{"body": "note"}, http.StatusCreated, nil)
	select {
	case r := <-done:
		t.Fatalf("a comment ended the wait: %+v", r)
	case <-time.After(500 * time.Millisecond):
	}
	want := a.send(p.ID, "", "second", "x")
	select {
	case r := <-done:
		if r.TimedOut || len(r.Messages) != 1 || r.Messages[0].ID != want {
			t.Fatalf("got %+v", r)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("wait did not wake up")
	}
}

// A client that goes away ends the handler (and closes its subscription) well
// before the timeout.
func TestWaitStopsWhenTheClientLeaves(t *testing.T) {
	a := newApp(t)
	p := a.project("one")
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.srv.URL+pp(p.ID, "/wait?timeout=60"), nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+a.token)
	start := time.Now()
	resp, err := http.DefaultClient.Do(req)
	if err == nil {
		_ = resp.Body.Close()
		t.Fatal("expected the client deadline to end the request")
	}
	if time.Since(start) > 5*time.Second {
		t.Errorf("took %v", time.Since(start))
	}
}
