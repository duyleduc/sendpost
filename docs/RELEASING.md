# Releasing Sandpost

Versions follow [Semantic Versioning](https://semver.org/) and are computed from Conventional Commits by `.github/workflows/release-please.yml`: `feat` bumps minor, `fix` and `perf` bump patch, `!` or a `BREAKING CHANGE:` footer bumps major (minor while the version is 0.x). The workflow keeps a "chore(main): release X.Y.Z" pull request open. Merging it updates `CHANGELOG.md`, creates the `vX.Y.Z` tag and the GitHub Release. This needs the repository secret `RELEASE_PLEASE_TOKEN` (fine-grained PAT or GitHub App token, contents and pull-requests write), because a tag created with `GITHUB_TOKEN` does not trigger other workflows. Manual tagging below remains possible but must use a strict `vMAJOR.MINOR.PATCH[-prerelease]` name.

A release is a `v*` tag pushed to GitHub. The tag triggers `.github/workflows/release.yml`, which builds, publishes and attests everything. Nothing is published from a laptop.

## Before the tag

1. `main` is green: CI, CodeQL and the `govulncheck` job.
2. Run the gate locally: `make test-gate`, `make lint`, `make openapi`, `make web-check`, `cd web && npm test`.
3. `govulncheck ./...` reports nothing reachable, and `cd web && npm audit` is triaged (`--omit=dev` is useless here: the lockfile marks every package as dev, including the UI runtime). The open `@sveltejs/kit` advisories cover form actions, `reroute`, remote functions, adapter-node and prerendering, none of which the static SPA uses (checked in `web/src`).
4. Dry run the build: `goreleaser release --snapshot --clean`. Check that every archive contains `LICENSE`, `THIRD_PARTY_NOTICES.md` and `CHANGELOG.md` (needs the two `files:` entries in `.goreleaser.yaml`), and that the image has `/licenses/THIRD_PARTY_NOTICES.md`.
5. If `go.mod` changed since the last release, regenerate the dependency table of `THIRD_PARTY_NOTICES.md` and check for a new license. River must stay unmodified at the version named there; if the version changed, update the notice.
6. In `CHANGELOG.md`, for 0.1.0 replace `TBD` in the `[0.1.0]` heading with today's date. For later versions move the `Unreleased` content under a new dated version heading, and update the compare links at the bottom.
7. Commit (`docs: prepare vX.Y.Z`) and merge through a pull request.

## Tag

```
git switch main && git pull --ff-only
git tag -s v0.1.0 -m "v0.1.0"      # or -a if you do not sign tags
git push origin v0.1.0
```

Tags with a suffix (`v0.2.0-rc.1`) are published as pre-releases by GoReleaser. Never move or reuse a published tag, cut a new patch version instead.

## What the workflow does

- `binaries`: builds the UI, then GoReleaser builds Linux, macOS and Windows archives (amd64, arm64) and `checksums.txt`, and creates the GitHub Release with notes generated from commit messages (`feat`, `fix` and `perf` only). A build provenance attestation is signed over `checksums.txt`.
- `image`: builds and pushes `ghcr.io/sandpost-mail/sendpost` for linux/amd64 and linux/arm64 with tags `X.Y.Z` and `X.Y` (and `X` from v1), with SBOM and provenance, signs it with keyless cosign and attaches a build provenance attestation.

## After the workflow

1. Open the release page, check the archives, `checksums.txt` and notes. Paste the matching section of `CHANGELOG.md` at the top of the notes.
2. Verify the supply chain exactly as users will (commands also in `SECURITY.md`):

```
gh release download v0.1.0 --repo sandpost-mail/sendpost
gh attestation verify sandpost_0.1.0_linux_amd64.tar.gz --repo sandpost-mail/sendpost
sha256sum -c checksums.txt --ignore-missing
gh attestation verify oci://ghcr.io/sandpost-mail/sendpost:0.1.0 --repo sandpost-mail/sendpost
cosign verify ghcr.io/sandpost-mail/sendpost:0.1.0 \
  --certificate-identity-regexp '^https://github.com/sandpost-mail/sendpost/\.github/workflows/release\.yml@' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
```

3. Smoke test the image: run it with the compose file in `deploy/`, log in, send a mail over SMTP, see it in the UI, and check `/healthz` and `/readyz`.
4. Make the `ghcr.io` package public if the repository is public and it is not yet (Packages settings, first release only).

## Secrets and signing

The workflow needs no secret beyond the automatic `GITHUB_TOKEN`. Archives and images are signed keyless: GitHub's OIDC token (`id-token: write`) and Sigstore issue a short-lived certificate bound to the workflow file, so there is no key to store or rotate. The deb and rpm packages are signed with GPG only when the repository secrets `NFPM_GPG_KEY` (armored private key) and `NFPM_GPG_PASSPHRASE` exist, ideally in a protected `release` environment. Without them the packages are published unsigned and the workflow prints a notice. Publish the public key in `SECURITY.md` once a key exists.

## What is manual

- Deciding the version, editing and dating `CHANGELOG.md`, updating `THIRD_PARTY_NOTICES.md`.
- Creating and pushing the tag, and reviewing the generated release notes.
- Verifying attestations and the smoke test above.
- Making the container package public the first time.
- Announcing the release, and any package manager or documentation site update.

## If something goes wrong

- The workflow failed before the Release was created: fix, then re-run the failed jobs (same tag).
- A bad release was published: mark it as a pre-release or delete the GitHub Release and the image tags, then publish the next patch version. Do not force-move the tag, attestations are bound to the original commit.
- A vulnerability is found after release: follow `SECURITY.md`, publish a patched version and a GitHub security advisory.
