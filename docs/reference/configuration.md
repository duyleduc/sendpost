# Configuration

Sandpost is configured with environment variables, optionally preloaded from a `KEY=VALUE` file named by `SANDPOST_CONFIG_FILE` (environment wins over the file). In the file, values may be wrapped in single or double quotes (taken literally, no escapes), and `#` starts a comment at the start of a line, after a closing quote, or after a space in an unquoted value. A file holding `SECRET_KEY` or `ADMIN_PASSWORD` is refused when group or others can read it (`chmod 600`; for Docker secret mounts set the mode to `0400`).

| Variable | Required | Default | Notes |
|---|---|---|---|
| `DATABASE_URL` | yes | | Postgres connection string |
| `SECRET_KEY` | yes | | at least 32 bytes with at least 8 distinct characters, for example `openssl rand -hex 32` |
| `SMTP_LISTEN` | no | `:1025` | |
| `HTTP_LISTEN` | no | `:8080` | |
| `TLS_CERT_FILE`, `TLS_KEY_FILE` | no | | set both or neither |
| `ADMIN_EMAIL`, `ADMIN_PASSWORD` | no | | first boot bootstrap, set both or neither. Creates an admin (password change required at first login) only when there are no users yet, never overwrites |
| `COOKIE_SECURE` | no | `true` | marks the UI session cookie `Secure` and uses the `__Host-` cookie name. Works over HTTPS (also behind a TLS terminating proxy) and on `http://localhost` in Chrome and Firefox. Set `false` only for plain http on another host name (for example a LAN address) or Safari on localhost. `make dev` and `make dev-nodb` default it to `false` |
| `MAX_MESSAGE_BYTES` | no | 26214400 | |
| `SMTP_TLS_MODE` | no | `off`, or `starttls` when a certificate is set | `off` (plaintext, AUTH allowed without TLS), `starttls` and `required` (STARTTLS offered, AUTH only after it), `implicit` (TLS from the first byte). Anything but `off` needs the certificate |
| `LOG_LEVEL`, `LOG_FORMAT` | no | `info`, `text` | format is `text` or `json` |
| `SMTP_MAX_CONNECTIONS` | no | `100` | concurrent SMTP connections, further clients wait in the listen backlog |
| `TRUSTED_PROXIES` | no | | comma separated CIDRs (or addresses) of reverse proxies whose `X-Forwarded-For` is believed for the login rate limit. The rightmost hop that is not a trusted proxy is the client. Empty trusts nobody |
| `RELAY_DENY_CIDRS` | no | | comma separated CIDRs the delivery relay must never connect to, for example `127.0.0.0/8,169.254.0.0/16`. Empty (default) denies nothing |

For TLS and reverse proxy settings in context, see [reverse-proxy-and-tls](../guides/reverse-proxy-and-tls.md). For secret handling and rotating `SECRET_KEY`, see [security-model](../guides/security-model.md).
