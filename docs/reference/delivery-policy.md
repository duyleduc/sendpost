# Delivery policy

Off by default: Sandpost only captures mail. A project owner can add one outbound SMTP relay (Settings, Delivery: generic SMTP or Amazon SES SMTP) and a policy:

- **Capture only** (default): nothing is ever sent.
- **Allow**: recipients on the allowlist (addresses or whole domains such as `@example.com`) get the mail for real, the others get nothing.
- **Redirect**: allowlisted recipients get the mail for real, every other recipient is replaced by one redirect address. The original recipients are kept in `X-Original-To` and `X-Original-Cc`, the subject can get a prefix.

The envelope is rewritten, not only the headers, `Bcc` is never sent, and allowed and redirected recipients are delivered as separate messages. A copy always stays in Sandpost. Anything unclear fails closed: a missing or disabled transport, an invalid allowlist entry or redirect address, an unparsable recipient, a password that can not be decrypted: nothing is sent, and the Delivery tab of the message says why. A new transport starts disabled, and changing its host, port, user, encryption or type disables it again and asks for the password again. Certificates are always verified and a password is never sent without TLS.

The relay password is encrypted at rest with a key derived from `SECRET_KEY`. After changing `SECRET_KEY`, owners have to enter their relay passwords again. Delivery runs as jobs on [River](https://github.com/riverqueue/river) (Postgres backed, MPL-2.0, used unmodified): up to 5 attempts, with a status per recipient. `sandpost migrate up` also creates River's tables.

A message can also be released manually to specific addresses (message page, Delivery tab, or Mailpit's `POST /api/v1/message/{ID}/release`). Every target must be on the allowlist and the transport must be enabled. Settings need the owner role, a release needs member, the delivery status of a message needs viewer. See [ARCHITECTURE](../ARCHITECTURE.md) for the details.

`RELAY_DENY_CIDRS` (see [configuration](configuration.md)) blocks the relay from connecting to address ranges you name, for example loopback and link-local.
