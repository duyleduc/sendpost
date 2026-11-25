#!/bin/sh
# Runs after files are unpacked (deb postinst, rpm %post). Never starts or
# enables the service: the shipped config has no SECRET_KEY, and the schema must
# be migrated first. An upgrade never restarts it either, because serve exits
# while the schema is behind.
set -e

# Defence in depth, the package already sets these.
if [ -f /etc/sandpost/sandpost.env ]; then
	chown sandpost:sandpost /etc/sandpost/sandpost.env
	chmod 0600 /etc/sandpost/sandpost.env
fi

if command -v systemctl >/dev/null 2>&1 && [ -d /run/systemd/system ]; then
	systemctl daemon-reload || true
fi

# deb passes "configure" (plus the old version on upgrade), rpm passes 1 (install) or 2 (upgrade).
upgrade=0
case "$1" in
configure) [ -n "$2" ] && upgrade=1 ;;
2) upgrade=1 ;;
esac

if [ "$upgrade" -eq 1 ]; then
	cat <<'MSG'

Sandpost was upgraded. A running service was NOT restarted: the new version
refuses to start until the database schema is current. Back up the database,
apply the migrations, then restart:

  systemctl start sandpost-migrate
  systemctl restart sandpost

MSG
else
	cat <<'MSG'

Sandpost is installed but not started. Next steps:

  1. Edit /etc/sandpost/sandpost.env: set DATABASE_URL and SECRET_KEY (openssl rand -hex 32).
  2. Create the database and role in Postgres (for example: createuser sandpost; createdb -O sandpost sandpost).
  3. Apply the schema:   systemctl start sandpost-migrate
     (same as: sudo -u sandpost env SANDPOST_CONFIG_FILE=/etc/sandpost/sandpost.env sandpost migrate up)
  4. Start the service:  systemctl enable --now sandpost
  5. Check:              curl -fsS http://127.0.0.1:8080/readyz

After every upgrade run step 3 before restarting the service.

MSG
fi
exit 0
