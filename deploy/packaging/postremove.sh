#!/bin/sh
# deb postrm: remove|purge|upgrade|..., rpm %postun: 0 (erase) or 1 (upgrade).
# The user and /etc/sandpost stay on remove. A deb purge deletes the user and
# the config directory. The database is never touched.
set -e

if command -v systemctl >/dev/null 2>&1 && [ -d /run/systemd/system ]; then
	systemctl daemon-reload || true
fi

case "$1" in
purge)
	rm -rf /etc/sandpost 2>/dev/null || true
	if getent passwd sandpost >/dev/null 2>&1; then
		userdel sandpost 2>/dev/null || true
	fi
	if getent group sandpost >/dev/null 2>&1; then
		groupdel sandpost 2>/dev/null || true
	fi
	;;
esac
exit 0
