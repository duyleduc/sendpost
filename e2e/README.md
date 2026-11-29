# Sandpost E2E suite

Playwright journeys that drive the real UI of the real image, built from this checkout and started
with `deploy/docker-compose.yml`. They cover what API tests cannot: the browser, the SSE stream, native
dialogs and the preview sandbox. Keep it to a handful of journeys.

## Run

```sh
make e2e                        # build, start the stack, run, always tear down
make e2e E2E_ARGS="--headed"    # extra Playwright arguments
```

Needs Docker, Node 20 or newer and `openssl`. `make e2e` installs the dependencies (`npm ci`) and
Chromium, then:

- starts a stack under its own compose project name (`sandpost-e2e`) with a fresh volume, random
  `SECRET_KEY`, random bootstrap admin password and free host ports, so it never touches `make dev`
  data or `deploy/.env`. Pin the ports with `E2E_HTTP_PORT`, `E2E_SMTP_PORT`, `E2E_PG_PORT`;
- waits in Playwright's global setup on `/readyz` and the SMTP greeting;
- runs the suite, then saves the stack logs to `e2e/logs/stack.log` and removes the stack and its volume,
  whether the tests passed or not.

Against a stack you started yourself (fresh database, `ADMIN_EMAIL` and `ADMIN_PASSWORD` set):

```sh
cd e2e && npm ci && npx playwright install chromium
E2E_BASE_URL=http://localhost:8080 E2E_SMTP_PORT=1025 \
E2E_ADMIN_EMAIL=... E2E_ADMIN_PASSWORD=... npx playwright test
```

The first journey consumes the bootstrap password, so a second run needs a fresh database.

## Journeys

| Spec | Proves |
| --- | --- |
| `bootstrap.spec.ts` | bootstrap login, the app stays closed until the forced password change, then opens |
| `credentials.spec.ts` | create a project and an SMTP credential in the UI, the shown secret sends mail on the real SMTP port |
| `live.spec.ts` | a message sent over SMTP appears in the open inbox over SSE, with no reload |
| `roles.spec.ts` | a viewer has no Settings or Audit link and a direct visit is refused |
| `delivery.spec.ts` | a policy that can send real mail asks for confirmation (cancel saves nothing). No transport is set up, nothing is sent |
| `sandbox.spec.ts` | a hostile HTML mail runs no script and loads no remote image in the preview |

The sandbox journey routes a probe host through a Playwright interceptor and asserts it was never
requested. A control navigation to the same host proves the interceptor sees traffic.

## Conventions

- One worker, no retries. A flaky test is fixed or deleted, never retried (`docs/TEST_STRATEGY.md`).
- No fixed sleeps. Wait for UI state (`[data-status="live"]` before sending, never `networkidle`, the
  SSE stream keeps the network busy) or poll an API.
- State is arranged through the API (`support/api.ts`), the UI is used for the behaviour under test.
  Every name is unique per run (`unique()`).
- Selectors are roles and labels first. The only `data-testid` added to `web/` is `env-snippet` on the
  credential snippet, because it is the only place the one-time secret is shown.
- The session cookie keeps its default `Secure` flag: Chromium accepts it on `http://localhost`.
- Never test a wrong password: failed logins are throttled per address and would affect later journeys.

## Debug a failure

`npx playwright show-report` opens the HTML report. Traces, screenshots and videos of failed tests are
kept in `test-results/` (uploaded by the `e2e` workflow on failure, together with `logs/stack.log`).
`npx playwright show-trace test-results/<test>/trace.zip` replays a trace.
