# Changelog

## 0.1.0 (2026-12-01)


### Added

* add AES-GCM secret box for transport passwords ([4af83d2](https://github.com/duyleduc/sendpost/commit/4af83d26274168b91c407e486fbe1547b54e9c36))
* add comments tab, permalink copy and activity page to the UI ([84b29f2](https://github.com/duyleduc/sendpost/commit/84b29f229f39b88a2e8d5a4e95d24e4f3e777cc9))
* add compat message repository, project lookup by slug and attachment bytes ([a2b9262](https://github.com/duyleduc/sendpost/commit/a2b9262bae556189601fb303ccd38269f3efc046))
* add delivery schema and River migrations ([0184fb1](https://github.com/duyleduc/sendpost/commit/0184fb1166f71394add95c47d794ac9a6752dd04))
* add delivery service, SMTP relay client and River worker ([2f3b7e3](https://github.com/duyleduc/sendpost/commit/2f3b7e3fa38d982c3041bd06571b23c9d41ecb35))
* add delivery settings and per-message delivery status UI ([d65143a](https://github.com/duyleduc/sendpost/commit/d65143a0b14686cc5757df3650507b58bad1b60c))
* add fail-closed delivery policy engine ([d6fae38](https://github.com/duyleduc/sendpost/commit/d6fae38863ae5ab294e0775b69ba128638c76b2e))
* add Mailpit search syntax parser and sp_filter_match SQL function ([dda56f2](https://github.com/duyleduc/sendpost/commit/dda56f2a16695c19d59e31a591b156b708f396a3))
* add make dev-nodb target to run against an external Postgres ([936248f](https://github.com/duyleduc/sendpost/commit/936248f59294ec7c839c8a0a1f061a359accbdc0))
* add sandpost admin recovery tasks ([030823d](https://github.com/duyleduc/sendpost/commit/030823d47243518cf535b458b86e76e0ee67f9b5))
* add sandpost wait and extract CLI and GitHub Action ([86f35cb](https://github.com/duyleduc/sendpost/commit/86f35cb35b2b3270d5de22106c21283bfce20d9d))
* add seedmail script to populate projects, roles and realistic mail ([e121cf4](https://github.com/duyleduc/sendpost/commit/e121cf446e3ef7480c48a3345dfebcc927604d15))
* add transport, policy, deliveries and release API ([d1d6a8d](https://github.com/duyleduc/sendpost/commit/d1d6a8d60e7259b7b828a3003689f64786887153))
* add version and healthcheck commands, ship notices in archives, update M6 status ([8dba1fd](https://github.com/duyleduc/sendpost/commit/8dba1fde3b6be581608e3f4149d0c4567c472f78))
* add wait, extract, run isolation and message comments API ([cc5868a](https://github.com/duyleduc/sendpost/commit/cc5868a4d3de6812c4b9844669b9d0529c6ea615))
* deb and rpm packages with systemd units via nfpm ([5ecda2d](https://github.com/duyleduc/sendpost/commit/5ecda2da65447e5e0f5270de39ecca98a6cf919e))
* default COOKIE_SECURE to true ([02516eb](https://github.com/duyleduc/sendpost/commit/02516ebf68e9637ea857fa468757522075233043))
* M1 capture core ([d608508](https://github.com/duyleduc/sendpost/commit/d60850850c3888980c9658630cac8369ca884789))
* M1 capture core (SMTP ingest, storage, native API, SSE, embedded web UI) ([4b96f4f](https://github.com/duyleduc/sendpost/commit/4b96f4fc8cf62c5f470ce9b8ca9fc3e347d01a89))
* M2 access control (authn, authz, tokens, audit, admin CLI, UI) ([5a9cc5b](https://github.com/duyleduc/sendpost/commit/5a9cc5b9be264a519da8f7d007bd8708d9b4f66c))
* M2.1 access control schema and authz package ([c79c825](https://github.com/duyleduc/sendpost/commit/c79c8251baa36347c4db033f86941b1da5a06765))
* M2.2 to M2.6 authn, scoped repositories, tokens, native admin API and audit ([bebf87d](https://github.com/duyleduc/sendpost/commit/bebf87df21606794c94c79be6a224b9bff3a8ead))
* M2.9 OpenAPI spec for the native API, checked against the routes in CI ([a74f5ce](https://github.com/duyleduc/sendpost/commit/a74f5cec59cef9b2d0d399ad289e0acd6f70c7bc))
* M3 Mailpit-compatible API ([c09dac9](https://github.com/duyleduc/sendpost/commit/c09dac958237235b3e0413997ac91f653d2dd515))
* M4 delivery policy ([94aa58e](https://github.com/duyleduc/sendpost/commit/94aa58eae76ab0ba949647d03cc0108b605028e4))
* M5 CI helpers and collaboration ([ec73cdf](https://github.com/duyleduc/sendpost/commit/ec73cdf8f0017da2aa340f6ba0fdab784eef51c7))
* production docker compose example with env file secrets ([0a3b222](https://github.com/duyleduc/sendpost/commit/0a3b22221d554e1fc161e7db5bac4d7402abc590))
* record a CLI audit source and look users up by email ([3277cf8](https://github.com/duyleduc/sendpost/commit/3277cf8efb1fe5208a727f679291f29192424786))
* return the caller's effective role on projects ([d070d80](https://github.com/duyleduc/sendpost/commit/d070d808040e92a038e13cc28ede0d2beaead841))
* serve the Mailpit-compatible API on /api/v1 and /p/{slug}/api/v1 ([f1c4719](https://github.com/duyleduc/sendpost/commit/f1c47198d9f2e973658089809adae74b85ad2676))
* use the API project role in the web UI instead of probing groups ([45da308](https://github.com/duyleduc/sendpost/commit/45da30843d09e4150f058049ac550ea720d5809b))
* web UI for login, session, admin pages, tokens and audit ([47a1033](https://github.com/duyleduc/sendpost/commit/47a10332d0c0eb5fb7e729a1fde7a6319b4ea22e))


### Fixed

* **api:** bound the login account limiter key to stop memory pinning by oversize emails ([7345416](https://github.com/duyleduc/sendpost/commit/73454168d1ec2f032812018e72f6b473c71947b0))
* attribute audit rows to API tokens and revoke tokens on password reset ([212962f](https://github.com/duyleduc/sendpost/commit/212962ffaf09df7446c457077b22c927210bea87))
* bound ingest, fix extract boundaries and search tokenizer ([5f192e2](https://github.com/duyleduc/sendpost/commit/5f192e2e9824c48a62b9dde6d30456df8bf827a1))
* cap SMTP connections and memory, refuse plaintext AUTH, add trusted proxies ([3584784](https://github.com/duyleduc/sendpost/commit/35847842dfbed6bf9d2c0bd4e5d658395e19f0d0))
* deny relay CIDRs, rate-limit transport tests and sanitise relayed headers ([6f372e7](https://github.com/duyleduc/sendpost/commit/6f372e7414fbce32cdee533789c097ad8fa110f3))
* **deps:** bump go-smtp, klauspost/compress, moby/go-archive and vitest for known advisories ([47e6d06](https://github.com/duyleduc/sendpost/commit/47e6d06207bdf62b131c446fb0eeca08dec76bdb))
* **docs:** quote AuditEvent.actor_token_id description in OpenAPI spec ([58a34e2](https://github.com/duyleduc/sendpost/commit/58a34e255295f6efd919512a0d95b03f75873575))
* fail fast on stale schema and tighten serve shutdown and timeouts ([3e8da90](https://github.com/duyleduc/sendpost/commit/3e8da9048b9ee48f83b6ff32b578ce90f84d2323))
* harden API bodies, content serving, errors and stream limits ([4d263c5](https://github.com/duyleduc/sendpost/commit/4d263c5313049e3680ecd3da38e836f53c050c7d))
* harden server after full Go review ([bd97b6d](https://github.com/duyleduc/sendpost/commit/bd97b6dd6da5768e0df1a61abb6e7280c0eb55c3))
* harden store transactions and migrations, add schema check and template test databases ([8bbc148](https://github.com/duyleduc/sendpost/commit/8bbc14867b1f8f1f9df7314818615730ed55c150))
* harden the Mailpit compat search and tags after review ([408ae01](https://github.com/duyleduc/sendpost/commit/408ae017a24765ba858c56b40aa086a7d2b14921))
* numeric image user and version without v prefix in release image ([6e45d05](https://github.com/duyleduc/sendpost/commit/6e45d05eb67677c946214e60c234750b5922c612))
* read DATABASE_URL from deploy/.env in dev-nodb. ([4bea0b7](https://github.com/duyleduc/sendpost/commit/4bea0b7c3c15f5e72f99ed11e2279748c33efdde))
* require auth on GET /info and bound parallel login guesses ([68b872d](https://github.com/duyleduc/sendpost/commit/68b872d5a0095f83e8bcf9be0725a14bae478bb3))
* satisfy errorlint and noctx in healthcheck and BDAT test ([60e62a6](https://github.com/duyleduc/sendpost/commit/60e62a635e5ec965ce366652738beed77fe22b2c))
* shared pagination, case-insensitive tags and newest-first wait ([a02ab48](https://github.com/duyleduc/sendpost/commit/a02ab481462cbec4e6b00be42f54c992f9f0d5e8))


### Performance

* rewrite sp_filter_match in plpgsql, 40x faster Mailpit search at 100k messages ([503083c](https://github.com/duyleduc/sendpost/commit/503083ca39c6e97c0fec61475be253c8a78869bb))


### Changed

* derive every key from SECRET_KEY in one place ([01d0c58](https://github.com/duyleduc/sendpost/commit/01d0c5868a0d5af43950d6621487eefe86b29ce5))

## Changelog

[73 more lines]
