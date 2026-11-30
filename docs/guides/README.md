# Sandpost guides

Start with the quickstart if you are new. The other guides cover one topic each.

| Guide | Read it when |
|---|---|
| [quickstart.md](quickstart.md) | you want a running instance and a test message in about five minutes |
| [concepts.md](concepts.md) | you need the meaning of projects, credentials, roles, capture and delivery |
| [docker-and-compose.md](docker-and-compose.md) | you run the container image or the compose stack |
| [packages.md](packages.md) | you install from a Debian or RHEL style package (planned, see the banner in that file) |
| [reverse-proxy-and-tls.md](reverse-proxy-and-tls.md) | you put the UI behind nginx or Caddy, or you want TLS on SMTP |
| [ci-usage.md](ci-usage.md) | your tests wait for mail, extract links or codes, or use the GitHub Action |
| [security-model.md](security-model.md) | you review the deployment, handle secrets, or rotate `SECRET_KEY` |
| [operations.md](operations.md) | you back up, clean up, monitor, upgrade or troubleshoot a running instance |

Related reference documents:

- [../reference/](../reference/configuration.md): configuration, command line, access control, delivery policy and search syntax.
- [../openapi.yaml](../openapi.yaml): the native API under `/_/api/v1`.
- [../MAILPIT_MIGRATION.md](../MAILPIT_MIGRATION.md) and [../MAILPIT_COMPATIBILITY.md](../MAILPIT_COMPATIBILITY.md): moving from a per-project Mailpit.
- [../ARCHITECTURE.md](../ARCHITECTURE.md) and [../PRD.md](../PRD.md): design decisions.
- [examples/](https://github.com/duyleduc/sendpost/tree/main/examples): Jest, pytest and Playwright examples.

Sandpost commands and environment variables in these guides match the code in `cmd/sandpost` and `internal/config`. Examples that use tools outside the repository (nginx, Caddy, pg_dump, openssl, Python) are standard usage of those tools. The package guide describes a layout that is not built yet and says so.
