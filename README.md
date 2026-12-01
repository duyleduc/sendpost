# Sandpost

[![CI](https://github.com/duyleduc/sendpost/actions/workflows/ci.yml/badge.svg)](https://github.com/duyleduc/sendpost/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

**One email sandbox for all your projects, your team and your CI.** Self-hosted, with a Mailpit-compatible API.

Your apps send mail through an authenticated SMTP port, each project with its own credentials and its own inbox. Sandpost stores the mail, shows it live to the right people, lets your tests wait for it, and, only if you decide so, delivers it for real to an allowlist. Nothing leaves by accident. One Go binary, a Svelte UI and Postgres.

Status: pre-1.0, first release (0.1.0) not tagged yet. Expect breaking changes between minor versions until 1.0. See the [changelog](CHANGELOG.md).

![A captured message in the Sandpost inbox](docs/images/message.png)

## Why Sandpost

Tools like Mailpit are great for one developer on one machine. If you work on several apps, or share staging and CI with a team, you end up running one instance per project or reading everything in one mixed inbox. You then run into the same gaps: who may see which mail, how parallel test runs avoid each other's messages, and how to let a few real addresses receive mail without any risk of mailing customers. Sandpost runs once and covers those.

| | Sandpost | Mailpit |
|---|---|---|
| Several projects on one server | Yes, separate inbox and SMTP credentials per project | One inbox per instance |
| Users, roles and audit log | Viewer, member, owner, API tokens, audit log | Single shared access |
| Parallel CI runs | Run id keeps runs apart, `sandpost wait` and `extract` | Query the API yourself |
| Mailpit REST API | v1.31.6, scoped per project | Native |
| Storage | Postgres | SQLite, no external dependency |
| Footprint | Binary plus Postgres | Single binary |

Mailpit stays the lighter choice for a single developer on a single machine. Moving a project over only takes a new base URL and token, see [Moving from Mailpit](docs/MAILPIT_MIGRATION.md).

## Features

- **Capture.** Authenticated SMTP (AUTH PLAIN and LOGIN, STARTTLS or implicit TLS). Messages are parsed and stored with headers, attachments and extracted links.
- **Live inbox.** HTML rendered in a locked-down sandbox, text, raw source, headers and attachments. New mail appears without a reload. Full text search with `from:`, `to:`, `subject:`, `tag:` and date filters.
- **Projects and access control.** Per-project inboxes and SMTP credentials. Users, groups, viewer, member and owner roles, API tokens, and an audit log. A project you have no role on looks like it does not exist.
- **Built for CI.** `sandpost wait` and `sandpost extract` block until a message arrives, then print its verification link or one-time code. A run id keeps parallel runs apart. A GitHub Action and Jest, pytest and Playwright examples are included.
- **Safe delivery.** Off by default. An owner can add an SMTP relay with an allowlist or a redirect address. The envelope is rewritten, `Bcc` is never sent, and any doubt fails closed.
- **Mailpit-compatible API.** The Mailpit v1.31.6 REST API, scoped per project, so existing tests work after changing a base URL and a token. See the [compatibility matrix](docs/MAILPIT_COMPATIBILITY.md).
- **Simple to run.** One binary or one container, Postgres as the only dependency. Live updates use Postgres `LISTEN/NOTIFY`, so replicas need no extra broker.

## Quick start

You need Docker with the Compose plugin and `openssl`.

```sh
cp deploy/.env.example deploy/.env
# edit deploy/.env: set SECRET_KEY (openssl rand -hex 32), POSTGRES_PASSWORD, ADMIN_EMAIL, ADMIN_PASSWORD
docker compose -f deploy/docker-compose.yml --env-file deploy/.env up --build -d
curl -fsS http://localhost:8080/readyz
```

Open <http://localhost:8080>, sign in as the admin, create a project, then Settings, Create credential. Point your app at `localhost:1025` with that username and secret, and send a message. It shows up in the inbox right away.

The [quickstart guide](docs/guides/quickstart.md) walks through it with a test script and a troubleshooting table.

## Use it in CI

```sh
# the app under test sends mail with the header X-Run-Id: $SANDPOST_RUN_ID
export SANDPOST_URL=https://mail.example.test SANDPOST_PROJECT=3 SANDPOST_TOKEN=spp_...
CODE=$(sandpost extract --query 'to:me@example.test')   # waits, prints the one-time code
```

Exit codes tell a timeout (3) from a missing code (4). The [CI guide](docs/guides/ci-usage.md) covers the HTTP API, the GitHub Action and the [examples](examples/).

## Documentation

Browse the docs site at <https://duyleduc.github.io/sendpost/>, or read the same files here.

| | |
|---|---|
| [Guides](docs/guides/README.md) | quickstart, concepts, Docker and Compose, reverse proxy and TLS, CI, security model, operations |
| [Configuration](docs/reference/configuration.md) | every environment variable |
| [Command line](docs/reference/cli.md) | `serve`, `migrate`, `admin`, `wait`, `extract` |
| [Access control](docs/reference/access-control.md) | roles, sessions, tokens, audit log |
| [Delivery policy](docs/reference/delivery-policy.md) | relay, allowlist, redirect, manual release |
| [Native API](docs/openapi.yaml) | OpenAPI description of `/_/api/v1` |
| [Moving from Mailpit](docs/MAILPIT_MIGRATION.md) | migration steps |
| [Architecture](docs/ARCHITECTURE.md) | design decisions |

## Development

Requirements: Go (see `go.mod`), Docker, Node 22 or later.

```sh
make dev        # builds the UI, starts Postgres in Docker, runs migrations, serves on :8080 (SMTP :1025)
make test       # unit and integration tests (integration tests need Docker, or TEST_DATABASE_URL)
make lint
make web-check  # svelte-check; `cd web && npm test` runs the web unit and component tests
make openapi    # check docs/openapi.yaml against the routes and lint it
```

See [CONTRIBUTING.md](CONTRIBUTING.md) for the workflow and rules.

## Security

Please report vulnerabilities privately, as described in [SECURITY.md](SECURITY.md). The [security model](docs/guides/security-model.md) explains what Sandpost protects and what you must do yourself.

## License

MIT, see [LICENSE](LICENSE). Third party licenses are listed in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
