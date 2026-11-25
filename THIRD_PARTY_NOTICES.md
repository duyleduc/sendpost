# Third-party notices

Sandpost is released under the MIT License (see `LICENSE`). It is built from the third-party software listed below, which keeps its own licenses. The full license text of each component is in its source repository and in the Go module cache (`go mod download`), and travels with the module source. Versions are those of `go.mod` and `web/package-lock.json` at release time.

Licenses found: MIT, BSD-2-Clause, BSD-3-Clause, Apache-2.0 and MPL-2.0 (River only). No GPL, LGPL or AGPL component is present. All of them can be redistributed inside an MIT-licensed binary.

## River (MPL-2.0)

Sandpost uses River, a Postgres-backed job queue, for delivery jobs.

- Project: https://github.com/riverqueue/river
- Version: v0.49.0, **used unmodified**, as a Go module dependency (no fork, no patch, no vendored copy)
- License: Mozilla Public License 2.0, https://www.mozilla.org/MPL/2.0/
- Source code of the exact version linked into the Sandpost binaries and container image: https://github.com/riverqueue/river/tree/v0.49.0 (Go module proxy: `go mod download github.com/riverqueue/river@v0.49.0`)

Modules of the River project linked into Sandpost, all v0.49.0 and MPL-2.0:

- `github.com/riverqueue/river`
- `github.com/riverqueue/river/riverdriver`
- `github.com/riverqueue/river/riverdriver/riverpgxv5`
- `github.com/riverqueue/river/rivershared`
- `github.com/riverqueue/river/rivertype`

The Source Code Form of these files is made available under the MPL-2.0 at the location above. MPL-2.0 is a file-level copyleft: it applies to River's own files only, not to Sandpost, which stays MIT. If you modify a River file and distribute the result, those modified files must be made available under the MPL-2.0. Sandpost's own source is at https://github.com/sandpost-mail/sandpost.

## Go modules in the Sandpost binary

Modules whose packages are linked into `sandpost` (from `go list -deps ./cmd/...`), apart from River above. Test-only modules (testcontainers, testify and their Docker and OpenTelemetry dependencies) are not linked into release binaries.

| Module | Version | License |
|---|---|---|
| github.com/cention-sany/utf7 | v0.0.0-20170124080048-26cad61bd60a | BSD-3-Clause |
| github.com/cespare/xxhash/v2 | v2.3.0 | MIT |
| github.com/clipperhouse/displaywidth | v0.11.0 | MIT |
| github.com/clipperhouse/uax29/v2 | v2.7.0 | MIT |
| github.com/emersion/go-sasl | v0.0.0-20241020182733-b788ff22d5a6 | MIT |
| github.com/emersion/go-smtp | v0.25.1 | MIT |
| github.com/fatih/color | v1.19.0 | MIT |
| github.com/goccy/go-json | v0.10.6 | MIT |
| github.com/gogs/chardet | v0.0.0-20211120154057-b7413eaefb8f | MIT |
| github.com/inbucket/html2text | v1.0.0 | MIT |
| github.com/jackc/pgpassfile | v1.0.0 | MIT |
| github.com/jackc/pgservicefile | v0.0.0-20240606120523-5a60cdf6a761 | MIT |
| github.com/jackc/pgx/v5 | v5.11.0 | MIT |
| github.com/jackc/puddle/v2 | v2.2.3 | MIT |
| github.com/jhillyerd/enmime/v2 | v2.5.0 | MIT |
| github.com/mattn/go-colorable | v0.1.14 | MIT |
| github.com/mattn/go-isatty | v0.0.24 | MIT |
| github.com/mattn/go-runewidth | v0.0.23 | MIT |
| github.com/mfridman/interpolate | v0.0.2 | MIT |
| github.com/olekukonko/cat | v0.0.0-20250911104152-50322a0618f6 | MIT |
| github.com/olekukonko/errors | v1.3.0 | MIT |
| github.com/olekukonko/ll | v0.1.8 | MIT |
| github.com/olekukonko/tablewriter | v1.1.4 | MIT |
| github.com/pkg/errors | v0.9.1 | BSD-2-Clause |
| github.com/pressly/goose/v3 | v3.29.0 | MIT |
| github.com/sethvargo/go-retry | v0.5.0 | Apache-2.0 |
| github.com/ssor/bom | v0.0.0-20170718123548-6386211fdfcf | MIT |
| github.com/tidwall/gjson | v1.19.0 | MIT |
| github.com/tidwall/match | v1.2.0 | MIT |
| github.com/tidwall/pretty | v1.2.1 | MIT |
| github.com/tidwall/sjson | v1.2.5 | MIT |
| go.uber.org/multierr | v1.11.0 | MIT |
| golang.org/x/crypto | v0.58.0 | BSD-3-Clause |
| golang.org/x/net | v0.62.0 | BSD-3-Clause |
| golang.org/x/sync | v0.24.0 | BSD-3-Clause |
| golang.org/x/sys | v0.49.0 | BSD-3-Clause |
| golang.org/x/term | v0.47.0 | BSD-3-Clause |
| golang.org/x/text | v0.43.0 | BSD-3-Clause |

## Web UI

The embedded UI is built with SvelteKit (static adapter). The bundle contains the runtime of these packages, all MIT: `svelte`, `@sveltejs/kit`, `esm-env`, `devalue`, `cookie`, `set-cookie-parser`, `clsx`. Everything else in `web/package-lock.json` (184 packages in all, checked: 168 MIT, 6 Apache-2.0, 2 ISC, 2 MIT-0, 2 BSD-3-Clause, 2 BSD-2-Clause, 1 CC0-1.0, 1 BlueOak-1.0.0) is a build or test tool and is not shipped. `aria-query` and `axobject-query` (Apache-2.0) are compile-time helpers of svelte and are not in the bundle.

## Test and tooling dependencies (not distributed)

`testcontainers-go` and its modules, `testify`, Docker client libraries (Apache-2.0 and MIT), OpenTelemetry (Apache-2.0), `gopsutil` (BSD-3-Clause). They are in `go.mod` but only linked into test binaries.

## Container image and archives

The container image is distroless static and carries the Go runtime (BSD-3-Clause, https://go.dev/LICENSE) and the base image's own notices. Release archives contain `LICENSE`, `THIRD_PARTY_NOTICES.md` and `CHANGELOG.md`.
