# Security model

This guide describes what Sandpost protects, how, and what you have to do yourself. It is written for the person who deploys and operates an instance. The design details are in [../ARCHITECTURE.md](../ARCHITECTURE.md). Report vulnerabilities as described in [SECURITY.md](https://github.com/duyleduc/sendpost/tree/main/SECURITY.md), not in a public issue.

## What is sensitive

- Captured mail. It can contain passwords, reset links, personal data and one-time codes. Anyone who can read a project can read its mail.
- SMTP credentials and API tokens. Each one lets an application send mail into a project, or read mail from it.
- User passwords and sessions. Admin accounts can see every project's settings and audit log.
- Relay passwords. They are the credentials of a real outbound mail account.
- `SECRET_KEY`. It is the root of every key Sandpost uses (see below).

## Isolation between projects

Every query that reads project data goes through a project-scoped repository in `internal/authz`. Handlers do not query messages directly. A user without a role on a project gets 404 for it, the same answer as for a project that does not exist, so project ids cannot be probed. A user with a visible project but too low a role gets 403.

Roles are viewer, member and owner, and are granted through groups (see [concepts.md](concepts.md)). A project token is pinned to one project. Its scope (`read` or `write`) is a ceiling, and a user token cannot exceed the rights of its owner. The test suite includes a cross-tenant suite that calls every endpoint with foreign project ids, in `internal/api/access_test.go`.

## SMTP intake

- A connection must authenticate (AUTH PLAIN or AUTH LOGIN) before `MAIL FROM` is accepted. The credential decides the project, the application does not name one.
- Credential secrets are 256 bits of server-generated randomness. Sandpost stores only a keyed HMAC of the secret, and compares it in constant time.
- Failed logins are limited per client address: 10 failures in 5 minutes, then the server answers 454 until they age out. The limit is per TCP peer, so put SMTP behind nothing that hides client addresses (see [reverse-proxy-and-tls.md](reverse-proxy-and-tls.md)).
- Messages above `MAX_MESSAGE_BYTES` (default 25 MiB) get 552.
- AUTH without TLS is only possible with `SMTP_TLS_MODE=off`. With any TLS mode, the secret is not sent before the connection is encrypted.

Use TLS on SMTP whenever the network between the application and Sandpost is not fully trusted. The default with no certificate is plaintext, which is acceptable on a single host or inside a trusted network only.

## Passwords, sessions and tokens

- User passwords are hashed with argon2id. For an unknown email, the login still verifies a dummy hash, so response timing does not reveal which accounts exist.
- A session cookie holds 256 random bits. Sandpost stores only its HMAC. Sessions last 24 hours and then expire, regardless of activity. Disabling a user, resetting a password, or the user changing their own password ends the other sessions.
- The bootstrap administrator, an administrator created with `sandpost admin create-admin`, and any account whose password was reset with `sandpost admin reset-password` must change the password at the next login.
- Login is rate limited per client address. With `TRUSTED_PROXIES` set, the limit uses the real client address behind your proxy. Without it, all clients behind a proxy share the proxy's address.
- Cookie-authenticated writes need the CSRF token (`X-CSRF-Token`), derived from the session. Writes must have `Content-Type: application/json`, which browsers cannot send cross-site without a preflight, so plain cross-site form posts never reach a handler.
- API tokens (`spu_` for user tokens, `spp_` for project tokens) and SMTP secrets are server-generated and stored as HMAC-SHA256. Argon2id is used only for human passwords.
- Session cookies are `__Host-` prefixed with `COOKIE_SECURE=true`, which is the default.

## The SECRET_KEY

`SECRET_KEY` is the only secret you configure that protects other data. At startup, Sandpost derives one key per purpose, each as `HMAC-SHA256(SECRET_KEY, label)`. The labels are `sandpost/session/v1`, `sandpost/csrf/v1`, `sandpost/api-token/v1`, `sandpost/smtp-credential/v1`, `sandpost/signed-url/v1` and `sandpost/transport-secret/v1`. Each component receives only its own key.

The key must be at least 32 bytes and contain at least 8 distinct characters. `openssl rand -hex 32` produces a suitable value.

What depends on it:

| Data | Effect of a different `SECRET_KEY` |
|---|---|
| Sessions | every signed-in user is signed out |
| CSRF tokens | derived from sessions, so they change with them |
| API tokens, user and project | every token stops working |
| SMTP credential secrets | every application's SMTP login fails |
| Signed preview URLs | the links already issued stop working |
| Relay passwords (Delivery) | they can no longer be decrypted, so delivery fails closed with "password can not be decrypted" until an owner enters them again |
| Administrator passwords | not affected: they are argon2id hashes, not derived from the key |

Consequences for operations:

- There is no key rotation procedure that keeps existing tokens or credentials. Changing `SECRET_KEY` is a reset of every application credential. Plan it like a credential reset: create the new key, restart Sandpost, sign in as an administrator, create new SMTP credentials and API tokens for each application, and have each project owner re-enter the relay passwords.
- There is no online re-encryption of relay passwords. Re-enter them after a change.
- Losing `SECRET_KEY` has the same effect as changing it. Back it up together with the database, in your secret store, and keep it apart from the database backup if your threat model requires that.
- Never commit it. Sandpost does not print it: the configuration entry in the startup log shows listen addresses, booleans and counts, never the key.

Where to keep it:

- Compose: `deploy/.env`, which `.gitignore` excludes. Keep the file readable by the operator only (`chmod 600`).
- Packages: `/etc/sandpost/sandpost.env`, mode 0600 (see [packages.md](packages.md)). Sandpost refuses to start when a file that holds `SECRET_KEY` or `ADMIN_PASSWORD` is readable by group or others.
- Docker secret mounts: mode 0400 passes the same check.

## Relay passwords and transports

Relay passwords are encrypted with AES-256-GCM. The key is derived from `SECRET_KEY`, and the additional data includes the project id, so a blob copied to another project does not decrypt. Passwords are never returned by the API (only whether one is set), and they are never written to the audit log, job arguments or logs.

Changing the host, port, username, TLS mode or type of a transport disables it and asks for the password again. The stored password can therefore only be sent to the host the owner saw it saved for, and only after the owner confirms the change.

Outbound connections verify certificates against the system roots, with TLS 1.2 as the minimum. There is no option to skip verification. The `starttls` mode fails when the relay does not offer STARTTLS, rather than falling back to plaintext. The password is sent only after the secured session exists.

## Delivery is fail closed

Delivery is off until an owner configures a transport and a policy. In the default capture mode nothing is sent. Every send runs the policy engine again, on every attempt, against the current settings, so narrowing the allowlist or disabling the transport stops mail that is already queued.

Anything the engine cannot read with certainty blocks the send and is shown in the Delivery tab of the message: a missing or disabled transport, an invalid allowlist entry or redirect address, an unparsable recipient, or a password that cannot be decrypted. A blocked run is not retried.

In allow and redirect modes the envelope is rewritten, not just the headers. `Bcc` recipients are never sent. The envelope sender defaults to the null sender, so bounces do not reach a real mailbox unless the transport sets a sender. A copy of every message always stays in Sandpost.

Test each configuration against a relay you do not care about before you connect it to real mail. The end-to-end test in `cmd/sandpost/e2e_delivery_test.go` shows that a trap relay receives no connection under each misconfiguration.

## The HTML preview

Message HTML is rendered in a sandboxed iframe, with a strict content security policy that blocks scripts and remote content (images and other remote resources are not loaded by default). The HTML is served from its own route, `/_/api/v1/projects/{id}/messages/{id}/html`, with the sandbox policy applied there. Inline attachments in the preview use signed URLs that expire.

Comments are plain text, limited to 2000 characters, shown exactly as typed and never as HTML.

Treat mail content as untrusted input in any code you build on top of it, including the text and the link extraction that the CI helpers return.

## Outbound relay and SSRF

The relay host is chosen by a project owner, and the connection test and delivery jobs connect to it from the server. An owner can therefore point a transport at an internal address (for example a service on a private network, or the loopback interface). This is deliberate, because private relays are a common setup, and it is a server-side request forgery surface that only project owners can reach.

What limits it:

- Only SMTP is spoken, and remote text is not echoed back to the user.
- Connection failures read the same whether a port is closed, filtered or not SMTP, so the test cannot be used as a port scanner.
- Each stage of the connection has a deadline, and the connection test is limited to 5 requests per minute per project (429 with `Retry-After`).
- `RELAY_DENY_CIDRS` lists networks the relay must never connect to. It is checked against the resolved address when the connection is made, so DNS names and rebinding do not bypass it.

`RELAY_DENY_CIDRS` is empty by default and denies nothing. On a cloud host, set it to at least the metadata address and the loopback range, for example `RELAY_DENY_CIDRS=127.0.0.0/8,169.254.0.0/16`. Add the networks of your own internal services that Sandpost must not reach. This setting is not a complete allowlist of relays: it only stops the listed destinations.

## Configuration and logs

- Secrets come from the environment or from a file that is refused when it is readable by others. Compose substitutes them from `deploy/.env`.
- The startup log records the configuration without values of secrets: listen addresses, whether TLS is on, the TLS mode, whether an admin bootstrap is configured, the message size limit, and counts for the proxy and relay lists.
- The `sandpost admin` tasks change the database directly and need `DATABASE_URL` and `SECRET_KEY`. Passwords are read from a terminal without echo, or from stdin with `--password-stdin`, never from arguments. Every change is written to the audit log with the actor `cli`.

## Audit

Administrator actions are written to the audit log, which administrators can read at `GET /_/api/v1/audit`. Project owners can read the project's own audit log at `GET /_/api/v1/projects/{id}/audit`. It covers settings, credentials, tokens, roles and delivery changes, but not message content. The Activity page of a project lists received messages, comments and releases for every role, and nothing about settings.

## Limits you should know about

- No retention: messages stay until someone deletes them (see [operations.md](operations.md)). Sensitive mail is therefore kept as long as the database is.
- Message content is stored in PostgreSQL in clear text. Protect the database with disk encryption, access control and TLS on the connection. The compose default uses `sslmode=disable` on the internal network. Change it for any database that is not on the same host.
- No key rotation without a reset of credentials (see above).
- Login rate limits are kept in memory, so a restart clears them.
- SMTP credentials are per project, not per message or per recipient. Use one credential per application, and revoke it when the application changes.
- No single sign-on: local accounts only (OIDC is post v1).
