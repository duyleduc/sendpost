# Docker and Docker Compose

This guide covers the container image, the compose stack in `deploy/`, how to add settings the stack does not pass, and how to run it day to day. The stack in the repository is a starting point: it binds everything to localhost and uses a default Postgres password. Read the checklist at the end before you expose it.

## The image

`deploy/Dockerfile` builds a single image:

- The UI is built with Node and embedded in the Go binary, so the image contains only `/sandpost`.
- The base is `gcr.io/distroless/static-debian12:nonroot`. It has no shell, no package manager and no curl. Run commands through `docker compose exec` with the binary itself, and probe health from outside the container.
- It runs as `nonroot:nonroot` (uid and gid 65532).
- The entrypoint is `/sandpost`, the default command is `serve`, and the image exposes 8080 (HTTP) and 1025 (SMTP).

Build it from the repository root:

```sh
docker build -f deploy/Dockerfile -t sandpost:local --build-arg VERSION=0.0.0-local .
```

`VERSION` only sets the version reported in the startup log and in the UI. Releases are built by `.github/workflows/release.yml` when a `v*` tag is pushed. That workflow publishes a multi-arch image to `ghcr.io/sandpost-mail/sendpost` and signs it with cosign. No release has been tagged yet, so until one exists, build the image yourself. Once a release exists, the tag is the release version, for example `ghcr.io/sandpost-mail/sendpost:<version>`.

## The compose stack

`deploy/docker-compose.yml` has three services and one volume:

| Service | Role |
|---|---|
| `db` | Postgres 17 (alpine, pinned by digest), data in the named volume `pgdata`, healthcheck with `pg_isready` |
| `migrate` | one-shot: runs `sandpost migrate up` after `db` is healthy |
| `app` | runs `sandpost serve` after `migrate` completed successfully, restarts unless stopped |

Start and stop it:

```sh
docker compose -f deploy/docker-compose.yml --env-file deploy/.env up --build -d
docker compose -f deploy/docker-compose.yml --env-file deploy/.env ps
docker compose -f deploy/docker-compose.yml --env-file deploy/.env logs -f app
docker compose -f deploy/docker-compose.yml --env-file deploy/.env down
```

`down` stops the containers and keeps the `pgdata` volume. `down -v` also deletes the volume and every message, user and session in it. There is no undo.

### What the stack reads from the environment file

Compose substitutes these variables from `deploy/.env` (`--env-file`). They are not Sandpost settings, and some of them are only used by the compose file:

| Variable in `.env` | Default in the compose file | Used for |
|---|---|---|
| `SECRET_KEY` | none, required | passed to the app as `SECRET_KEY` |
| `POSTGRES_PASSWORD` | `sandpost` | Postgres password, also in `DATABASE_URL` |
| `POSTGRES_PORT` | `5432` | host port of Postgres, bound to 127.0.0.1 |
| `HTTP_PORT` | `8080` | host port of the UI and API, bound to 127.0.0.1 |
| `SMTP_PORT` | `1025` | host port of SMTP, bound to 127.0.0.1 |
| `COOKIE_SECURE` | `true` | passed to the app as `COOKIE_SECURE` |
| `ADMIN_EMAIL`, `ADMIN_PASSWORD` | empty | first boot administrator, passed to the app |

The app environment is fixed in the file: `DATABASE_URL` (with `sslmode=disable`, on the compose network), `HTTP_LISTEN=:8080`, `SMTP_LISTEN=:1025`, `LOG_FORMAT=text`. Every other Sandpost setting (`SMTP_TLS_MODE`, `TLS_CERT_FILE`, `TLS_KEY_FILE`, `TRUSTED_PROXIES`, `LOG_LEVEL`, `MAX_MESSAGE_BYTES`, `SMTP_MAX_CONNECTIONS`, `RELAY_DENY_CIDRS`) is not passed, so putting it in `deploy/.env` does nothing. Use the override pattern below.

Do not point `SANDPOST_CONFIG_FILE` at `deploy/.env`. Compose reads that file for its own substitutions, and the quoting rules of Compose's env-file reader and of Sandpost's config file parser are not the same, so a quoted value may end up different in each. Keep Sandpost settings in the override file or in a separate config file.

## Adding settings: a second compose file

Compose reads only the files you name with `-f`, so put extra settings in a second file and pass both. Example, enabling SMTP TLS and trusting a reverse proxy on the Docker network (this file is an example, it has not been run):

```yaml
# deploy/docker-compose.tls.yml (example, adjust the paths and the addresses)
services:
  app:
    environment:
      SMTP_TLS_MODE: starttls
      TLS_CERT_FILE: /run/tls/fullchain.pem
      TLS_KEY_FILE: /run/tls/privkey.pem
      TRUSTED_PROXIES: <proxy address as seen by the app>   # a single address or /32, see reverse-proxy-and-tls.md
    volumes:
      - ./tls:/run/tls:ro
```

```sh
docker compose -f deploy/docker-compose.yml -f deploy/docker-compose.tls.yml --env-file deploy/.env up -d
```

The `environment` entries of the override are merged with the ones in the base file. The container runs as uid 65532, so the key file must be readable by that user, while the directory and the key should not be readable by others. Keep the key out of the image and out of git.

For the values of these settings and for TLS and proxy details, see [reverse-proxy-and-tls.md](reverse-proxy-and-tls.md) and the configuration table in [../../README.md](../../README.md).

## Common tasks

Run admin tasks in the app container. The container has no shell, but the binary is at `/sandpost`:

```sh
docker compose -f deploy/docker-compose.yml --env-file deploy/.env exec app /sandpost admin list-users
docker compose -f deploy/docker-compose.yml --env-file deploy/.env exec app /sandpost admin reset-password you@example.test
```

Without `-T`, `exec` allocates a terminal, so the password prompt works. With `--password-stdin`, add `-T` and pipe the password (see [operations.md](operations.md)).

Check the migration state:

```sh
docker compose -f deploy/docker-compose.yml --env-file deploy/.env run --rm migrate migrate status
```

The first `migrate` is the compose service name, the second is the Sandpost subcommand, because the image entrypoint is `/sandpost`.

Each `up` runs the `migrate` service before `app`, so the schema is current before the new app starts. Upgrading the stack is therefore a pull or a checkout followed by `up --build -d`. The full upgrade procedure, including the caveat about `migrate down`, is in [operations.md](operations.md).

Check health from the host. The port is bound to localhost by default:

```sh
curl -fsS http://localhost:8080/healthz
curl -fsS http://localhost:8080/readyz
```

## Before you expose the stack

- Replace `POSTGRES_PASSWORD` before the first `up`. The default `sandpost` is for local use only. The postgres image applies this variable only when it creates an empty volume. To change it on an existing volume, run `ALTER ROLE sandpost PASSWORD '<new>';` through `docker compose ... exec db psql -U sandpost -d sandpost`, then update `deploy/.env` and run `up -d` again. The password is spliced into `DATABASE_URL`, so use letters and digits only (`openssl rand -hex 16`). Characters such as `@ : / ? #` break the URL.
- Remove the Postgres port mapping, or keep it on 127.0.0.1. Nothing outside the host needs the database.
- Put the UI behind HTTPS. See [reverse-proxy-and-tls.md](reverse-proxy-and-tls.md). The app itself serves plain HTTP.
- Keep `COOKIE_SECURE=true` once users reach the UI over HTTPS.
- Back up the database and `SECRET_KEY` together. See [operations.md](operations.md).
- Bind the SMTP port only where clients need it, and enable TLS on it for anything that is not on the same host.
