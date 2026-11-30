# Sandpost

Self-hosted email capture and safe delivery for development, staging and CI. One Go binary, a Svelte UI and Postgres.

Your apps send mail through an authenticated SMTP port. Sandpost stores it, shows it live to your team, lets your tests wait for it, and, only if you decide so, delivers it for real to an allowlist.

![A captured message in the Sandpost inbox](images/message.png)

## Start here

- New to Sandpost: the [quickstart](guides/quickstart.md) gets a running instance and a test message in about five minutes.
- Want the model first: [concepts](guides/concepts.md) explains projects, credentials, roles, capture and delivery.
- Running it for a team: [Docker and Compose](guides/docker-and-compose.md), [reverse proxy and TLS](guides/reverse-proxy-and-tls.md), [operations](guides/operations.md).
- Testing with mail: the [CI guide](guides/ci-usage.md) covers `sandpost wait`, `sandpost extract` and the GitHub Action.
- Coming from Mailpit: [migration](MAILPIT_MIGRATION.md) and the [compatibility matrix](MAILPIT_COMPATIBILITY.md).

## Reference

- [Configuration](reference/configuration.md): every environment variable.
- [Command line](reference/cli.md): `serve`, `migrate`, `admin`, `wait`, `extract`, exit codes.
- [Access control](reference/access-control.md): roles, sessions, API tokens, audit log.
- [Messages and search](reference/messages.md): search syntax, tag rules, comments, live updates.
- [Delivery policy](reference/delivery-policy.md): relay, allowlist, redirect, manual release.
- [Native API](openapi.yaml): the OpenAPI description of `/_/api/v1`.

## Project

Sandpost is MIT licensed and developed in the open at [github.com/duyleduc/sendpost](https://github.com/duyleduc/sendpost). Design decisions are in the [architecture](ARCHITECTURE.md) and [product requirements](PRD.md). Report vulnerabilities as described in [SECURITY.md](https://github.com/duyleduc/sendpost/blob/main/SECURITY.md).
