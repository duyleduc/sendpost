# Operations

This guide covers running an instance over time: backups, cleanup, logs, health checks, upgrades and account recovery. PostgreSQL holds all of Sandpost's state, so most operations are database operations plus a restart.

The commands below are standard tool usage (`pg_dump`, `pg_restore`, `psql`, `curl`) or Sandpost commands from the repository. Nothing in this guide has been run against a live instance as part of writing it. Test the backup and restore once in a scratch environment before you rely on them.

## Backup

Back up two things together: the database, and `SECRET_KEY`. Without the key, the database still holds the mail, but every session, token and SMTP credential is unusable, and relay passwords cannot be decrypted (see [security-model.md](security-model.md)). Keep the key in your secret store, not next to the dump.

With compose, dump from the database container in the custom format, which `pg_restore` can read selectively:

```sh
docker compose -f deploy/docker-compose.yml --env-file deploy/.env exec -T db \
  pg_dump -U sandpost -Fc sandpost > sandpost-$(date +%F).dump
```

From a package install, use the `DATABASE_URL` of the configuration file:

```sh
pg_dump --format=custom --file=sandpost-$(date +%F).dump "$DATABASE_URL"
```

Take the dump while the instance runs. The dump is consistent on its own, and Sandpost does not need to be stopped.

Restore into an empty database owned by the Sandpost role, then start Sandpost. `serve` checks that the schema is current and refuses to start otherwise, so a dump from an older version needs `sandpost migrate up` before the service starts:

```sh
pg_restore --clean --if-exists --no-owner --dbname "$DATABASE_URL" sandpost-2026-11-01.dump
sandpost migrate up   # only when the dump comes from an older version
```

Run `sandpost migrate status` to see which migrations the database has applied.

## Cleanup (no retention yet)

Sandpost has no retention policy or quota yet. Messages stay until they are deleted, and the audit log is never trimmed. Use one of these recipes, from a cron job or a scheduled CI job.

API route (recommended, no database access needed). It uses the Mailpit-compatible search delete with a project token that has the `write` scope. The date is inclusive, and a query without a usable term is refused, so the call cannot delete a whole project by accident:

```sh
curl -fsS -X DELETE \
  -H "Authorization: Bearer $SANDPOST_TOKEN" \
  "$SANDPOST_URL/api/v1/search?query=before:2026-08-01"
```

The same call works on the project-scoped alias `$SANDPOST_URL/p/<slug>/api/v1/search?...` with a token that has a role on the project (see [../MAILPIT_COMPATIBILITY.md](../MAILPIT_COMPATIBILITY.md)). Run it once per project, or with one token per project.

SQL alternative, for one project. It removes the messages and their attachments, recipients, links, tags, comments and delivery rows, because those tables reference messages with `ON DELETE CASCADE`. Replace the project id and the interval:

```sql
DELETE FROM messages
WHERE project_id = 42
  AND received_at < now() - interval '90 days';
```

Expired sessions are removed by the application itself (best effort, during logins), so the `sessions` table needs no cleanup job.

After large deletes, PostgreSQL does not return disk space to the operating system until the table is rewritten. `VACUUM (ANALYZE) messages;` makes the space reusable, and `VACUUM FULL` returns it, at the cost of a lock.

Not verified: how a message whose delivery is still queued behaves when the message is deleted. Check the delivery state before a cleanup on projects that use delivery.

## Logs

Logs go to standard error. `LOG_LEVEL` sets the threshold (`debug`, `info`, `warn` or `error`, default `info`). `LOG_FORMAT` is `text` (default) or `json`. The compose stack sets `text` and does not pass `LOG_FORMAT` through, so change the compose override to get JSON there (see [docker-and-compose.md](docker-and-compose.md)).

```sh
docker compose -f deploy/docker-compose.yml --env-file deploy/.env logs -f app
journalctl -u sandpost -f      # package installs (planned unit name)
```

The startup entry shows the version, the listen addresses, whether TLS is on, the SMTP TLS mode, whether a bootstrap admin is configured, and the size and connection limits. It shows no secret values. Requests are logged through an access log. Sandpost has no metrics endpoint: monitor the health endpoints and alert on error lines in the logs.

## Health

Two unauthenticated endpoints on the HTTP listener:

| Path | Answer | Meaning |
|---|---|---|
| `/healthz` | `200 ok` | the process is serving HTTP |
| `/readyz` | `200 ready` | the database answered a ping within 2 seconds |
| `/readyz` | `503 database unavailable` | the database did not answer |

Use `/healthz` for a liveness check and `/readyz` for readiness or for an uptime monitor that should page on a database outage. Probe them through the proxy as well as directly, because a proxy error hides the upstream state.

The image has no shell or curl, so run the probe from outside the container (for example from the host or a monitoring agent). The `app` service in the compose file has no healthcheck of its own; only `db` has one.

## Shutdown

Sandpost stops on `SIGTERM` (or Ctrl-C). It ends the live event streams and the long polls at once, gives other HTTP requests up to 15 seconds to finish, and gives the delivery workers up to 20 seconds. A second signal stops it immediately. Docker's default stop timeout is 10 seconds, which is shorter than that, so give the `app` service more time, for example `stop_grace_period: 30s` in the compose override.

## Upgrade

1. Read the release notes and the changelog for the version you install. A changelog is produced from tags once the first release is cut.
2. Take a backup (see above).
3. Install the new version.
4. Run the migrations, then start the new version.

With compose, `up` runs the `migrate` service before `app`, so steps 3 and 4 are one command after you update the checkout:

```sh
git pull
docker compose -f deploy/docker-compose.yml --env-file deploy/.env up --build -d
```

Check that the new version is serving: `curl -fsS http://localhost:8080/readyz`, then sign in to the UI.

With packages, stop the service before the package upgrade and migrate with the new binary before you start it. See [packages.md](packages.md).

There is no documented downgrade. `sandpost migrate down` rolls back one migration, and it is meant for recovery. To go back to an older version, restore the backup you took before the upgrade and run that older version.

## Account recovery

The `sandpost admin` tasks use the database directly, so they run on the server, with `DATABASE_URL` and `SECRET_KEY` in the environment. With compose, run them in the `app` container:

```sh
docker compose -f deploy/docker-compose.yml --env-file deploy/.env exec app /sandpost admin list-users
docker compose -f deploy/docker-compose.yml --env-file deploy/.env exec app /sandpost admin create-admin --name "Ops" you@example.com
docker compose -f deploy/docker-compose.yml --env-file deploy/.env exec app /sandpost admin reset-password you@example.com
docker compose -f deploy/docker-compose.yml --env-file deploy/.env exec app /sandpost admin unlock you@example.com
docker compose -f deploy/docker-compose.yml --env-file deploy/.env exec app /sandpost admin promote you@example.com
```

| Task | Effect |
|---|---|
| `list-users` | list users with id, email, admin, disabled and must-change-password |
| `create-admin [--name N] <email>` | create an administrator, who must change the password at first login |
| `reset-password <email>` | set a new password, require a change at the next login, end every session and revoke every API token of that user |
| `unlock <email>` | enable a disabled user |
| `promote <email>` | make an existing user an administrator |

Passwords are read from a prompt without echo, which asks twice, or from the first line of stdin with `--password-stdin` (for `create-admin` and `reset-password`). They are never read from arguments. For a script:

```sh
printf '%s\n' "$NEW_PASSWORD" | docker compose -f deploy/docker-compose.yml --env-file deploy/.env exec -T app /sandpost admin reset-password you@example.com --password-stdin
```

Every change is written to the audit log with no user actor and `"actor": "cli"`.

Login rate limits are kept in memory. To clear them after a lockout, restart the service.

## Troubleshooting

| Symptom in the log or the UI | What it means and what to do |
|---|---|
| `check database schema` error, or `run "sandpost migrate up"` | the database schema is older than the binary. Run `sandpost migrate up` with the same configuration, then start the service |
| `SECRET_KEY is required`, `at least 32 bytes`, `too repetitive` | the key is missing or weak. Generate one with `openssl rand -hex 32`. Changing the key resets credentials, see [security-model.md](security-model.md) |
| `readable by other users` | the configuration file holds `SECRET_KEY` or `ADMIN_PASSWORD` and has group or other permissions. Run `chmod 600` on it |
| `/readyz` returns 503 | the database is down or unreachable from the app. Check `DATABASE_URL`, the network and the Postgres logs |
| SMTP `454` | too many failed logins from this address (10 in 5 minutes). It clears as the failures age out, or on a restart |
| SMTP `552` | the message is larger than `MAX_MESSAGE_BYTES` |
| SMTP `530` | the client sent mail without AUTH. Configure the client with the credential |
| Delivery says "password can not be decrypted" | `SECRET_KEY` changed. An owner must enter the relay password again |
| `sandpost wait` exits 3 | no matching message before the timeout. Check that the application sends mail to this project, that the run id header matches, and that the `--after-id` is not too high |
