# Using Sandpost in CI

A test that sends mail usually needs one of three things back: the message, a link from it, or a one-time code. Sandpost gives you the `wait` and `extract` commands for this, in three forms: the `sandpost` CLI (any CI system), the same commands in the HTTP API (any language), and a composite GitHub Action. The ready examples are in [examples/](https://github.com/duyleduc/sendpost/tree/main/examples): Jest, pytest and Playwright, each with a `ci.example.yml`.

## Setup

Create a project for the application under test, then create a project API token in its Settings, with scope `read`. A read token is enough for `wait` and `extract`. Store the token as a secret in your CI system. Create one project token per project, not per run.

The CLI reads its configuration from the environment, and flags override it:

| Variable | Flag | Meaning |
|---|---|---|
| `SANDPOST_URL` | `--server` | address of the server, for example `https://sandpost.example.com` |
| `SANDPOST_PROJECT` | `--project` | numeric project id |
| `SANDPOST_TOKEN` | none | the project token. Environment only, so it does not show in `ps` or in logs |
| `SANDPOST_RUN_ID` | `--run` | run id used to isolate this run (see below) |

If no run id is given, the CLI uses `GITHUB_RUN_ID`, then `CI_PIPELINE_ID`, `BUILDKITE_BUILD_ID` and `CIRCLE_WORKFLOW_ID`, in that order. `--run=` (with an empty value) turns run isolation off.

## Run isolation

Several CI runs can share one project. To keep one run from reading another run's mail, the application under test adds a header to every message, and the wait uses the same value:

- Application: send `X-Run-Id: <run id>` on the mail it sends.
- Wait: `sandpost wait --run <run id>`, or the same value in `SANDPOST_RUN_ID`.

A wait with a run id only sees messages that carry an `X-Run-Id` header with exactly that value, or a tag equal to the run id, or the tag `run:<id>`. The match is exact: there is no prefix matching. A run id is 1 to 100 bytes of UTF-8 without control characters and without leading or trailing spaces.

`GITHUB_RUN_ID` is the same when a workflow is re-run. In GitHub Actions, use `${{ github.run_id }}-${{ github.run_attempt }}` as the value for both the header and `SANDPOST_RUN_ID`, so that a re-run does not see the messages of the first attempt.

## The CLI

`sandpost wait` prints the id of each matching message, one per line.

```sh
sandpost wait --query 'subject:welcome' --timeout 60
sandpost wait --query 'to:me@example.test' --count 2 --timeout 45s --json
```

`wait` accepts `--query` (the inbox search syntax, see [messages and search](../reference/messages.md)), `--count` (1 to 50, default 1), `--timeout` (seconds, or a duration such as `45s`, from 0 to 120 seconds, default 30 seconds), `--after-id` (only messages with a larger id, useful to skip mail from an earlier step) and `--json`.

`sandpost extract` waits the same way, then prints one value from the first matching message: the first one-time code, or the first link when you ask for links.

```sh
CODE=$(sandpost extract --query 'to:me@example.test')
LINK=$(sandpost extract --link-contains /verify --run "$RUN")
sandpost extract --message 42 --code-pattern 'PIN: (\d{4})' --json
```

Flags for `extract`:

- `--message ID` reads that message instead of waiting for one.
- `--latest` takes the newest match instead of the oldest.
- `--print code` or `--print link` chooses what to print when both exist.
- `--link-contains TEXT` keeps only links that contain the text.
- `--code-pattern RE2` sets the pattern for the code. The first group is printed when there is one.
- `--all` prints every value, one per line.
- `--json` prints `message_id`, `value`, `links` and `codes`.

Only the value goes to stdout, and messages go to stderr, so `$(...)` captures just the value. Both commands print a warning on stderr when `SANDPOST_URL` is plain `http://` to a host other than localhost, because the token then crosses the network unencrypted.

Exit codes:

| Code | Meaning |
|---|---|
| 0 | matched, value printed |
| 1 | error: server unreachable, 401, 403, 404, 400, and so on |
| 2 | usage: missing configuration, bad flag or value |
| 3 | timeout: fewer than `--count` messages (`wait`), or no matching message (`extract`), before the timeout |
| 4 | `extract` only: the message has no code or link of the kind asked for |

An assignment such as `CODE=$(sandpost extract ...)` takes the exit status of the command. With `set -e`, a timeout (3) or a missing code (4) therefore stops the script, which is what you want. Without `set -e`, test `$?` yourself.

## Calling the API directly

The CLI is a client of two routes, so any HTTP client can do the same with a project token:

```sh
curl -fsS -H "Authorization: Bearer $SANDPOST_TOKEN" -H "X-Run-Id: $RUN" \
  "$SANDPOST_URL/_/api/v1/projects/$SANDPOST_PROJECT/wait?q=subject:welcome&timeout=60"
```

`GET /_/api/v1/projects/{pid}/wait` long-polls up to 120 seconds on the event bus. It answers with `timed_out` set when the wait ended without enough matches. `GET /_/api/v1/projects/{pid}/messages/{mid}/extract` returns the `links` and the one-time `codes` of one message. Both routes are in [../openapi.yaml](../openapi.yaml). The `$RUN` variable above stands for your run id.

Set client timeouts above 120 seconds for the wait request, and do not let a proxy buffer or time out a long poll (see [reverse-proxy-and-tls.md](reverse-proxy-and-tls.md)).

## GitHub Actions

The repository root contains a composite action, `sandpost-mail/sendpost@main` (the repository name used by the release workflow). It builds the CLI from its own checkout, so the CLI always matches the action version. There is no release binary to download yet. It needs a Linux or macOS runner, and Go is installed through `actions/setup-go` with the version in the action's `go.mod`.

```yaml
jobs:
  e2e:
    runs-on: ubuntu-latest
    env:
      SANDPOST_URL: ${{ vars.SANDPOST_URL }}
      SANDPOST_PROJECT: ${{ vars.SANDPOST_PROJECT }}
      SANDPOST_TOKEN: ${{ secrets.SANDPOST_TOKEN }}
      SANDPOST_RUN_ID: ${{ github.run_id }}-${{ github.run_attempt }}
    steps:
      - uses: actions/checkout@v4
      # Your test step. The application must send X-Run-Id with the value of
      # SANDPOST_RUN_ID, for example from the job environment.
      - run: ./run-tests.sh
      - uses: sandpost-mail/sendpost@main
        id: code
        with:
          command: extract
          query: subject:welcome
          print: code
```

`command` is `install` (the default, only puts the CLI on `PATH` for later steps), `wait` or `extract`. The step sets these outputs: `message-id` (the first matching message, or the message read by `extract`), `message-ids` (`wait` only, all matching ids, space separated), `value` (the code or link from `extract`, masked in the log when it is a code) and `json` (the CLI's `--json` output).

Inputs, with the CLI flag they map to: `server-url` (`--server`), `project` (`--project`), `token` (`SANDPOST_TOKEN`), `run-id` (`--run`), `query`, `count`, `timeout`, `after-id`, `message-id`, `print`, `link-contains`, `code-pattern` and `latest` (`"true"` for the newest match). `server-url`, `project` and `token` default to the job's `SANDPOST_URL`, `SANDPOST_PROJECT` and `SANDPOST_TOKEN`, as in the example above. A timeout fails the step.

The action was run locally against a real binary but has not been run on a GitHub runner in this repository.

## Examples

- [examples/jest](https://github.com/duyleduc/sendpost/tree/main/examples/jest): Jest tests with a helper that runs the CLI.
- [examples/pytest](https://github.com/duyleduc/sendpost/tree/main/examples/pytest): pytest tests, with `conftest.py` and a helper that runs the CLI.
- [examples/playwright](https://github.com/duyleduc/sendpost/tree/main/examples/playwright): Playwright tests that sign up and wait for the verification mail.

Each example includes a stand-in application that sends mail over SMTP with `X-Run-Id`, a helper, and a `ci.example.yml`. The examples are not in `.github/workflows/` on purpose: they are templates for your repository, not workflows of this one.

## Limits

- `wait` and `extract` look at the messages of one project only.
- The CLI does not retry on connection errors. Put a retry around it in your pipeline if the network is unreliable.
- A run filter on a large project scans the messages newer than `--after-id`, because the header match is not indexed. This is fine for CI projects. Use `--after-id` to keep the scan small.
- Sandpost has no message retention yet, so old messages stay until you delete them (see [operations.md](operations.md)).
