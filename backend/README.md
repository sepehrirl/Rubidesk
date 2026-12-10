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
- Protect every non-health endpoint with a high-entropy `RUBIDESK_API_TOKEN`.
  Put the app-to-bridge connection behind HTTPS. Do not expose port 8080
  directly to the public internet.

## Local development

Use a persistent Docker volume so the encrypted session survives container
recreation:

```sh
docker build -t rubidesk-bridge ./backend

docker run --rm -p 8080:8080 \
  -e RUBIDESK_API_TOKEN='replace-with-a-long-random-value' \
  -e SESSION_PASSPHRASE='replace-with-a-different-long-random-value' \
  -v rubidesk-data:/data \
  rubidesk-bridge
```

The two secrets above are examples only. Generate them locally and never
commit them.

## API

All routes except `GET /health` require
`Authorization: Bearer <RUBIDESK_API_TOKEN>`.

| Method | Route | Purpose |
|---|---|---|
| GET | `/health` | Liveness check |
| POST | `/v1/auth/start` | Start a Rubika account sign-in using `{"phone":"..." }` |
| GET | `/v1/auth/status` | Read sign-in state and the current challenge hint |
| POST | `/v1/auth/verify` | Submit a code/password from the app UI |
| GET | `/v1/chats` | Fetch the signed-in account's chats |
| GET | `/v1/chats/{guid}/messages` | Fetch the latest 50 messages |
| POST | `/v1/messages` | Send `{"object_guid":"...","text":"..." }` |

Authentication is a two-step flow: start the attempt, poll status until a
challenge appears, then submit the code or two-step password through the app.
The challenge expires after five minutes. The service keeps one account session
per container instance in this first bridge version.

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
