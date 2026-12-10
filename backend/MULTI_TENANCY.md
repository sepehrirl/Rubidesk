# Multi-user backend architecture

## Security invariant

A RubiDesk user may access only the Rubika account, encrypted session, and
application data bound to the identity established by the bridge's verified
authentication layer. A request header or body field supplied by the Android
client is never an identity source.

## Target request flow

1. The user registers or signs in to RubiDesk using an app identity.
2. The bridge verifies credentials and issues a cryptographically random,
   opaque bearer token. Only a hash of that token is stored.
3. Middleware validates the token, checks expiry/revocation, and places the
   internal immutable user ID in request context.
4. Every account operation resolves an account manager entry using only that
   context identity.
5. The account manager derives a private storage directory for that user and
   opens that user's encrypted ParsRubika SQLite session.
6. Logout/revocation cancels that user's account listener and closes its
   account without affecting other users.

## Identity and token storage

- Use a durable relational store for app users and sessions.
- Store password verifiers using Argon2id with a unique random salt and
  parameters selected for the deployment budget; never store plaintext
  passwords.
- Generate high-entropy opaque access tokens with crypto/rand; store only a
  SHA-256 token digest, user ID, creation/expiry timestamps, and revocation
  state. Compare token digests in constant time.
- Enforce rate limits for registration and credential verification at the
  edge and bridge. Return generic credential errors.
- Never accept a caller-provided user_id, X-User-ID, or similar field as
  authorization identity.

## Per-user Rubika isolation

- Keep one account lifecycle object per authenticated app user.
- Derive each session path from the internal user ID using a full SHA-256
  digest; never use phone numbers or raw user IDs as filesystem path segments.
- Keep each user's session encryption key separate from the app bearer-token
  secret. Prefer envelope encryption or a KMS-backed per-user key hierarchy
  before production.
- Use a persistent volume or durable encrypted storage. Container-local
  ephemeral disks are not an acceptable production session store.
- Serialize lifecycle transitions per user. Do not hold a global lock while
  performing network I/O; do not allow one user's login/logout to mutate
  another user's account state.

## Data access

All account routes must obtain the authenticated identity from middleware,
then resolve the account for that identity. Chat GUIDs and message identifiers
are not authorization credentials. Every read and send operation must use
the resolved user's account, with tests proving that user A cannot read or
send through user B's account.

## Identity foundation added

The backend now contains password-verifier and access-token primitives:
- Argon2id password hashes with a random per-password salt and bounded
  verification parameters.
- Random 256-bit opaque bearer tokens; only a SHA-256 digest is intended for
  database storage.
- PostgreSQL migration `migrations/0001_identity.sql` for app users and
  revocable, expiring sessions.

The repository now also includes a PostgreSQL-backed identity store for atomic registration, login-session creation, token validation, and session revocation, plus a bounded PostgreSQL connection helper. SQL behavior is covered with mocked database tests. The identity store is now wired into the HTTP service when `DATABASE_URL` is configured. Startup applies the identity migration, and registration, login, session validation, and logout endpoints are protected by a Worker-only credential plus app-user bearer authentication where applicable. These endpoints establish RubiDesk identity only; they do not yet isolate Rubika accounts.

## Delivery sequence

1. **Tenant storage primitive** — deterministic opaque per-user path derivation
   and validation tests. This is the first isolated foundation; it does not
   yet enable multi-user API access.
2. **Durable app identity** — schema, registration/login, password hashing,
   opaque revocable tokens, migration and integration tests.
3. **Authenticated tenant context** — middleware that creates a trusted
   internal identity context; remove the shared bridge-token authorization
   model from user-facing routes.
4. **Account manager** — independent account state, challenge channels,
   cancellation, listener and encrypted session per user.
5. **Route isolation** — bind every chats/messages/auth operation to the
   authenticated user; cross-tenant denial tests.
6. **Persistence and operations** — durable session storage, backup/restore,
   cleanup, rate limits, observability without secrets, and deployment tests.

## Session restoration foundation

ParsRubika's `Account.Start` loads a saved record from its configured store
before deciding whether a new phone sign-in is needed. The bridge now includes
the pure-Go `modernc.org/sqlite` driver required by ParsRubika's SQLite store, and the tenant manager lazily
attempts restore when an authenticated user checks account status after a
process restart. Restore is attempted only when that user's expected regular,
non-empty `.session` file exists. It passes an empty phone number so a missing
or invalid saved credential cannot silently start a new sign-in flow.
Explicit logout deletes only that user's session file; graceful shutdown keeps
session files intact and creates an atomic, owner-only `.backup` copy of each
loaded tenant's encrypted SQLite session after closing its account. Restore
uses that backup if the primary file is missing, and can replace a corrupt
primary only after a backup copy is successfully validated with the same
per-user derived passphrase. Backup files are never exposed through HTTP routes
and are not created by explicit logout. This is a local same-volume recovery
layer, not protection against loss of the entire persistent volume; off-host
encrypted backups and retention/rotation remain future operational work.

This is a restore foundation, not a production persistence guarantee: the
volume must actually be durable, the passphrase must remain stable, and a
restart test against a real persisted session and deployed bridge is still
required.

## Current status — tenant API wired; not production-ready

The per-user account manager is now connected to the public Rubika API routes.
Every `/v1/auth/*`, `/v1/chats*`, and `/v1/messages` request passes through
both Worker-credential validation and app-user bearer-token authentication.
The verified internal user ID is placed in request context by the identity
middleware; route handlers never accept a client-supplied user ID. Account
lifecycle, challenge state, cancellation, account lookup, encrypted session
path, and derived session passphrase are scoped to that user.

The Cloudflare Worker now sends its private bridge credential in
`X-RubiDesk-Worker-Token` and forwards the caller's app-user bearer token
separately. The Android API client requires that app token for every Rubika
account operation. Tests cover bridge-only and missing-user-token rejection,
per-user status/challenge separation, cross-user verification denial, and
logout isolation. Legacy global-account handler code remains in the source
but is not bound to public routes.

Tenant account endpoints also have a per-user in-process rate limit (120 requests per minute); registration/login retain their separate stricter IP-based limiter. This limiter must move to a shared edge/store before horizontally scaling multiple bridge instances.\n\n**Still blocking production:** durable encrypted session storage and recovery,
strict network/origin restriction so the bridge cannot be reached around the
Worker, a shared rate limiter for multiple bridge instances, and end-to-end
testing against a deployed HTTPS Worker and persistent backend. Until those
are complete, do not deploy or claim a live Rubika connection.


## WebSocket lifecycle and reconnect semantics

The ParsRubika account library already owns WebSocket reconnection: `Account.Listen` runs a reconnect loop with exponential backoff, a capped delay, jitter, and a reset after a successful handshake. Keep-alive work is scoped to each connection and is cancelled when that connection drops. RubiDesk must not add a second reconnect loop around this behavior.

The tenant manager treats `authenticated` as the account-session state, not a guarantee that a WebSocket is currently online. A transient socket drop therefore does not immediately clear the account or mark the user signed out; ParsRubika keeps retrying under the same account runner. Only a terminal return from `Listen` while the same attempt is still current marks the tenant `disconnected`. Context cancellation (logout or shutdown) is intentional and must never overwrite the resulting `signed_out` state. A stale runner also cannot overwrite a newer attempt.

Lifecycle tests cover the authenticated state during a reconnect window, terminal listener failure, and logout cancellation. A live Rubika WebSocket outage/recovery test remains an external integration test because it requires the real service.
