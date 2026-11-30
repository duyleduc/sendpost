# Messages, search and comments

## Capture behavior

- Failed SMTP logins are limited per source IP (10 failures per 5 minutes, then 454 until they age out). Messages above `MAX_MESSAGE_BYTES` get 552.
- HTML is shown in a sandboxed iframe with scripts and remote content blocked. The message page also has text, source, headers, attachments and links.
- Live updates use Postgres `LISTEN/NOTIFY` and SSE, so every replica pushes to its own browsers.

## Search syntax

In the inbox: `from:` `to:` `subject:` `tag:` `body:` `date:YYYY-MM-DD` `after:` `before:`, quoted values for spaces, plain words match subject and body.

## Tag rules

Tag rules (project Settings) tag messages at ingest by header (for example `X-Run-Id` into `run:{value}`) or recipient, with `*` wildcards.

## CI helpers over HTTP

`GET /_/api/v1/projects/{pid}/wait?run=$CI_RUN_ID&q=subject:welcome&timeout=60` blocks until a matching message arrived (or `timed_out` is true), then `GET /_/api/v1/projects/{pid}/messages/{mid}/extract` returns its `links` and one-time `codes`. Have the app under test send an `X-Run-Id: $CI_RUN_ID` header (or send `X-Run-Id` with the request) so parallel runs of one project never see each other's mail. A read-only project token is enough. The same from the command line is in [command line](cli.md), and the full walkthrough is in the [CI guide](../guides/ci-usage.md).

## Comments and activity

Members and owners (and project tokens with the `write` scope) can comment on a message, viewers can read the thread: `GET|POST /_/api/v1/projects/{id}/messages/{mid}/comments`, or the Comments tab of the message page. Comments are plain text of 1 to 2000 characters, shown exactly as typed and never as HTML, and they can not be edited or deleted. The address of a message page (`/projects/{id}/messages/{mid}`, "Copy link") works as a permalink: whoever opens it signs in first and needs a role on the project. The Activity page (`GET /_/api/v1/projects/{id}/activity`) lists the messages received, the comments and the manual releases of a project, for every role. Unlike the owner only audit log it carries nothing about settings, credentials or roles.
