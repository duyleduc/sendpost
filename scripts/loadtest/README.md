# Load test

Reproducible load test for a running Sandpost instance (BACKLOG 6.5). It is
plain Go behind the `loadtest` build tag, so `go test ./...`, `go build ./...`
and `make lint` never compile it. It only needs `go-smtp` and `pgx`, both
already in `go.mod`.

## Scenarios

1. `ingest`: N concurrent authenticated SMTP senders, one persistent connection
   each, sending multipart messages (text, html, a 16 KiB attachment) for a
   fixed duration. Reports msgs/s, p50/p95/p99 per message (MAIL, RCPT, DATA and
   the final reply, so the time until the message is committed), error count,
   and dial+auth time separately.
2. `query`: seeds 100k messages into a fresh project, runs `VACUUM ANALYZE`,
   then measures, over the native API (`/_/api/v1`) and the Mailpit compatible
   API (`/api/v1`): list (first page, deep page), search by sender, subject and
   body (selective and broad), free text, and message get. Each operation has a
   warm-up, then `-requests` requests over `-query-concurrency` clients with
   randomised search values.
3. `stream`: opens `-subscribers` SSE streams, runs background senders at the
   same time, and sends `-probes` tagged messages. Each probe is awaited with
   `/wait` (latency until the long poll answers) and looked up in every SSE
   stream (latency until the `message.created` event arrives). Also reports
   events delivered versus expected, `resync` events and lost probe events.

## Usage

The instance must already run. Provisioning needs an administrator whose
initial password was already changed in the UI. The tool then creates one
project per scenario, an SMTP credential and read tokens.

```sh
make loadtest LOADTEST_ARGS="-base-url http://127.0.0.1:8080 -smtp-addr 127.0.0.1:1025 \
  -admin-email admin@example.test -admin-password '...' \
  -database-url 'postgres://sandpost:...@127.0.0.1:5432/sandpost?sslmode=disable'"
```

Or without provisioning rights, against an existing project:
`-project ID -token <read token> -smtp-user U -smtp-pass S`.

Every flag also has an environment variable where it makes sense
(`LOADTEST_BASE_URL`, `LOADTEST_SMTP_ADDR`, `LOADTEST_ADMIN_EMAIL`,
`LOADTEST_ADMIN_PASSWORD`, `LOADTEST_TOKEN`, `LOADTEST_SMTP_USER`,
`LOADTEST_SMTP_PASS`, `LOADTEST_DATABASE_URL`).

| flag | default | meaning |
| --- | --- | --- |
| `-base-url` | `http://127.0.0.1:8080` | HTTP base URL |
| `-smtp-addr` | `127.0.0.1:1025` | SMTP host:port |
| `-admin-email`, `-admin-password` | | provisioning account |
| `-project`, `-token`, `-smtp-user`, `-smtp-pass` | | use an existing project, no provisioning |
| `-database-url` | | enables fast SQL seeding (without it the seed goes through SMTP, much slower) |
| `-scenarios` | `ingest,query,stream` | which scenarios to run |
| `-duration` | `30s` | length of ingest and stream |
| `-concurrency` | `16` | SMTP senders (also the background load of stream) |
| `-attachment-kb` | `16` | attachment size |
| `-seed-count` | `100000` | messages seeded for query |
| `-requests`, `-query-concurrency` | `300`, `4` | requests per query operation, clients |
| `-subscribers`, `-probes` | `10`, `50` | SSE streams, wait probes |
| `-target-ingest` | `200` | msgs/s target |
| `-target-p95` | `500ms` | p95 target of every query operation |
| `-json` | | also write the results as JSON |
| `-fail-on-miss` | `false` | exit 1 when a target is missed |

The PRD gives no numbers beyond "hundreds of messages per second" and
"responsive with 100k messages", so the two targets above are assumptions you
can change with flags.

Notes on what is measured:

- SQL seeding uses `generate_series` with the shape of the generated messages
  (500 senders, 1000 customers, 8 subject categories, a unique `ref<N>x` in the
  body, one recipient and an attachment row on every third message). The `raw`
  column is about 4 KiB there, not the 16 KiB+ of a real ingest. Seeding by SMTP
  (`-seed-via smtp`) stores the real thing.
- The server refuses more than 10 parallel SMTP authentications per client
  address (failed or in flight). The senders therefore ramp up their
  connections 15 ms apart. A CI job that opens many connections at once from
  one address will see `454 Too many authentication failures`.
- The server caps concurrent SSE streams plus wait polls at 10 per token. The
  tool mints one token per 10 subscribers plus one for the probes.
- Client, server and Postgres normally share one machine when run locally. Say
  so when you publish numbers, and record the hardware below.

## Results template

```
Date:
Commit:
Hardware: <CPU, cores, RAM, OS>; Postgres <version>, shared_buffers=, synchronous_commit=,
          <docker VM CPUs/RAM if applicable>; client/server/db on <same|separate> host(s)
Command:

Ingest (c=16, 30s, 16 KiB attachment): msgs/s=  p50=  p95=  p99=  errors=
Query (100k messages in one project, 4 clients):
  operation                          p50   p95   p99
  native list first page
  native list deep cursor
  native search from / subject / body
  compat list first page / deep offset
  compat search from / subject / free text
  native / compat message get
Stream (10 SSE, 16 background senders): wait p95=  sse p95=  lost=  resync=
Targets missed:
```
