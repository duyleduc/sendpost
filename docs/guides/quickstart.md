# Quickstart

This guide runs Sandpost with Docker Compose, creates an administrator, a project and an SMTP credential, and sends one test message. It takes about five minutes. You need Docker with the Compose plugin and `openssl`. The first `up` builds the image from this repository, which takes a few minutes.

Run the commands from the repository root.

## 1. Create the environment file

```sh
cp deploy/.env.example deploy/.env
```

Edit `deploy/.env` and set four values:

```
SECRET_KEY=<output of: openssl rand -hex 32>
POSTGRES_PASSWORD=<a password you choose>
ADMIN_EMAIL=you@example.test
ADMIN_PASSWORD=<at least 12 characters>
```

`SECRET_KEY` signs sessions and encrypts stored secrets. Keep it, and do not change it later without reading [security-model.md](security-model.md) first. `ADMIN_EMAIL` and `ADMIN_PASSWORD` create the first administrator at first boot. They are ignored once any user exists. The admin is asked for a new password at first login.

Keep `deploy/.env` out of version control. The compose file reads it with `--env-file`; the file is not a Sandpost config file.

## 2. Start the stack

```sh
docker compose -f deploy/docker-compose.yml --env-file deploy/.env up --build -d
```

Compose starts Postgres, runs `sandpost migrate up` once, then starts the app. Check that the app is ready:

```sh
curl -fsS http://localhost:8080/readyz
```

The answer is `ready`. Retry for a few seconds after `up -d`, because the migration runs first. If it still says `database unavailable` or the connection is refused, look at the logs of `migrate` and `app`: `docker compose -f deploy/docker-compose.yml --env-file deploy/.env logs migrate app`. Missing or weak settings stop the `migrate` service before the app starts, so the `migrate` log is where a bad `SECRET_KEY` or `ADMIN_PASSWORD` shows up. A missing `SECRET_KEY` is caught even earlier, by Compose itself, before any container starts.

## 3. Sign in and create a project

Open http://localhost:8080 and sign in with `ADMIN_EMAIL` and `ADMIN_PASSWORD`. Choose a new password when asked.

Create a project in the UI (only administrators can create projects) and open it. Go to Settings and choose Create credential. The server generates a username (it starts with `sp_`) and a secret. The secret is shown once, together with a `.env` snippet. Copy it now.

## 4. Send a test message

The SMTP port is 1025 on localhost, with no TLS, which is the default when no certificate is configured. Save the following as `send-test.py` and run it with the username and secret from the credential:

```python
import os
import smtplib
from email.message import EmailMessage

msg = EmailMessage()
msg["From"] = "app@example.test"
msg["To"] = "user@example.test"
msg["Subject"] = "Welcome"
msg.set_content("Your verification code is 482913.")

with smtplib.SMTP("localhost", 1025) as smtp:
    smtp.login(os.environ["SANDPOST_SMTP_USER"], os.environ["SANDPOST_SMTP_PASSWORD"])
    smtp.send_message(msg)
print("sent")
```

```sh
SANDPOST_SMTP_USER='sp_...' SANDPOST_SMTP_PASSWORD='...' python3 send-test.py
```

The message appears in the project inbox at once, without a page reload. Open it to see the text, headers, source and links. The examples in [examples/](https://github.com/duyleduc/sendpost/tree/main/examples) do the same thing from Jest, pytest and Playwright.

Sandpost only captures this message. Nothing is delivered to `user@example.test`, because a new project has no delivery policy (see [concepts.md](concepts.md)).

## Where to go next

- Understand projects, roles and the capture policy: [concepts.md](concepts.md).
- Run it for a team, behind HTTPS, or as a service: [docker-and-compose.md](docker-and-compose.md) and [reverse-proxy-and-tls.md](reverse-proxy-and-tls.md).
- Wait for mail in CI: [ci-usage.md](ci-usage.md).
- Move from Mailpit: [../MAILPIT_MIGRATION.md](../MAILPIT_MIGRATION.md).

## Troubleshooting

| Symptom | Cause and fix |
|---|---|
| The UI does not keep you signed in | Sandpost sets a `Secure` cookie by default. Chrome and Firefox accept it on `http://localhost`. Safari does not. For Safari, or for a LAN address, set `COOKIE_SECURE=false` in `deploy/.env` and run `up -d` again. |
| `SECRET_KEY is required` or `too repetitive` in the logs | The key is missing, shorter than 32 bytes, or made of one repeated character. Regenerate it with `openssl rand -hex 32`. |
| `ADMIN_PASSWORD must be at least 12 characters` | Choose a longer password. |
| The SMTP login is refused | Use the username and secret of the credential, not your admin login. After 10 failed logins from one address within 5 minutes, the server answers 454 for a while. |
| Changing `ADMIN_PASSWORD` in `.env` has no effect | The bootstrap admin is only created when there are no users yet. To change a password, use `sandpost admin reset-password`, see [operations.md](operations.md). |
