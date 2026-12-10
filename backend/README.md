# RubiDesk ParsRubika bridge

This service is the Go account adapter for RubiDesk. It uses ParsRubika v4's
**Account** client (not the Bot API) for the signed-in user's chat list,
message history, sending messages, and live WebSocket updates.

## Important boundaries

- This is a third-party client library for Rubika's encrypted account API. It
  is not an official Rubika Android SDK. Review Rubika's current terms and the
  library's source before connecting a real account.
- The Android app must collect verification codes inside its own trusted UI.
  Never paste SMS codes, two-step passwords, auth keys, or session files into
  GitHub, issue comments, logs, or ChatGPT.
- The bridge never logs phone numbers, verification codes, message bodies, or
  session contents.
- The session database is encrypted at rest using ParsRubika's
  `WithSQLiteSessionPassphrase`. Keep `SESSION_PASSPHRASE` private and back it
  up securely; losing it makes the saved session unreadable.
- Protect the bridge behind the Cloudflare Worker. The Worker secret is sent
  in `X-RubiDesk-Worker-Token`; the Android app never contains this secret.
- Rubika account routes additionally require the authenticated RubiDesk user's
  app bearer token in `Authorization`. A Worker secret alone cannot access an
  account.
- Put the Worker-to-bridge connection behind HTTPS and restrict the bridge
  origin so it cannot be reached directly from the public internet.

## Local development

Use a persistent Docker volume so the encrypted session survives container
recreation:

```sh
docker build -t rubidesk-bridge ./backend

docker run --rm -p 8080:8080 \
  -e RUBIDESK_API_TOKEN='at-least-32-random-bytes-generated-locally' \
  -e SESSION_PASSPHRASE='a-different-at-least-32-byte-random-secret' \
  -e DATABASE_URL='postgres://user:password@db-host:5432/rubidesk?sslmode=require' \
  -v rubidesk-data:/data \
  rubidesk-bridge
```

The two secrets above are examples only. Generate them locally and never
commit them.

## API

- `GET /health`: liveness endpoint.
- `POST /v1/app/register` and `POST /v1/app/login`: require the Worker
  credential; issue an app-user bearer token.
- `GET /v1/app/session` and `POST /v1/app/logout`: require both the Worker
  credential and the app-user bearer token.
- `/v1/auth/*`, `/v1/chats*`, and `/v1/messages`: require both credentials.
  The user identity is taken only from the validated bearer token, never from
  a caller-supplied user ID.

Each authenticated RubiDesk user has independent account state, verification
challenge, cancellation lifecycle, encrypted SQLite session path, and
user-derived session passphrase. The bridge explicitly registers the pure-Go `modernc.org/sqlite` driver,
which satisfies ParsRubika's `database/sql` SQLite driver requirement. On the first account-status request after a
process restart, it detects that user's existing non-empty session file and
asks ParsRubika to load and validate the saved auth record; it does not start a
new phone sign-in during restore. Explicit app logout removes only that user's
session file, while graceful process shutdown preserves it. The manager caps
its in-memory tenant registry at 10,000 users. Verification challenges expire
after five minutes.

## Cloudflare deployment note

The existing Cloudflare Worker remains the edge/API entry point. ParsRubika is
a Go library with a long-running account WebSocket, so it belongs in a Go
container behind the Worker rather than being pasted into the TypeScript
Worker. Cloudflare Containers require the Workers Paid plan. Container disks
are ephemeral by default; before production deployment, session persistence
must be implemented with a durable snapshot or encrypted external storage.
Do not deploy this bridge with an ephemeral session disk and assume the login
will survive a container restart.

## Dependency

- ParsRubika v4.0.0 — LGPL-3.0
- Go 1.23+
