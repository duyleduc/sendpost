# Linux packages

> Planned layout. The `.deb` and `.rpm` packages are being built separately and are not in this repository yet (`.goreleaser.yaml` has no package section). Every path, name, unit and user below is the planned layout, and must be checked against the built package before this guide is published. Items marked "planned" are not verified.

Sandpost ships as one binary plus a systemd unit, for Debian and Ubuntu (`.deb`) and the RHEL family (`.rpm`). You provide PostgreSQL. Sandpost keeps its data in PostgreSQL, so the database and the configuration (which holds `SECRET_KEY`) are what to back up, see [operations.md](operations.md).

If you run containers, [docker-and-compose.md](docker-and-compose.md) is simpler.

## Planned file layout

| Path | Content | Planned mode and owner |
|---|---|---|
| `/usr/bin/sandpost` | the binary (`serve`, `migrate`, `admin`, `wait`, `extract`) | 0755, root |
| `/usr/lib/systemd/system/sandpost.service` | unit running `sandpost serve` as user `sandpost` (planned) | 0644, root |
| `/etc/sandpost/sandpost.env` | configuration, `KEY=VALUE` lines, read through `SANDPOST_CONFIG_FILE` | 0600, owner `sandpost` |

The system user `sandpost` is a system account with no login shell (planned). The config file must be owned by `sandpost` and must not be readable by group or others. Sandpost refuses to start with a file that holds `SECRET_KEY` or `ADMIN_PASSWORD` and is readable by others, and tells you to run `chmod 600`. Mode 0400 also passes.

## Install

Download the package for your release and install it with the local file path, so the package manager resolves its dependencies. The file names below are planned.

```sh
# Debian or Ubuntu
sudo apt install ./sandpost_<version>_amd64.deb

# RHEL, Rocky, Alma or Fedora
sudo dnf install ./sandpost-<version>.x86_64.rpm
```

Then continue with configuration, the database and the first start. The steps are in this order because `serve` refuses to run against a database that has no current schema.

## Configure

Create the configuration file as root, then give it to the service user. Planned: the package creates an empty or example file. Replace the values in brackets.

```sh
sudo install -m 0600 -o sandpost -g sandpost /dev/null /etc/sandpost/sandpost.env
sudo tee /etc/sandpost/sandpost.env >/dev/null <<'EOF'
DATABASE_URL=postgres://sandpost:<db-password>@<db-host>:5432/sandpost?sslmode=require
SECRET_KEY=<output of: openssl rand -hex 32>
HTTP_LISTEN=127.0.0.1:8080
SMTP_LISTEN=:1025
ADMIN_EMAIL=<you@example.com>
ADMIN_PASSWORD=<at least 12 characters>
EOF
```

`ADMIN_EMAIL` and `ADMIN_PASSWORD` only create the first administrator when no users exist, so you can remove them after the first sign in. Every setting is in the [configuration reference](../reference/configuration.md). Keep the file at 0600, since it holds `SECRET_KEY`.

Set `SMTP_TLS_MODE`, `TLS_CERT_FILE` and `TLS_KEY_FILE` in the same file when you need TLS on SMTP (see [reverse-proxy-and-tls.md](reverse-proxy-and-tls.md)). Keep `COOKIE_SECURE` at its default `true` once the UI is served over HTTPS.

## Database

Sandpost needs a PostgreSQL database that its user owns. The schema uses the `pg_trgm` extension, which the migrations create with `CREATE EXTENSION IF NOT EXISTS`, so the database owner needs the right to create it (it is a trusted extension on PostgreSQL 13 and later). The project tests against PostgreSQL 17. Other versions are not verified.

Live updates use `LISTEN/NOTIFY`. This needs a connection that stays with one session, so connect directly or through a session-mode pooler. A transaction-mode pooler is probably unsuitable (inferred from the design, not tested).

## Migrate and start

Run the migrations as the service user, with the same configuration file. `sudo` drops the environment, so pass the variable through `env`:

```sh
sudo -u sandpost env SANDPOST_CONFIG_FILE=/etc/sandpost/sandpost.env /usr/bin/sandpost migrate up
sudo systemctl enable --now sandpost
sudo systemctl status sandpost
curl -fsS http://127.0.0.1:8080/readyz
```

`migrate up` applies Sandpost's migrations and River's job queue tables. This guide assumes the package does not run migrations itself, so check the package scripts once they exist. Check the state with `migrate status`.

Start the service only after `migrate up` has succeeded for the version you install. `serve` checks the schema on start and refuses to run against a stale one, with a message that asks for `sandpost migrate up`.

Create the first administrator if you did not set `ADMIN_EMAIL` and `ADMIN_PASSWORD`:

```sh
sudo -u sandpost env SANDPOST_CONFIG_FILE=/etc/sandpost/sandpost.env /usr/bin/sandpost admin create-admin you@example.com
```

The command asks for the password on a terminal without echo. See [operations.md](operations.md) for the other `admin` tasks.

## Upgrade

Take a database backup first (see [operations.md](operations.md)). Then:

```sh
sudo systemctl stop sandpost
sudo apt install ./sandpost_<new-version>_amd64.deb      # or: sudo dnf install ./sandpost-<new-version>.x86_64.rpm
sudo -u sandpost env SANDPOST_CONFIG_FILE=/etc/sandpost/sandpost.env /usr/bin/sandpost migrate up
sudo systemctl start sandpost
```

Stopping first keeps the old process from running against a schema the new migrations change. There is no documented downgrade path. `migrate down` rolls back one migration and is meant for recovery, not for routine rollback. To return to an older version, install it and restore the backup you took before the upgrade.

## Logs and health

Logs go to the journal (planned unit name `sandpost`):

```sh
journalctl -u sandpost -f
```

Set `LOG_FORMAT=json` in the configuration file if your log collector expects JSON. Health endpoints are `/healthz` (process is up) and `/readyz` (database reachable), both on the HTTP listener. See [operations.md](operations.md).

## Uninstall

```sh
sudo systemctl disable --now sandpost
sudo apt remove sandpost           # or: sudo dnf remove sandpost
```

Planned: removing the package keeps `/etc/sandpost/sandpost.env` and the `sandpost` user. `apt purge` removes the configuration too. Neither command touches the PostgreSQL database. Drop it yourself with `DROP DATABASE` and `DROP ROLE` when you no longer need the data, and keep a copy of `SECRET_KEY` if a backup you still need depends on it.
