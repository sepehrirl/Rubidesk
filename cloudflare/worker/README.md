# RubiDesk Cloudflare gateway

The Worker is the public HTTPS edge for Android. It forwards only the explicit
API allow-list to the Go bridge. The APK must never contain the private
Worker-to-bridge bearer token.

## Required configuration

Set Worker environment values:
- `RUBIDESK_BRIDGE_ORIGIN`: HTTPS origin of the deployed Go bridge, without a trailing slash.
- `RUBIDESK_API_TOKEN`: secret matching the Go bridge environment variable. Required for legacy bridge routes; store it as a Worker secret.

The Go bridge also needs:
- `DATABASE_URL`: PostgreSQL connection URL. On startup the bridge applies the checked-in identity schema migration.
- `RUBIDESK_API_TOKEN`: private Worker-to-bridge credential.
- `SESSION_PASSPHRASE`: encrypted ParsRubika session passphrase.
- `DATA_DIR`: persistent writable data directory.

## App identity API

- `POST /v1/app/register` — JSON `{ "username": "...", "password": "..." }`; returns a one-time bearer access token.
- `POST /v1/app/login` — same JSON shape; returns a new bearer access token.
- `POST /v1/app/logout` — requires the user's `Authorization: Bearer ...` token and revokes that session.

Identity routes require the private Worker credential in a dedicated header; the user bearer token is forwarded separately only for logout. Direct requests to the bridge origin are rejected, so restrict origin access to Cloudflare. Registration and login are rate-limited in each Go bridge process (5 requests per client IP per 15 minutes). Deployments with multiple bridge instances must add a shared/edge rate limiter.

The bridge currently uses one process-local Rubika account for legacy chat routes. App identity is not yet a safe tenant boundary for Rubika chats; do not expose those routes as user-authenticated until per-user account/session isolation is implemented and tested.

## Current deployment state

The source is committed, but no live upstream, database, or secrets are configured here. The Worker is not deployed or end-to-end verified.
