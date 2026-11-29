#!/bin/sh
# deb prerm: remove|upgrade|deconfigure, rpm %preun: 0 (erase) or 1 (upgrade).
# Only a real removal stops the service, an upgrade leaves it running.
set -e

case "$1" in
remove | deconfigure | 0)
	if command -v systemctl >/dev/null 2>&1 && [ -d /run/systemd/system ]; then
		systemctl stop sandpost.service sandpost-migrate.service 2>/dev/null || true
		systemctl disable sandpost.service 2>/dev/null || true
	fi
	;;
esac
exit 0
