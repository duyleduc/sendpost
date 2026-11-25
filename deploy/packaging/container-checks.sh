#!/bin/sh
# Runs inside a clean container, started by test-install.sh.
# Usage: container-checks.sh deb|rpm PACKAGE_PATH VERSION
set -eu
kind="$1"; pkg="$2"; version="$3"
fail() { echo "FAIL: $*" >&2; exit 1; }
ok() { echo "ok: $*"; }

cp "$pkg" "/tmp/sandpost.$kind"
if [ "$kind" = deb ]; then
	export DEBIAN_FRONTEND=noninteractive
	apt-get update -qq >/dev/null
	apt-get install -y -qq util-linux systemd >/dev/null 2>&1 || apt-get install -y -qq util-linux >/dev/null
	apt-get install -y -qq /tmp/sandpost.deb
else
	dnf install -y -q /tmp/sandpost.rpm
	command -v runuser >/dev/null || dnf install -y -q util-linux
fi
ok "package installed"

getent passwd sandpost >/dev/null || fail "user sandpost missing"
getent group sandpost >/dev/null || fail "group sandpost missing"
[ "$(id -gn sandpost)" = sandpost ] || fail "primary group of sandpost"
case "$(getent passwd sandpost | cut -d: -f7)" in
*nologin) ;;
*) fail "sandpost has a login shell" ;;
esac
ok "system user and group"

for u in sandpost.service sandpost-migrate.service; do
	[ -f "/usr/lib/systemd/system/$u" ] || fail "$u missing"
done
grep -q '^EnvironmentFile=/etc/sandpost/sandpost.env' /usr/lib/systemd/system/sandpost.service || fail "EnvironmentFile"
grep -q '^User=sandpost' /usr/lib/systemd/system/sandpost.service || fail "User=sandpost"
if command -v systemd-analyze >/dev/null 2>&1; then
	out="$(systemd-analyze verify /usr/lib/systemd/system/sandpost.service /usr/lib/systemd/system/sandpost-migrate.service 2>&1 || true)"
	# Ignore noise from the container itself, fail on problems in our units.
	if echo "$out" | grep -i 'sandpost' | grep -iv 'postgresql.service' | grep -i 'unknown\|failed\|invalid\|not executable\|bad'; then
		fail "systemd-analyze verify"
	fi
	ok "systemd-analyze verify"
fi
ok "unit files"

[ "$(stat -c '%a %U:%G' /etc/sandpost/sandpost.env)" = "600 sandpost:sandpost" ] ||
	fail "env file is $(stat -c '%a %U:%G' /etc/sandpost/sandpost.env), want 600 sandpost:sandpost"
[ "$(stat -c '%a' /etc/sandpost)" = 750 ] || fail "/etc/sandpost mode"
ok "env file 0600 sandpost:sandpost"

# The binary runs and carries the release version.
sandpost help >/dev/null || fail "sandpost help"
grep -aq -- "$version" /usr/bin/sandpost || fail "version $version not stamped into the binary"
if v="$(sandpost --version 2>&1)"; then
	echo "$v" | grep -q -- "$version" || fail "sandpost --version printed: $v"
	ok "sandpost --version: $v"
else
	echo "note: sandpost has no --version flag yet, checked the stamped string instead"
fi
ok "binary runs and is stamped $version"

# Nothing may be enabled or started by the package.
if [ -d /run/systemd/system ]; then
	systemctl is-enabled sandpost.service >/dev/null 2>&1 && fail "service enabled by the package"
	systemctl is-active sandpost.service >/dev/null 2>&1 && fail "service started by the package"
fi

# The service user can read the config, and the default (empty SECRET_KEY) refuses to start.
out="$(runuser -u sandpost -- env SANDPOST_CONFIG_FILE=/etc/sandpost/sandpost.env sandpost serve 2>&1 || true)"
echo "$out" | grep -q 'SECRET_KEY' || fail "default config did not complain about SECRET_KEY: $out"
echo "$out" | grep -qi 'readable by other users\|permission denied' && fail "config unreadable for sandpost: $out"
ok "default config refuses to start without SECRET_KEY"

# noreplace: a local edit survives a reinstall.
echo '# local edit' >>/etc/sandpost/sandpost.env
if [ "$kind" = deb ]; then
	apt-get install -y -qq --reinstall -o Dpkg::Options::=--force-confold /tmp/sandpost.deb >/dev/null
else
	dnf reinstall -y -q /tmp/sandpost.rpm >/dev/null
fi
grep -q '^# local edit' /etc/sandpost/sandpost.env || fail "local edit to the env file was overwritten"
[ "$(stat -c '%a %U:%G' /etc/sandpost/sandpost.env)" = "600 sandpost:sandpost" ] || fail "env file mode after reinstall"
ok "config survives reinstall"

# Removal keeps the config and user, purge (deb) removes them.
if [ "$kind" = deb ]; then
	apt-get remove -y -qq sandpost >/dev/null
	[ ! -e /usr/bin/sandpost ] || fail "binary left after remove"
	[ -f /etc/sandpost/sandpost.env ] || fail "config removed by remove"
	getent passwd sandpost >/dev/null || fail "user removed by remove"
	apt-get purge -y -qq sandpost >/dev/null
	[ ! -e /etc/sandpost ] || fail "config left after purge"
	getent passwd sandpost >/dev/null && fail "user left after purge"
else
	dnf remove -y -q sandpost
	[ ! -e /usr/bin/sandpost ] || fail "binary left after remove"
	getent passwd sandpost >/dev/null || fail "user removed by remove"
fi
ok "remove"
