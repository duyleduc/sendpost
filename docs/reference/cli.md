# Command line

`sandpost serve`, `sandpost migrate [up|down|status]` (up also applies River's job queue migrations, down only rolls back Sandpost's own), `sandpost admin`, `sandpost version`, `sandpost healthcheck`, and the CI helpers `sandpost wait` and `sandpost extract`.

## CI helpers (`sandpost wait`, `sandpost extract`)

They talk to the HTTP API with a project token, so they run anywhere (no database access). Configuration comes from the environment, flags override it:

| Variable | Flag | Meaning |
|---|---|---|
| `SANDPOST_URL` | `--server` | server address |
| `SANDPOST_PROJECT` | `--project` | numeric project id |
| `SANDPOST_TOKEN` | none | project API token, scope `read` is enough (environment only, so it stays out of `ps` and logs) |
| `SANDPOST_RUN_ID` | `--run` | run id, then `GITHUB_RUN_ID`, `CI_PIPELINE_ID`, `BUILDKITE_BUILD_ID`, `CIRCLE_WORKFLOW_ID`; `--run=` turns the filter off |

```sh
sandpost wait --query 'subject:welcome' --timeout 60          # prints the message id(s), one per line
CODE=$(sandpost extract --query 'to:me@example.test')          # waits, prints the first one-time code
LINK=$(sandpost extract --link-contains /verify --run "$RUN")  # first link containing /verify
sandpost extract --message 42 --code-pattern 'PIN: (\d{4})' --json
```

`wait` accepts `--query`, `--count` (1 to 50), `--timeout` (seconds or a duration such as `45s`, 0 to 120s, default 30s), `--after-id` and `--json`. `extract` waits like `wait` (and reads the oldest match, `--latest` the newest) unless `--message ID` is given, then prints the first code, or the first link when `--link-contains` is set without `--code-pattern` (`--print code|link` forces it, `--all` prints every value, `--json` prints `message_id`, `value`, `links` and `codes`). Only the value goes to stdout, messages go to stderr. Both print a warning on stderr when `SANDPOST_URL` is plain `http://` to a host other than localhost, since the token then crosses the network unencrypted.

| Exit | Meaning |
|---|---|
| 0 | matched, value printed |
| 1 | error (server unreachable, 401, 403, 404, 400, ...) |
| 2 | usage (missing configuration, bad flag or value) |
| 3 | timeout: fewer than `count` messages (`wait`) or none (`extract`) before the timeout |
| 4 | `extract`: the message has no such code or link |

Use the same run id for the application under test (header `X-Run-Id`) and the CLI. `GITHUB_RUN_ID` is identical for a re-run of a workflow, so in GitHub Actions set `SANDPOST_RUN_ID: ${{ github.run_id }}-${{ github.run_attempt }}` on the job and send that same value as the header.

The [CI guide](../guides/ci-usage.md) covers the HTTP API form, the GitHub Action and ready to copy examples for Jest, pytest and Playwright.

## Account recovery (`sandpost admin`)

Run on the server with direct database access (`DATABASE_URL` and `SECRET_KEY`, loaded like `serve`), with Docker Compose `docker compose -f deploy/docker-compose.yml --env-file deploy/.env exec app /sandpost admin ...` (add `-T` when piping a password with `--password-stdin`). This is how a locked out last administrator recovers.

| Command | Effect |
|---|---|
| `sandpost admin list-users` | list users (id, email, admin, disabled, must change password) |
| `sandpost admin create-admin <email> [--name N]` | create an administrator, password change required at first login |
| `sandpost admin reset-password <email>` | set a new password, require a change at next login, end all of the user's sessions and revoke all of the user's API tokens |
| `sandpost admin unlock <email>` | enable a disabled user (clears `disabled_at`) |
| `sandpost admin promote <email>` | make the user an administrator |

Passwords are read from a prompt without echo (asked twice), or from the first line of stdin with `--password-stdin`, never from arguments. Example: `printf '%s\n' "$NEW_PASSWORD" | sandpost admin reset-password a@example.com --password-stdin`. Every change is written to the audit log with no user actor and `"actor": "cli"` in its detail. Login rate limits are kept in memory only, so they are not stored in the database: restart the server to clear them.
