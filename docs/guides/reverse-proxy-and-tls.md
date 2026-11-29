# Reverse proxy and TLS

Sandpost has two network surfaces, and they get TLS in different ways:

- The UI and the HTTP API (`HTTP_LISTEN`, default `:8080`) are served as plain HTTP. HTTPS for them comes from a reverse proxy in front. Sandpost has no HTTPS listener for HTTP.
- SMTP (`SMTP_LISTEN`, default `:1025`) can use TLS itself, with `TLS_CERT_FILE` and `TLS_KEY_FILE`. `TLS_CERT_FILE` does not affect the HTTP listener.

So the usual setup is a proxy that terminates HTTPS for the UI, and SMTP published directly with its own certificate.

## The UI behind a proxy

Bind Sandpost to loopback so that only the proxy reaches it. With the compose stack this is already the case (`127.0.0.1:8080`). For a package install, set `HTTP_LISTEN=127.0.0.1:8080`.

Three things matter for the proxy:

- Streaming. Live updates use Server-Sent Events, and the CI `wait` endpoint holds a request open for up to 120 seconds. The proxy must not buffer these responses and must not time out before about 120 seconds.
- Client address. Sandpost limits failed logins per client address. Behind a proxy, every login would share the proxy's address unless the proxy forwards the client address and you list the proxy in `TRUSTED_PROXIES`. Sandpost then uses the rightmost `X-Forwarded-For` hop that is not a trusted proxy. List only the proxy's own address or network, never a range that clients can reach.
- Cookies. The session cookie is `Secure` by default (`COOKIE_SECURE=true`) regardless of what the proxy sends. Keep it that way once the UI is on HTTPS.

### nginx

```nginx
server {
    listen 80;
    server_name sandpost.example.com;
    return 301 https://$host$request_uri;
}

server {
    listen 443 ssl;
    server_name sandpost.example.com;

    ssl_certificate     /etc/letsencrypt/live/sandpost.example.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/sandpost.example.com/privkey.pem;

    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_http_version 1.1;
        proxy_set_header Connection "";
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;

        proxy_buffering off;
        proxy_read_timeout 150s;
        proxy_send_timeout 150s;
    }
}
```

The matching setting is `TRUSTED_PROXIES` with the address Sandpost sees for the proxy. For a package install with nginx on the same host, that is `127.0.0.1/32`. With the compose stack the published port is forwarded by Docker, so the app sees the gateway of the compose network instead of 127.0.0.1. Find it with `docker network inspect sandpost_default` (the Gateway field, under IPAM). Do not guess: confirm the address before you rely on the login rate limit.

### Caddy

```
sandpost.example.com {
    reverse_proxy 127.0.0.1:8080 {
        flush_interval -1
    }
}
```

Caddy obtains the certificate itself and sets `X-Forwarded-For` for the upstream. `flush_interval -1` disables response buffering for the event stream. Use the same `TRUSTED_PROXIES` value as for nginx.

Neither example has been run against a live instance in this repository. Test the streaming with the activity page or the inbox: a new message should appear without a reload.

## SMTP and TLS

Set the mode and the certificate in the configuration (the compose override or the package configuration file, see [docker-and-compose.md](docker-and-compose.md) and [packages.md](packages.md)):

```
SMTP_TLS_MODE=starttls
TLS_CERT_FILE=/etc/sandpost/tls/fullchain.pem
TLS_KEY_FILE=/etc/sandpost/tls/privkey.pem
```

`TLS_CERT_FILE` and `TLS_KEY_FILE` must be set together. The certificate is loaded once at startup and then used for every SMTP connection (TLS 1.2 or later). After a renewal, restart Sandpost so it loads the new certificate.

The modes, as the code implements them:

| `SMTP_TLS_MODE` | Behaviour |
|---|---|
| `off` | plaintext SMTP. AUTH is allowed without TLS. This is the default when no certificate is set. Use it only on a trusted network or for local development. |
| `starttls` | STARTTLS is offered. AUTH is refused until the connection is upgraded. This is the default when a certificate is set. |
| `required` | Currently the same as `starttls`: STARTTLS is offered and AUTH is refused on a plaintext connection. The configuration comments describe a stricter behaviour that the code does not implement. Use `starttls` if you want the setting to describe what happens. |
| `implicit` | TLS from the first byte (SMTPS, the port 465 style). Set `SMTP_LISTEN` to the port your clients use. |

Any mode other than `off` needs the certificate and key. Without them the server refuses to start.

Check the upgrade from a client machine (command not run here):

```sh
openssl s_client -starttls smtp -connect sandpost.example.com:1025 -crlf
```

After `EHLO` the server should list `STARTTLS`, and after the upgrade (a second `EHLO`) it should list `AUTH` with the mechanisms `PLAIN` and `LOGIN`. Application clients do the same: Python's `smtplib` needs `smtp.starttls()` before `smtp.login()`.

### Publish SMTP directly

Do not put a layer 4 (TCP) proxy in front of SMTP. Sandpost counts failed logins per TCP peer address, and it does not read PROXY protocol headers. A proxy hides the client address, so every application shares one failure counter. Publish the SMTP port directly, and restrict it with a firewall to the networks that need it.

The HTTP proxy does not need to handle SMTP at all. A generic HTTP reverse proxy such as nginx or Caddy cannot forward SMTP either, without a stream module, and this guide does not cover that.

### Certificates for SMTP

Use a certificate whose name matches what clients connect to. A Let's Encrypt certificate can be used for both the UI and SMTP. Its renewal hook must restart Sandpost, not only reload the proxy, because Sandpost reads the SMTP certificate only at startup.

## Checks

```sh
curl -fsS https://sandpost.example.com/readyz
curl -sI https://sandpost.example.com/ | head -n 1
```

The first command should print `ready`. The second should show an HTTP status line over HTTPS. Both assume the proxy is in place. A plain HTTP request to `http://sandpost.example.com` should redirect to HTTPS.
