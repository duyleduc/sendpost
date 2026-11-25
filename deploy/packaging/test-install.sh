#!/bin/sh
# Smoke test of the Linux packages in clean containers.
#
#   deploy/packaging/test-install.sh [--build] [DIST_DIR]
#
# Without --build it tests the packages already in DIST_DIR (default: dist/).
# --build first runs `goreleaser release --snapshot --clean` (goreleaser and the
# UI toolchain, see `make web`, must be installed). Requires docker. The package
# architecture matches the host (amd64 or arm64), use an arm64 runner or QEMU to
# test the other one. Override the image lists with DEB_IMAGES and RPM_IMAGES.
set -eu

DEB_IMAGES="${DEB_IMAGES:-debian:12 debian:13 ubuntu:22.04 ubuntu:24.04}"
RPM_IMAGES="${RPM_IMAGES:-rockylinux:9 fedora:latest}"

build=0
if [ "${1:-}" = "--build" ]; then
	build=1
	shift
fi
here="$(cd "$(dirname "$0")" && pwd)"
root="$(cd "$(dirname "$0")/../.." && pwd)"
dist="${1:-$root/dist}"

if [ "$build" -eq 1 ]; then
	(cd "$root" && goreleaser release --snapshot --clean)
fi
dist="$(cd "$dist" && pwd)"

# Both architectures must have been built, whatever the host can run.
for arch in amd64 arm64; do
	for ext in deb rpm; do
		ls "$dist"/sandpost_*_linux_"$arch"."$ext" >/dev/null 2>&1 ||
			{ echo "FAIL: no $ext for $arch in $dist" >&2; exit 1; }
	done
done

case "$(uname -m)" in
x86_64 | amd64) arch=amd64 ;;
aarch64 | arm64) arch=arm64 ;;
*) echo "unsupported host architecture $(uname -m)" >&2; exit 1 ;;
esac

# Goreleaser's snapshot version, stamped into the binary with -X main.version.
version="$(sed -n 's/.*"version": *"\([^"]*\)".*/\1/p' "$dist/metadata.json")"
[ -n "$version" ] || { echo "FAIL: no version in $dist/metadata.json" >&2; exit 1; }

failed=""
run() {
	image="$1" kind="$2"
	pkg="$(ls "$dist"/sandpost_*_linux_"$arch"."$kind")"
	echo "=== $image ($kind, $arch)"
	if docker run --rm -v "$dist":/dist:ro -v "$here":/pkg:ro "$image" sh /pkg/container-checks.sh "$kind" "/dist/$(basename "$pkg")" "$version"; then
		echo "PASS $image"
	else
		echo "FAILED $image" >&2
		failed="$failed $image"
	fi
}

for i in $DEB_IMAGES; do run "$i" deb; done
for i in $RPM_IMAGES; do run "$i" rpm; done

if [ -n "$failed" ]; then
	echo "failed images:$failed" >&2
	exit 1
fi
echo "all package checks passed"
