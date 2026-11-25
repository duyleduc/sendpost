#!/bin/sh
# Runs before files are unpacked (deb preinst, rpm %pre). Idempotent.
set -e

getent group sandpost >/dev/null 2>&1 || groupadd --system sandpost

if ! getent passwd sandpost >/dev/null 2>&1; then
	shell=/usr/sbin/nologin
	[ -x "$shell" ] || shell=/sbin/nologin
	useradd --system --gid sandpost --no-create-home \
		--home-dir /nonexistent --shell "$shell" \
		--comment "Sandpost mail sandbox" sandpost
fi
exit 0
