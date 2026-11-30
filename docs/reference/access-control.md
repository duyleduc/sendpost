# Access control

Every native API route except login and the signed preview URLs needs authentication, either a browser session or an API token.

- In the UI: admins get an Admin menu (users, groups with members, audit log) and create projects. Project owners get Settings (SMTP credentials, tag rules, project API tokens, group roles) and the project Audit page. Everyone can manage their own API tokens and password under their name in the top bar. Actions a role does not allow are hidden, the server still enforces them.
- The first admin comes from `ADMIN_EMAIL` and `ADMIN_PASSWORD` and must change the password at first login. Admins create users and groups, assign groups to projects with a role (viewer, member or owner), and create projects. A user's role on a project is the highest role among its groups.
- Log in with `POST /_/api/v1/auth/login` (`{"email", "password"}`). The response sets the session cookie and returns a `csrf_token` that must be sent as `X-CSRF-Token` on every write. While `must_change_password` is true only `POST /auth/password`, `GET /auth/me` and logout work.
- For scripts and CI use API tokens: `POST /_/api/v1/users/me/tokens` (user token, `spu_...`) or `POST /_/api/v1/projects/{id}/tokens` (project token, `spp_...`, pinned to one project, scopes `read` and `write`). The secret is shown once, send it as `Authorization: Bearer <token>`. Tokens never exceed what their owner may do and can be revoked.
- A project you have no role on answers 404, exactly like a project that does not exist. A visible project where your role is too low answers 403.
- Admin actions are recorded in an audit log: `GET /_/api/v1/audit` for admins, `GET /_/api/v1/projects/{id}/audit` for project owners.

Plain http note: with the default `COOKIE_SECURE=true` the session cookie is only stored by clients that treat the origin as secure, which includes `http://localhost` in Chrome, Firefox and recent curl, but not Safari or `http://<lan-address>`. Use HTTPS, or set `COOKIE_SECURE=false` for such setups.

```sh
curl -c jar -H 'Content-Type: application/json' -d '{"email":"admin@example.com","password":"..."}' localhost:8080/_/api/v1/auth/login
curl -b jar -H 'Content-Type: application/json' -H "X-CSRF-Token: $CSRF" -d '{"name":"Shop"}' localhost:8080/_/api/v1/projects
```

The full route list is in [openapi.yaml](../openapi.yaml). Writes must send `Content-Type: application/json`. See the [security model](../guides/security-model.md) for the threat model behind these rules.
