# Changelog

All notable changes to Sandpost are documented here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses [Semantic Versioning](https://semver.org/). While the major version is 0, minor releases may contain breaking changes.

## [Unreleased]

## [0.1.0] - TBD

First release. Set the date when the tag is cut (see `docs/RELEASING.md`). The sections follow the backlog milestones in `docs/BACKLOG.md`.

### Added

M0, project setup
- Go module `github.com/sandpost-mail/sandpost`, MIT license, contribution and conduct files.
- Configuration from environment variables with an optional `KEY=VALUE` file, structured `slog` logging, and the `serve`, `migrate` and `admin` subcommands.
- Postgres with pgx, goose migrations, sqlc and a Testcontainers test helper. docker-compose and Makefile for local development, and a seed script.

M1, capture core
- Authenticated SMTP listener (AUTH PLAIN and LOGIN, STARTTLS or implicit TLS, per-IP failure rate limit, message size cap) with server-generated, HMAC-stored project credentials.
- MIME ingest with enmime: transactional insert, link extraction, attachment metadata, tag rules by header or recipient.
- Full text search (tsvector and `pg_trgm`) with a query parser for sender, recipient, subject, tag, date and body.
- Live updates through Postgres `LISTEN/NOTIFY` and a server-sent events endpoint.
- Admin bootstrap on first boot through `ADMIN_EMAIL` and `ADMIN_PASSWORD`.
- Embedded SvelteKit UI: message list with live updates, detail view with a sandboxed HTML preview, text, source, headers, attachments and links, and project credential settings.

M2, access control
- Users, groups and per-project roles (viewer, member, owner) with instance administrators.
- Argon2id login, server-side sessions, CSRF protection, forced password change, user and project API tokens, and an audit log.
- Native API under `/_/api/v1` described by `docs/openapi.yaml`, checked against the routes in CI. A project scoped `authz` layer and cross-tenant tests for every endpoint.
- UI for login, users, groups, role assignment, tokens and audit. Admin recovery commands in the CLI.

M3, Mailpit-compatible API
- Mailpit v1.31.6 API on `/api/v1` and `/p/{slug}/api/v1`: list, search, get, raw, HTML, text, attachments, headers, delete, mark read and tags. Mailpit search syntax, `/view` pages, and a compatibility matrix and migration guide in `docs/`.

M4, delivery policy
- Opt-in outbound delivery through an SMTP or SES SMTP relay with TLS modes `starttls`, `implicit` and `none`, certificates always verified, and relay passwords encrypted with AES-GCM.
- Fail-closed policy engine: capture (default), allow and redirect modes, allowlists, recipient splitting, Bcc stripping, and `X-Original-*` headers. Manual release of a message to allowlisted addresses.
- Retries and per-recipient status through a Postgres-backed River queue (no Redis). Delivery settings and status in the UI. An end-to-end test with a trap relay shows that a misconfiguration sends nothing.

M5, CI helpers and collaboration
- Long-poll `wait` and `extract` (links and one-time codes) endpoints, and per-run isolation by `X-Run-Id`.
- `sandpost wait` and `sandpost extract` CLI commands, a composite GitHub Action, and Jest, Playwright and pytest examples.
- Message comments, permalinks and a project activity view.

M6, release readiness
- Distroless non-root container image for linux/amd64 and linux/arm64, health endpoints `/healthz` and `/readyz`.
- Release pipeline: GoReleaser archives for Linux, macOS and Windows (amd64, arm64) with checksums, signed build provenance attestations, and a keyless cosign signature, SBOM and provenance for the image.
- CI with lint, tests, `govulncheck`, CodeQL, dependency review and OpenSSF Scorecard. Security policy and community templates.
- `THIRD_PARTY_NOTICES.md` with the River (MPL-2.0) notice and the license of every shipped dependency.

### Changed

- `COOKIE_SECURE` defaults to `true` and the session cookie uses the `__Host-` prefix.
- Every key (sessions, CSRF, API tokens, SMTP credentials, signed URLs, relay secrets) is derived from `SECRET_KEY` in one place. `SECRET_KEY` needs at least 32 bytes.
- Startup fails fast on a stale database schema.

### Security

Hardening from the pre-release reviews and the 6.6 security pass:
- Login throttling: the failed-login limiter key is bounded, so an oversize email can no longer pin memory in the limiter.
- Authentication: `GET /info` requires auth, parallel login guesses are bounded, password changes and resets end other sessions and revoke tokens, and API token actions are attributed in the audit log.
- SMTP listener: connection cap, in-flight memory budget, recipient and line limits, plain-text AUTH refused unless TLS is off, trusted proxy handling for client addresses.
- Content serving: untrusted HTML is sandboxed by CSP and an iframe, only an allowlist of attachment types is shown inline, and everything else is an opaque download with `nosniff`.
- Delivery: `RELAY_DENY_CIDRS` for relay targets, rate-limited connection tests, relay responses sanitised, relay passwords never logged.
- Dependencies: `go-smtp` v0.25.1 (GO-2026-7029, a BDAT chunk lifted the command line limit), `klauspost/compress` v1.20.2 and `moby/go-archive` v0.3.0, plus `vitest` 5 for the web tooling. `govulncheck` reports no reachable vulnerability.

### Known limitations

- No Kubernetes or Helm support and no Prometheus metrics endpoint, by decision. Deployment is Docker, Compose and deb or rpm packages.
- The load test measured the Mailpit-compatible free text search above target at 100k messages in one project (about 6 s p95). See backlog 6.5.
- Running Mailpit's own client libraries against Sandpost (backlog 3.4) is only partly done.
- Editing or deleting comments, mentions and notifications are not implemented.

[Unreleased]: https://github.com/sandpost-mail/sendpost/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/sandpost-mail/sendpost/releases/tag/v0.1.0
