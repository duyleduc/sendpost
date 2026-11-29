package store_test

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/sandpost-mail/sandpost/internal/testutil"
)

// legacyFilterMatch returns the SQL function of migration 00005 under another
// name, read from the migration file so the reference can not drift.
func legacyFilterMatch(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile("migrations/00005_compat_search.sql")
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	begin := strings.Index(s, "-- +goose StatementBegin")
	end := strings.Index(s, "-- +goose StatementEnd")
	if begin < 0 || end < begin {
		t.Fatal("statement markers not found in migration 00005")
	}
	body := s[begin+len("-- +goose StatementBegin") : end]
	return strings.Replace(body, "FUNCTION sp_filter_match(", "FUNCTION sp_filter_match_legacy(", 1)
}

type fmTerm struct {
	kind, val string
	neg       bool
}

// TestFilterMatchEquivalentToLegacy checks that the plpgsql sp_filter_match of
// migration 00010 answers exactly like the single statement SQL function it
// replaced, for every filter kind, negated or not, alone and combined, with
// an unknown kind and with no term at all.
func TestFilterMatchEquivalentToLegacy(t *testing.T) {
	ctx := context.Background()
	pool := testutil.PoolFor(t, testutil.MigratedDSN(t))
	if _, err := pool.Exec(ctx, legacyFilterMatch(t)); err != nil {
		t.Fatalf("create legacy function: %v", err)
	}
	pid := testutil.Project(t, pool, "fm")

	type msg struct {
		from, subject, mid string
		read               bool
		size               int64
		replyTo            []string
		rcpts              [][2]string // kind, address
		tags               []string
		atts               []bool // inline flags
		ageDays            int
	}
	msgs := []msg{
		{from: "Alice <alice@example.test>", subject: "Welcome aboard", mid: "<a1@x>", size: 100, ageDays: 1,
			rcpts: [][2]string{{"to", "bob@example.test"}, {"envelope", "bob@example.test"}}},
		{from: "carol@example.test", subject: "Invoice 42", mid: "<c2@x>", read: true, size: 5000, ageDays: 10,
			replyTo: []string{"billing@example.test"},
			rcpts:   [][2]string{{"to", "bob@example.test"}, {"cc", "dave@example.test"}, {"envelope", "eve@example.test"}},
			tags:    []string{"run-1"}, atts: []bool{false, true}},
		{from: "", subject: "", mid: "", size: 0, ageDays: 40,
			rcpts: [][2]string{{"bcc", "zed@example.test"}, {"envelope", "zed@example.test"}}, atts: []bool{true}},
		{from: "dave@example.test", subject: "Re: Welcome", mid: "<d4@x>", size: 90000, ageDays: 3,
			replyTo: []string{"alice@example.test", "ops@example.test"},
			rcpts:   [][2]string{{"to", "alice@example.test"}}, tags: []string{"run-1", "other"}},
	}
	ids := make([]int64, len(msgs))
	for i, m := range msgs {
		headers := `{}`
		if m.replyTo != nil {
			headers = fmt.Sprintf(`{"Reply-To": ["%s"]}`, strings.Join(m.replyTo, `","`))
		}
		var readAt *time.Time
		if m.read {
			now := time.Now()
			readAt = &now
		}
		err := pool.QueryRow(ctx, `INSERT INTO messages (project_id, received_at, message_id_hdr, from_addr, subject, size_bytes,
			text_body, raw, headers, read_at) VALUES ($1, now() - make_interval(days => $2), $3, $4, $5, $6, $7, ''::bytea, $8::jsonb, $9)
			RETURNING id`, pid, m.ageDays, m.mid, m.from, m.subject, m.size, "body "+m.subject, headers, readAt).Scan(&ids[i])
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range m.rcpts {
			if _, err := pool.Exec(ctx, "INSERT INTO message_recipients (message_id, kind, address) VALUES ($1, $2, $3)", ids[i], r[0], r[1]); err != nil {
				t.Fatal(err)
			}
		}
		for _, name := range m.tags {
			var tid int64
			if err := pool.QueryRow(ctx, `INSERT INTO tags (project_id, name) VALUES ($1, $2)
				ON CONFLICT (project_id, name) DO UPDATE SET name = EXCLUDED.name RETURNING id`, pid, name).Scan(&tid); err != nil {
				t.Fatal(err)
			}
			if _, err := pool.Exec(ctx, "INSERT INTO message_tags (message_id, tag_id) VALUES ($1, $2) ON CONFLICT DO NOTHING", ids[i], tid); err != nil {
				t.Fatal(err)
			}
		}
		for ord, inline := range m.atts {
			if _, err := pool.Exec(ctx, "INSERT INTO attachments (message_id, ordinal, filename, inline) VALUES ($1, $2, 'f', $3)", ids[i], ord, inline); err != nil {
				t.Fatal(err)
			}
		}
	}

	vals := map[string][]string{
		"from": {"%alice%", "%example.test%", "%nobody%"}, "to": {"%bob%", "%alice%", "%zed%"},
		"cc": {"%dave%", "%bob%"}, "bcc": {"%zed%", "%eve%", "%bob%"}, "reply-to": {"%billing%", "%alice%"},
		"addressed": {"%alice%", "%eve%", "%ops%", "%zed%"}, "subject": {"%welcome%", "%invoice%"},
		"message-id": {"%a1%", "%x>"}, "tag": {"run-1", "RUN-1", "other", "missing"}, "is-read": {""}, "is-tagged": {""},
		"has-attachment": {""}, "has-inline": {""},
		"after": {time.Now().AddDate(0, 0, -5).Format(time.RFC3339)}, "before": {time.Now().AddDate(0, 0, -5).Format(time.RFC3339)},
		"larger": {"1000"}, "smaller": {"1000"}, "text": {"%welcome%", "%eve%", "%body inv%", "%none%"},
		"bogus": {"x"},
	}
	var terms []fmTerm
	for kind, vs := range vals {
		for _, v := range vs {
			terms = append(terms, fmTerm{kind, v, false}, fmTerm{kind, v, true})
		}
	}
	var filters [][]fmTerm
	for _, tm := range terms {
		filters = append(filters, []fmTerm{tm})
	}
	filters = append(filters, nil,
		[]fmTerm{{"from", "%example.test%", false}, {"subject", "%welcome%", true}},
		[]fmTerm{{"to", "%bob%", false}, {"has-attachment", "", true}, {"is-read", "", false}},
		[]fmTerm{{"text", "%alice%", false}, {"bogus", "x", true}})

	const q = `SELECT %[1]s(m.id, m.from_addr, m.subject, m.message_id_hdr, m.text_body, m.read_at, m.received_at,
		m.size_bytes, m.headers, $2::text[], $3::text[], $4::boolean[]) FROM messages m WHERE m.id = $1`
	for _, f := range filters {
		kinds, vs, negs := []string{}, []string{}, []bool{}
		for _, tm := range f {
			kinds, vs, negs = append(kinds, tm.kind), append(vs, tm.val), append(negs, tm.neg)
		}
		for i, id := range ids {
			var got, want *bool
			if err := pool.QueryRow(ctx, fmt.Sprintf(q, "sp_filter_match"), id, kinds, vs, negs).Scan(&got); err != nil {
				t.Fatalf("new %v: %v", f, err)
			}
			if err := pool.QueryRow(ctx, fmt.Sprintf(q, "sp_filter_match_legacy"), id, kinds, vs, negs).Scan(&want); err != nil {
				t.Fatalf("legacy %v: %v", f, err)
			}
			if (got == nil) != (want == nil) || (got != nil && *got != *want) {
				t.Errorf("message %d filter %+v: plpgsql %v, legacy %v", i, f, deref(got), deref(want))
			}
		}
	}
}

func deref(b *bool) string {
	if b == nil {
		return "NULL"
	}
	return fmt.Sprint(*b)
}
