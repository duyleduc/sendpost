# Concepts

This guide explains the objects you work with in Sandpost and how they fit together. The first two sections are enough to run it. The last two matter when you let mail leave the instance.

## Projects

A project is the unit of isolation. It has a numeric id (used in the native API paths such as `/_/api/v1/projects/{id}`), a name and a slug (used in the Mailpit-compatible alias `/p/{slug}/api/v1`). Each project has its own inbox, SMTP credentials, API tokens, tag rules, delivery settings and audit log. Nothing crosses project boundaries: a message id from one project answers 404 in another.

Use one project per application, per environment or per team, whichever boundary you need. Parallel CI runs of one application can share a project, because run isolation is done per run (see [ci-usage.md](ci-usage.md)).

Only an instance administrator creates projects.

## Credentials

Applications send mail with an SMTP credential. A credential is a username (it starts with `sp_`) and a secret. The server generates both with 256 bits of randomness and shows the secret once, when the credential is created. Sandpost stores only a keyed hash of the secret.

Clients authenticate with AUTH PLAIN or AUTH LOGIN. Mail sent without successful AUTH is refused at `MAIL FROM`. The credential alone decides which project receives the message, so the application does not name a project.

Revoke a credential in Settings when it leaks or when the application that used it is retired. Create a new one for the replacement.

Credentials are for SMTP only. The HTTP API uses API tokens:

- A user token (prefix `spu_`) belongs to one user and cannot give more rights than that user has.
- A project token (prefix `spp_`) belongs to one project. Its scope sets the ceiling: `read` allows reading messages, `write` also allows deleting, tagging and commenting. Use `read` for CI jobs that only wait for mail.

Both token kinds are shown once and can be revoked. Send them as `Authorization: Bearer <token>`.

## Users, groups and roles

Users sign in to the UI. An administrator creates them, or the first administrator is created from `ADMIN_EMAIL` and `ADMIN_PASSWORD`. Administrators can also manage users and groups, see the global audit log, and create projects.

Access to a project is granted through groups. An administrator adds users to a group and assigns the group to a project with one of three roles:

| Role | Can do |
|---|---|
| viewer | read messages, attachments, the activity page and the delivery status of a message |
| member | everything a viewer can, plus delete and tag messages, comment, and release a message to allowlisted addresses |
| owner | everything a member can, plus credentials, tag rules, delivery settings, project tokens, the project's group roles and the project audit log |

A user's role on a project is the highest role among the groups that grant access to it. Instance administrators act as owners on every project.

A user with no role on a project gets 404 for it, the same answer as for a project that does not exist. A user with a visible project but too low a role gets 403.

## Capture and delivery

Sandpost captures mail by default. Captured mail is stored and shown in the inbox, and nothing is sent anywhere. New projects start in this mode, which is what you want for tests and most development.

Delivery is optional and configured per project by an owner, in two parts.

A transport is one outbound SMTP relay for the project: generic SMTP or Amazon SES SMTP, with host, port, username, password and TLS mode (`starttls`, `implicit` or `none`). A new transport starts disabled. Changing its host, port, username, encryption or type disables it again and asks for the password again. Certificates are always verified, and the password is never sent without TLS.

A policy chooses what the transport may send:

- Capture only (default): nothing is sent.
- Allow: recipients on the allowlist get the message for real. Entries are addresses or whole domains such as `@example.com`. Other recipients get nothing.
- Redirect: allowlisted recipients get the message for real. Every other recipient is replaced by one redirect address. The original recipients are kept in the headers `X-Original-To` and `X-Original-Cc`, and the subject can get a prefix.

Two rules hold in every mode. A copy always stays in Sandpost. `Bcc` is never sent, and the envelope is rewritten, so the real recipients are not visible to the relay in the headers.

Anything unclear fails closed: a missing or disabled transport, an invalid allowlist entry or redirect address, an unparsable recipient, or a password that cannot be decrypted. Nothing is sent in those cases, and the Delivery tab of the message says why. Delivery runs as background jobs with up to 5 attempts. Before every attempt the engine checks the current policy again, so narrowing the allowlist or disabling the transport stops mail that is already queued.

Manual release sends a stored message to specific addresses. Every target must be on the allowlist and the transport must be enabled. A release is allowed even in capture mode, because it is an explicit action by a member and is still limited to the allowlist.

For the reasoning behind these rules, see the Delivery policy section of [../../README.md](../../README.md) and [../ARCHITECTURE.md](../ARCHITECTURE.md). For the security side, see [security-model.md](security-model.md).
