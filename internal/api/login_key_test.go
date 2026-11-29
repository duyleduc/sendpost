package api

import (
	"strings"
	"testing"
	"time"

	"github.com/sandpost-mail/sandpost/internal/ratelimit"
)

// TestAccountKeyIsBounded: the failed-login limiter keeps one entry per key
// for the whole window, and the key comes from an unauthenticated 64 KiB
// body. An unbounded key lets one client pin gigabytes (65,536 keys of up to
// 64 KiB each).
func TestAccountKeyIsBounded(t *testing.T) {
	huge := strings.Repeat("a", maxBodyBytes-100) + "@example.com"
	if got := accountKey(huge); len(got) > 254 {
		t.Fatalf("account key of an oversize email is %d bytes, want at most 254", len(got))
	}
	if a, b := accountKey(huge), accountKey(huge+"x"); a != b {
		t.Fatalf("oversize emails should share one key, got %q and %q", a[:10], b[:10])
	}
	if got := accountKey("  Dev@Example.COM "); got != "dev@example.com" {
		t.Fatalf("normal email key = %q", got)
	}
	// A valid account must never share the oversize bucket.
	if accountKey("dev@example.com") == accountKey(huge) {
		t.Fatal("a normal account shares the oversize bucket")
	}
}

func TestLoginLimiterMemoryStaysSmallForOversizeEmails(t *testing.T) {
	l := ratelimit.New(maxLoginsPerUser, time.Minute)
	for i := range 100 {
		l.Fail(accountKey(strings.Repeat("x", 60000+i)))
	}
	// All oversize emails land on a single key, so the account budget of that
	// bucket is exhausted, not the memory.
	if !l.Blocked(accountKey(strings.Repeat("x", 60000))) {
		t.Fatal("expected the oversize bucket to be blocked after repeated failures")
	}
}
