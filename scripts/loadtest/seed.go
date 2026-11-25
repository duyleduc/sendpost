//go:build loadtest

package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

const seedBatch = 10_000

// seedSQL inserts messages lo..hi of total with the same shape the generator
// builds (see ingest.go): sender%500, customer%1000, eight subject categories,
// unique reference ref<N>x in the body, one recipient and an attachment on
// every third message. received_at spreads the messages 20 s apart ending now.
// raw is a ~4 KiB stand-in, not the full 16 KiB MIME the SMTP path stores.
const seedSQL = `
WITH src AS (
    SELECT g,
           (ARRAY['Welcome','Password reset','Invoice','Order shipped','Verify email','Receipt','Newsletter','Alert'])[1 + g % 8] AS cat
    FROM generate_series($2::bigint, $3::bigint) g
), ins AS (
    INSERT INTO messages (project_id, received_at, message_id_hdr, from_addr, subject, size_bytes,
                          text_body, html_body, raw, headers)
    SELECT $1,
           now() - make_interval(secs => (($4::bigint - g) * 20)::float8),
           '<seed-' || g || '@loadtest.example>',
           'Sender ' || (g % 500) || ' <sender' || (g % 500) || '@example.test>',
           '[' || cat || '] Order #' || g || ' for customer c' || (g % 1000),
           octet_length(body.t) + octet_length(body.h) + 4096,
           body.t, body.h,
           convert_to(body.t || body.h || repeat('QUJDREVGR0hJSktMTU5PUFFSU1RVVldYWVo=', 100), 'UTF8'),
           jsonb_build_object('Subject', jsonb_build_array('[' || cat || '] Order #' || g),
                              'From', jsonb_build_array('sender' || (g % 500) || '@example.test'))
    FROM src,
    LATERAL (SELECT 'Hello customer c' || (g % 1000) || E',\r\n\r\nYour ' || lower(cat) || ' reference is ref' || g || E'x.\r\n\r\n'
                    || repeat($5::text, 2) || ' ' || md5(g::text) || ' ' || md5((g * 7)::text) AS t,
                    '<html><body><h1>' || cat || '</h1><p>reference ref' || g || 'x</p><p>' || $5::text || '</p></body></html>' AS h) body
    RETURNING id
), rc AS (
    INSERT INTO message_recipients (message_id, kind, address)
    SELECT id, k, 'user' || (id % 1000) || '@example.test' FROM ins, unnest(ARRAY['to','envelope']) k
    RETURNING 1
)
INSERT INTO attachments (message_id, ordinal, filename, content_type, size_bytes)
SELECT id, 0, 'report.bin', 'application/octet-stream', 16384 FROM ins WHERE id % 3 = 0`

// seedSQLBulk bulk inserts n messages into the project through Postgres and
// refreshes the planner statistics, like autovacuum would have.
func seedSQLBulk(ctx context.Context, dsn string, projectID int64, n int) error {
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	defer func() { _ = conn.Close(ctx) }()
	for lo := 1; lo <= n; lo += seedBatch {
		hi := min(lo+seedBatch-1, n)
		if _, err := conn.Exec(ctx, seedSQL, projectID, lo, hi, n, strings.Repeat("Lorem ipsum dolor sit amet, consectetur adipiscing elit. ", 6)); err != nil {
			return fmt.Errorf("seed batch %d..%d: %w", lo, hi, err)
		}
	}
	if _, err := conn.Exec(ctx, "VACUUM (ANALYZE) messages, message_recipients, attachments"); err != nil {
		return fmt.Errorf("vacuum analyze: %w", err)
	}
	return nil
}

// seedProject fills the project with n messages, by SQL or through SMTP.
func seedProject(ctx context.Context, cfg *config, e *env) (string, error) {
	t0 := time.Now()
	if cfg.seedVia == "sql" {
		if err := seedSQLBulk(ctx, cfg.databaseURL, e.projectID, cfg.seedCount); err != nil {
			return "", err
		}
		return fmt.Sprintf("seeded %d messages through SQL in %s", cfg.seedCount, time.Since(t0).Round(time.Second)), nil
	}
	var rec Recorder
	var res senderResult
	runSenders(ctx, e, cfg.concurrency, int64(cfg.seedCount), newGenerator(cfg.attachmentKB), &rec, &res)
	s := rec.Summarize("seed", res.elapsed)
	if s.Errors > 0 {
		return "", fmt.Errorf("seeding through SMTP had %d errors: %s", s.Errors, s.FirstErr)
	}
	return fmt.Sprintf("seeded %d messages through SMTP in %s (%.0f msg/s)", s.OK, time.Since(t0).Round(time.Second), s.PerSec), nil
}
