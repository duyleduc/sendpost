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

The embedded UI is built with SvelteKit (static adapter). The bundle contains the runtime parts of `svelte` and `@sveltejs/kit` (both MIT) and the small MIT helpers they import (such as `esm-env` and `clsx`). Everything else in `web/package-lock.json` (184 packages in all, checked: 168 MIT, 6 Apache-2.0, 2 ISC, 2 MIT-0, 2 BSD-3-Clause, 2 BSD-2-Clause, 1 CC0-1.0, 1 BlueOak-1.0.0) is a build or test tool and is not shipped. `aria-query` and `axobject-query` (Apache-2.0) are compile-time helpers of svelte and are not in the bundle.

## Test and tooling dependencies (not distributed)

`testcontainers-go` and its modules, `testify`, Docker client libraries (Apache-2.0 and MIT), OpenTelemetry (Apache-2.0), `gopsutil` (BSD-3-Clause). They are in `go.mod` but only linked into test binaries.

## Container image and archives

The container image is distroless static and carries the Go runtime (BSD-3-Clause, https://go.dev/LICENSE) and the base image's own notices (distroless, under `/usr/share/doc`). Release archives and the container image carry `LICENSE` and `THIRD_PARTY_NOTICES.md` (archives also `CHANGELOG.md`).

The complete inventory follows: Appendix A (Go), B (npm) and C (copyright notices of the Go modules in the binary).

## Appendix A: every Go module in the build graph

All modules reported by `go list -deps -test ./...` (84), whether they end up in the release binary ("Binary") or only in test binaries. License detected from the LICENSE file of each module.

| Module | Version | License | Binary |
|---|---|---|---|
| dario.cat/mergo | v1.0.2 | BSD-3-Clause | no |
| github.com/cenkalti/backoff/v4 | v4.3.0 | MIT | no |
| github.com/cention-sany/utf7 | v0.0.0-20170124080048-26cad61bd60a | BSD-3-Clause | yes |
| github.com/cespare/xxhash/v2 | v2.3.0 | MIT | yes |
| github.com/clipperhouse/displaywidth | v0.11.0 | MIT | yes |
| github.com/clipperhouse/uax29/v2 | v2.7.0 | MIT | yes |
| github.com/containerd/errdefs | v1.0.0 | Apache-2.0 | no |
| github.com/containerd/errdefs/pkg | v0.3.0 | Apache-2.0 | no |
| github.com/containerd/log | v0.1.0 | Apache-2.0 | no |
| github.com/containerd/platforms | v0.2.1 | Apache-2.0 | no |
| github.com/cpuguy83/dockercfg | v0.3.2 | MIT | no |
| github.com/distribution/reference | v0.6.0 | Apache-2.0 | no |
| github.com/docker/go-connections | v0.8.2 | Apache-2.0 | no |
| github.com/docker/go-units | v0.5.0 | Apache-2.0 | no |
| github.com/ebitengine/purego | v0.10.1 | Apache-2.0 | no |
| github.com/emersion/go-sasl | v0.0.0-20241020182733-b788ff22d5a6 | MIT | yes |
| github.com/emersion/go-smtp | v0.25.1 | MIT | yes |
| github.com/fatih/color | v1.19.0 | MIT | yes |
| github.com/felixge/httpsnoop | v1.1.0 | MIT | no |
| github.com/go-logr/logr | v1.4.4 | Apache-2.0 | no |
| github.com/go-logr/stdr | v1.2.2 | Apache-2.0 | no |
| github.com/goccy/go-json | v0.10.6 | MIT | yes |
| github.com/gogs/chardet | v0.0.0-20211120154057-b7413eaefb8f | MIT | yes |
| github.com/google/uuid | v1.6.0 | BSD-3-Clause | no |
| github.com/inbucket/html2text | v1.0.0 | MIT | yes |
| github.com/jackc/pgpassfile | v1.0.0 | MIT | yes |
| github.com/jackc/pgservicefile | v0.0.0-20240606120523-5a60cdf6a761 | MIT | yes |
| github.com/jackc/pgx/v5 | v5.11.0 | MIT | yes |
| github.com/jackc/puddle/v2 | v2.2.3 | MIT | yes |
| github.com/jhillyerd/enmime/v2 | v2.5.0 | MIT | yes |
| github.com/klauspost/compress | v1.20.2 | BSD-3-Clause | no |
| github.com/magiconair/properties | v1.8.10 | BSD-2-Clause | no |
| github.com/mattn/go-colorable | v0.1.14 | MIT | yes |
| github.com/mattn/go-isatty | v0.0.24 | MIT | yes |
| github.com/mattn/go-runewidth | v0.0.23 | MIT | yes |
| github.com/mfridman/interpolate | v0.0.2 | MIT | yes |
| github.com/moby/docker-image-spec | v1.3.1 | Apache-2.0 | no |
| github.com/moby/go-archive | v0.3.0 | Apache-2.0 | no |
| github.com/moby/moby/api | v1.56.1 | Apache-2.0 | no |
| github.com/moby/moby/client | v0.6.2 | Apache-2.0 | no |
| github.com/moby/patternmatcher | v0.6.1 | Apache-2.0 | no |
| github.com/moby/sys/sequential | v0.7.0 | Apache-2.0 | no |
| github.com/moby/sys/user | v0.4.1 | Apache-2.0 | no |
| github.com/moby/term | v0.5.2 | Apache-2.0 | no |
| github.com/olekukonko/cat | v0.0.0-20250911104152-50322a0618f6 | MIT | yes |
| github.com/olekukonko/errors | v1.3.0 | MIT | yes |
| github.com/olekukonko/ll | v0.1.8 | MIT | yes |
| github.com/olekukonko/tablewriter | v1.1.4 | MIT | yes |
| github.com/opencontainers/go-digest | v1.0.0 | Apache-2.0 | no |
| github.com/opencontainers/image-spec | v1.1.1 | Apache-2.0 | no |
| github.com/pkg/errors | v0.9.1 | BSD-2-Clause | yes |
| github.com/pressly/goose/v3 | v3.29.0 | MIT | yes |
| github.com/riverqueue/river | v0.49.0 | MPL-2.0 | yes |
| github.com/riverqueue/river/riverdriver | v0.49.0 | MPL-2.0 | yes |
| github.com/riverqueue/river/riverdriver/riverpgxv5 | v0.49.0 | MPL-2.0 | yes |
| github.com/riverqueue/river/rivershared | v0.49.0 | MPL-2.0 | yes |
| github.com/riverqueue/river/rivertype | v0.49.0 | MPL-2.0 | yes |
| github.com/sethvargo/go-retry | v0.5.0 | Apache-2.0 | yes |
| github.com/shirou/gopsutil/v4 | v4.26.6 | BSD-3-Clause | no |
| github.com/sirupsen/logrus | v1.10.2 | MIT | no |
| github.com/ssor/bom | v0.0.0-20170718123548-6386211fdfcf | MIT | yes |
| github.com/stretchr/testify | v1.12.1 | MIT | no |
| github.com/testcontainers/testcontainers-go | v0.44.0 | MIT | no |
| github.com/testcontainers/testcontainers-go/modules/postgres | v0.44.0 | MIT | no |
| github.com/tidwall/gjson | v1.19.0 | MIT | yes |
| github.com/tidwall/match | v1.2.0 | MIT | yes |
| github.com/tidwall/pretty | v1.2.1 | MIT | yes |
| github.com/tidwall/sjson | v1.2.5 | MIT | yes |
| github.com/tklauser/go-sysconf | v0.4.0 | BSD-3-Clause | no |
| go.opentelemetry.io/auto/sdk | v1.2.1 | Apache-2.0 | no |
| go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp | v0.72.0 | Apache-2.0 | no |
| go.opentelemetry.io/otel | v1.47.0 | Apache-2.0 | no |
| go.opentelemetry.io/otel/log | v1.47.0 | Apache-2.0 | no |
| go.opentelemetry.io/otel/metric | v1.47.0 | Apache-2.0 | no |
| go.opentelemetry.io/otel/trace | v1.47.0 | Apache-2.0 | no |
| go.uber.org/multierr | v1.11.0 | MIT | yes |
| go.yaml.in/yaml/v3 | v3.0.5 | MIT | no |
| golang.org/x/crypto | v0.58.0 | BSD-3-Clause | yes |
| golang.org/x/net | v0.62.0 | BSD-3-Clause | yes |
| golang.org/x/sync | v0.24.0 | BSD-3-Clause | yes |
| golang.org/x/sys | v0.49.0 | BSD-3-Clause | yes |
| golang.org/x/term | v0.47.0 | BSD-3-Clause | yes |
| golang.org/x/text | v0.43.0 | BSD-3-Clause | yes |

## Appendix B: every npm package in web/package-lock.json

184 packages, all build, test or compile-time tooling (the lockfile marks every entry as dev because the UI is a static build). Only the code of `svelte` and `@sveltejs/kit` runtime parts ends up in the served bundle.

| Package | Version | License |
|---|---|---|
| @adobe/css-tools | 4.5.0 | MIT |
| @asamuzakjp/css-color | 5.1.11 | MIT |
| @asamuzakjp/dom-selector | 7.1.1 | MIT |
| @asamuzakjp/generational-cache | 1.0.1 | MIT |
| @asamuzakjp/nwsapi | 2.3.9 | MIT |
| @babel/code-frame | 7.29.7 | MIT |
| @babel/helper-validator-identifier | 7.29.7 | MIT |
| @babel/runtime | 7.29.10 | MIT |
| @bramus/specificity | 2.4.3 | MIT |
| @csstools/color-helpers | 6.1.2 | MIT-0 |
| @csstools/css-calc | 3.4.3 | MIT |
| @csstools/css-color-parser | 4.2.6 | MIT |
| @csstools/css-parser-algorithms | 4.0.2 | MIT |
| @csstools/css-syntax-patches-for-csstree | 1.1.15 | MIT-0 |
| @csstools/css-tokenizer | 4.0.2 | MIT |
| @esbuild/aix-ppc64 | 0.28.2 | MIT |
| @esbuild/android-arm | 0.28.2 | MIT |
| @esbuild/android-arm64 | 0.28.2 | MIT |
| @esbuild/android-x64 | 0.28.2 | MIT |
| @esbuild/darwin-arm64 | 0.28.2 | MIT |
| @esbuild/darwin-x64 | 0.28.2 | MIT |
| @esbuild/freebsd-arm64 | 0.28.2 | MIT |
| @esbuild/freebsd-x64 | 0.28.2 | MIT |
| @esbuild/linux-arm | 0.28.2 | MIT |
| @esbuild/linux-arm64 | 0.28.2 | MIT |
| @esbuild/linux-ia32 | 0.28.2 | MIT |
| @esbuild/linux-loong64 | 0.28.2 | MIT |
| @esbuild/linux-mips64el | 0.28.2 | MIT |
| @esbuild/linux-ppc64 | 0.28.2 | MIT |
| @esbuild/linux-riscv64 | 0.28.2 | MIT |
| @esbuild/linux-s390x | 0.28.2 | MIT |
| @esbuild/linux-x64 | 0.28.2 | MIT |
| @esbuild/netbsd-arm64 | 0.28.2 | MIT |
| @esbuild/netbsd-x64 | 0.28.2 | MIT |
| @esbuild/openbsd-arm64 | 0.28.2 | MIT |
| @esbuild/openbsd-x64 | 0.28.2 | MIT |
| @esbuild/openharmony-arm64 | 0.28.2 | MIT |
| @esbuild/sunos-x64 | 0.28.2 | MIT |
| @esbuild/win32-arm64 | 0.28.2 | MIT |
| @esbuild/win32-ia32 | 0.28.2 | MIT |
| @esbuild/win32-x64 | 0.28.2 | MIT |
| @exodus/bytes | 1.16.0 | MIT |
| @jridgewell/gen-mapping | 0.3.13 | MIT |
| @jridgewell/remapping | 2.3.5 | MIT |
| @jridgewell/resolve-uri | 3.1.2 | MIT |
| @jridgewell/sourcemap-codec | 1.6.0 | MIT |
| @jridgewell/trace-mapping | 0.3.31 | MIT |
| @napi-rs/lzma-linux-x64-gnu | 1.5.1 | MIT |
| @polka/url | 1.0.0-next.29 | MIT |
| @rollup/rollup-android-arm-eabi | 4.64.6 | MIT |
| @rollup/rollup-android-arm64 | 4.64.6 | MIT |
| @rollup/rollup-darwin-arm64 | 4.64.6 | MIT |
| @rollup/rollup-darwin-x64 | 4.64.6 | MIT |
| @rollup/rollup-freebsd-arm64 | 4.64.6 | MIT |
| @rollup/rollup-freebsd-x64 | 4.64.6 | MIT |
| @rollup/rollup-linux-arm-gnueabihf | 4.64.6 | MIT |
| @rollup/rollup-linux-arm-musleabihf | 4.64.6 | MIT |
| @rollup/rollup-linux-arm64-gnu | 4.64.6 | MIT |
| @rollup/rollup-linux-arm64-musl | 4.64.6 | MIT |
| @rollup/rollup-linux-loong64-gnu | 4.64.6 | MIT |
| @rollup/rollup-linux-loong64-musl | 4.64.6 | MIT |
| @rollup/rollup-linux-ppc64-gnu | 4.64.6 | MIT |
| @rollup/rollup-linux-ppc64-musl | 4.64.6 | MIT |
| @rollup/rollup-linux-riscv64-gnu | 4.64.6 | MIT |
| @rollup/rollup-linux-riscv64-musl | 4.64.6 | MIT |
| @rollup/rollup-linux-s390x-gnu | 4.64.6 | MIT |
| @rollup/rollup-linux-x64-gnu | 4.64.6 | MIT |
| @rollup/rollup-linux-x64-musl | 4.64.6 | MIT |
| @rollup/rollup-openbsd-x64 | 4.64.6 | MIT |
| @rollup/rollup-openharmony-arm64 | 4.64.6 | MIT |
| @rollup/rollup-win32-arm64-msvc | 4.64.6 | MIT |
| @rollup/rollup-win32-ia32-msvc | 4.64.6 | MIT |
| @rollup/rollup-win32-x64-gnu | 4.64.6 | MIT |
| @rollup/rollup-win32-x64-msvc | 4.64.6 | MIT |
| @standard-schema/spec | 1.1.0 | MIT |
| @sveltejs/acorn-typescript | 1.0.13 | MIT |
| @sveltejs/adapter-static | 3.0.11 | MIT |
| @sveltejs/kit | 2.70.4 | MIT |
| @sveltejs/load-config | 0.2.3 | MIT |
| @sveltejs/vite-plugin-svelte | 6.2.4 | MIT |
| @sveltejs/vite-plugin-svelte-inspector | 5.0.2 | MIT |
| @testing-library/dom | 10.4.2 | MIT |
| @testing-library/jest-dom | 7.0.1 | MIT |
| @testing-library/svelte | 5.4.2 | MIT |
| @testing-library/svelte-core | 1.1.3 | MIT |
| @types/aria-query | 5.0.4 | MIT |
| @types/chai | 5.2.3 | MIT |
| @types/cookie | 0.6.0 | MIT |
| @types/deep-eql | 4.0.2 | MIT |
| @types/estree | 1.0.9 | MIT |
| @vitest/mocker | 5.1.2 | MIT |
| @vitest/spy | 5.1.2 | MIT |
| acorn | 8.19.0 | MIT |
| ansi-regex | 5.0.1 | MIT |
| ansi-styles | 5.2.0 | MIT |
| aria-query | 5.3.0 | Apache-2.0 |
| aria-query | 5.3.1 | Apache-2.0 |
| assertion-error | 2.0.1 | MIT |
| axobject-query | 4.1.0 | Apache-2.0 |
| bidi-js | 1.1.0 | MIT |
| chai | 6.3.0 | MIT |
| chokidar | 4.0.3 | MIT |
| clsx | 2.1.1 | MIT |
| cookie | 0.6.0 | MIT |
| css-tree | 3.2.1 | MIT |
| css.escape | 1.5.1 | MIT |
| data-urls | 7.0.0 | MIT |
| decimal.js | 10.6.0 | MIT |
| deepmerge | 4.3.1 | MIT |
| dequal | 2.0.3 | MIT |
| devalue | 5.9.4 | MIT |
| dom-accessibility-api | 0.5.16 | MIT |
| dom-accessibility-api | 0.6.3 | MIT |
| entities | 8.1.0 | BSD-2-Clause |
| es-module-lexer | 2.3.2 | MIT |
| esbuild | 0.28.2 | MIT |
| esm-env | 1.2.2 | MIT |
| esrap | 2.4.0 | MIT |
| estree-walker | 3.0.3 | MIT |
| expect-type | 1.4.0 | Apache-2.0 |
| fdir | 6.5.0 | MIT |
| fsevents | 2.3.3 | MIT |
| html-encoding-sniffer | 6.0.0 | MIT |
| indent-string | 4.0.0 | MIT |
| is-potential-custom-element-name | 1.0.1 | MIT |
| is-reference | 3.0.3 | MIT |
| js-tokens | 4.0.0 | MIT |
| jsdom | 29.1.1 | MIT |
| kleur | 4.1.5 | MIT |
| locate-character | 3.0.0 | MIT |
| lru-cache | 11.5.3 | BlueOak-1.0.0 |
| lz-string | 1.5.0 | MIT |
| magic-string | 0.30.21 | MIT |
| magic-string | 1.4.5 | MIT |
| mdn-data | 2.27.1 | CC0-1.0 |
| min-indent | 1.0.1 | MIT |
| mri | 1.2.0 | MIT |
| mrmime | 2.0.1 | MIT |
| nanoid | 3.3.20 | MIT |
| obug | 2.2.1 | MIT |
| obug | 3.0.0 | MIT |
| parse5 | 8.0.1 | MIT |
| picocolors | 1.1.1 | ISC |
| picomatch | 4.0.7 | MIT |
| postcss | 8.5.30 | MIT |
| pretty-format | 27.5.1 | MIT |
| punycode | 2.3.1 | MIT |
| react-is | 17.0.2 | MIT |
| readdirp | 4.1.2 | MIT |
| redent | 3.0.0 | MIT |
| require-from-string | 2.0.2 | MIT |
| rollup | 4.64.6 | MIT |
| sade | 1.8.1 | MIT |
| saxes | 6.0.0 | ISC |
| set-cookie-parser | 3.1.3 | MIT |
| sirv | 3.0.2 | MIT |
| source-map-js | 1.2.2 | BSD-3-Clause |
| std-env | 4.3.0 | MIT |
| strip-indent | 3.0.0 | MIT |
| svelte | 5.57.2 | MIT |
| svelte-check | 4.7.6 | MIT |
| symbol-tree | 3.2.4 | MIT |
| tinybench | 6.2.5 | MIT |
| tinyexec | 1.4.0 | MIT |
| tinyglobby | 0.2.17 | MIT |
| tldts | 7.4.18 | MIT |
| tldts-core | 7.4.18 | MIT |
| totalist | 3.0.1 | MIT |
| tough-cookie | 6.0.2 | BSD-3-Clause |
| tr46 | 6.0.0 | MIT |
| typescript | 5.9.3 | Apache-2.0 |
| undici | 7.30.1 | MIT |
| vite | 7.3.7 | MIT |
| vitefu | 1.1.3 | MIT |
| vitest | 5.1.2 | MIT |
| w3c-xmlserializer | 5.0.0 | MIT |
| webidl-conversions | 8.0.1 | BSD-2-Clause |
| whatwg-mimetype | 5.0.0 | MIT |
| whatwg-url | 16.0.1 | MIT |
| why-is-node-running | 3.2.1 | MIT |
| xml-name-validator | 5.0.0 | Apache-2.0 |
| xmlchars | 2.2.0 | MIT |
| zimmerframe | 1.1.5 | MIT |

## Appendix C: copyright notices of the modules in the binary

Copied from the LICENSE file of each module (first copyright lines). Each license permits redistribution in source or binary form provided that this notice and the license conditions are kept; the full texts are in the module sources. MIT: https://opensource.org/license/mit, BSD-2-Clause: https://opensource.org/license/bsd-2-clause, BSD-3-Clause: https://opensource.org/license/bsd-3-clause, Apache-2.0: https://www.apache.org/licenses/LICENSE-2.0, MPL-2.0: https://www.mozilla.org/MPL/2.0/.

- `github.com/cention-sany/utf7` v0.0.0-20170124080048-26cad61bd60a
    Copyright (c) 2013 The Go-IMAP Authors. All rights reserved.
- `github.com/cespare/xxhash/v2` v2.3.0
    Copyright (c) 2016 Caleb Spare
- `github.com/clipperhouse/displaywidth` v0.11.0
    Copyright (c) 2025 Matt Sherman
- `github.com/clipperhouse/uax29/v2` v2.7.0
    Copyright (c) 2020 Matt Sherman
- `github.com/emersion/go-sasl` v0.0.0-20241020182733-b788ff22d5a6
    Copyright (c) 2016 emersion
- `github.com/emersion/go-smtp` v0.25.1
    Copyright (c) 2010 The Go Authors
    Copyright (c) 2014 Gleez Technologies
    Copyright (c) 2016 emersion
- `github.com/fatih/color` v1.19.0
    Copyright (c) 2013 Fatih Arslan
    COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER
- `github.com/goccy/go-json` v0.10.6
    Copyright (c) 2020 Masaaki Goshima
- `github.com/gogs/chardet` v0.0.0-20211120154057-b7413eaefb8f
    Copyright (c) 2012 chardet Authors
- `github.com/inbucket/html2text` v1.0.0
    Copyright (c) 2015 Jay Taylor
- `github.com/jackc/pgpassfile` v1.0.0
    Copyright (c) 2019 Jack Christensen
- `github.com/jackc/pgservicefile` v0.0.0-20240606120523-5a60cdf6a761
    Copyright (c) 2020 Jack Christensen
- `github.com/jackc/pgx/v5` v5.11.0
    Copyright (c) 2013-2021 Jack Christensen
- `github.com/jackc/puddle/v2` v2.2.3
    Copyright (c) 2018 Jack Christensen
- `github.com/jhillyerd/enmime/v2` v2.5.0
    Copyright (c) 2012-2016 James Hillyerd, All Rights Reserved
    COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER
- `github.com/mattn/go-colorable` v0.1.14
    Copyright (c) 2016 Yasuhiro Matsumoto
- `github.com/mattn/go-isatty` v0.0.24
    Copyright (c) Yasuhiro MATSUMOTO <mattn.jp@gmail.com>
- `github.com/mattn/go-runewidth` v0.0.23
    Copyright (c) 2016 Yasuhiro Matsumoto
- `github.com/mfridman/interpolate` v0.0.2
    Copyright (c) 2014-2017 Buildkite Pty Ltd
    Copyright (c) 2023 Michael Fridman
- `github.com/olekukonko/cat` v0.0.0-20250911104152-50322a0618f6
    Copyright (c) 2025 Oleku Konko
- `github.com/olekukonko/errors` v1.3.0
    Copyright (c) 2025 Oleku Konko
- `github.com/olekukonko/ll` v0.1.8
    Copyright (c) 2025 Oleku Konko
- `github.com/olekukonko/tablewriter` v1.1.4
    Copyright (C) 2014 by Oleku Konko
- `github.com/pkg/errors` v0.9.1
    Copyright (c) 2015, Dave Cheney <dave@cheney.net>
- `github.com/pressly/goose/v3` v3.29.0
    COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER
- `github.com/riverqueue/river` v0.49.0
    (c) under Patent Claims infringed by Covered Software in the absence of
- `github.com/riverqueue/river/riverdriver` v0.49.0
    (c) under Patent Claims infringed by Covered Software in the absence of
- `github.com/riverqueue/river/riverdriver/riverpgxv5` v0.49.0
    (c) under Patent Claims infringed by Covered Software in the absence of
- `github.com/riverqueue/river/rivershared` v0.49.0
    (c) under Patent Claims infringed by Covered Software in the absence of
- `github.com/riverqueue/river/rivertype` v0.49.0
    (c) under Patent Claims infringed by Covered Software in the absence of
- `github.com/sethvargo/go-retry` v0.5.0
          copyright notice that is included in or attached to the work
          copyright license to reproduce, prepare Derivative Works of,
          (c) You must retain, in the Source form of any Derivative Works
- `github.com/ssor/bom` v0.0.0-20170718123548-6386211fdfcf
    Copyright (c) 2017 Asher
- `github.com/tidwall/gjson` v1.19.0
    Copyright (c) 2016 Josh Baker
    COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER
- `github.com/tidwall/match` v1.2.0
    Copyright (c) 2016 Josh Baker
    COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER
- `github.com/tidwall/pretty` v1.2.1
    Copyright (c) 2017 Josh Baker
    COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER
- `github.com/tidwall/sjson` v1.2.5
    Copyright (c) 2016 Josh Baker
    COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER
- `go.uber.org/multierr` v1.11.0
    Copyright (c) 2017-2021 Uber Technologies, Inc.
- `golang.org/x/crypto` v0.58.0
    Copyright 2009 The Go Authors.
    copyright notice, this list of conditions and the following disclaimer
- `golang.org/x/net` v0.62.0
    Copyright 2009 The Go Authors.
    copyright notice, this list of conditions and the following disclaimer
- `golang.org/x/sync` v0.24.0
    Copyright 2009 The Go Authors.
    copyright notice, this list of conditions and the following disclaimer
- `golang.org/x/sys` v0.49.0
    Copyright 2009 The Go Authors.
    copyright notice, this list of conditions and the following disclaimer
- `golang.org/x/term` v0.47.0
    Copyright 2009 The Go Authors.
    copyright notice, this list of conditions and the following disclaimer
- `golang.org/x/text` v0.43.0
    Copyright 2009 The Go Authors.
    copyright notice, this list of conditions and the following disclaimer
