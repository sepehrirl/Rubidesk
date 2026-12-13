# RubiDesk Cloudflare gateway

The Worker is the public HTTPS edge for Android. It forwards only the explicit
API allow-list to the Go bridge. The APK must never contain the private
Worker-to-bridge credential.

## Required configuration

Set Worker environment values:

- `RUBIDESK_BRIDGE_ORIGIN`: HTTPS origin of the deployed Go bridge, without a trailing slash.
- `RUBIDESK_API_TOKEN`: secret matching the Go bridge environment variable. Store it as a Worker secret.
- `RATE_LIMITER`: Durable Object namespace binding configured in `wrangler.toml`.

The Go bridge requires:

- `DATABASE_URL`: PostgreSQL connection URL. Startup fails if it is missing; the bridge applies the checked-in identity schema migration.
- `RUBIDESK_API_TOKEN`: private Worker-to-bridge credential (at least 32 bytes).
- `SESSION_PASSPHRASE`: root secret used to derive per-user encrypted session passphrases (at least 32 bytes).
- `DATA_DIR`: persistent writable data directory for encrypted Rubika sessions.

Generate both secrets with a cryptographically secure random generator. The
32-byte checks are minimum-length guards, not a substitute for secure secret
generation or secret rotation.

## Request authentication

The Worker injects `X-RubiDesk-Worker-Token` on protected upstream requests.
The Go bridge rejects requests without this credential. For app identity and
Rubika account routes, the caller's independent app-user bearer token is
forwarded separately; it is never replaced by the Worker credential.

- `POST /v1/app/register` and `POST /v1/app/login` — JSON
  `{ "username": "...", "password": "..." }`; returns a bearer access token.
- `GET /v1/app/session` — requires the user's bearer token and confirms the
  app session.
- `POST /v1/app/logout` — requires the user's bearer token and revokes it.
- `POST /v1/auth/start`, `POST /v1/auth/restore`,
  `GET /v1/auth/status`, `POST /v1/auth/verify`,
  `GET /v1/chats`, `GET /v1/chats/{guid}/messages`, and
  `POST /v1/messages` — require both Worker and app-user authentication.

The Go bridge resolves the user ID from the authenticated app session, not
from a client-supplied user ID. Account state, verification challenges, and
encrypted session files are isolated per authenticated user. Logout stops
that user's account and removes only that user's saved session.

## Cloudflare rate limiting

The Worker uses a Durable Object named `RateLimitDO` as a shared,
single-writer counter for each rate-limit bucket. Bucket identifiers are
SHA-256 hashed before being used as Durable Object names; raw bearer tokens
are not persisted as names or stored in Durable Object storage.

- Registration and login: 5 requests per client IP per 15 minutes.
- Authenticated app-session and Rubika routes: 120 requests per bearer token per minute.
- Requests to protected user routes without a bearer token: 20 per client IP per minute.

The Durable Object uses an atomic storage transaction and an alarm to clear
expired counters. The Worker fails closed with HTTP 503 if the limiter is
unavailable, and returns HTTP 429 with `Retry-After` when a bucket is full.
This edge limiter is shared across Worker isolates and is suitable for
multi-instance Go bridge deployments. The Go process-local limits remain as
an additional defense.

Deploy the Worker with Wrangler so the configured Durable Object migration
is applied. Do not remove or rename the `RateLimitDO` class without adding
an explicit migration plan.

## Origin protection

Use the private deployment topology in [`deploy/README.md`](../../deploy/README.md).
The Compose stack publishes no host port for the Go bridge; a Cloudflare Tunnel
connector reaches `bridge:8080` over the private Docker network and creates the
outbound connection to Cloudflare. Configure the Tunnel hostname as the
Worker's HTTPS `RUBIDESK_BRIDGE_ORIGIN`, and do not point a public DNS record
straight at the bridge host.

The bridge trusts `CF-Connecting-IP` only when requests reach it through the
Cloudflare path. A private Tunnel route plus no host port mapping prevents the
normal direct-origin bypass. The Worker credential remains required as a
separate application-layer control. Do not claim origin protection is active
until the external direct-IP test in `deploy/README.md` has passed.

## Persistence and deployment status

Mount `DATA_DIR` on durable storage. The encrypted SQLite session files are
per-user and must survive bridge restarts. PostgreSQL stores app identity data;
it does not replace the persistent session volume.

The repository contains source and configuration only. No live bridge, Worker,
database, secrets, or end-to-end deployment has been configured or verified
from this workspace. Do not treat the service as production-ready until origin
restriction, durable-volume restore, Durable Object rate-limit behavior, and
end-to-end account tests have passed.
