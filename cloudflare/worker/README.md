# RubiDesk Cloudflare gateway

The Worker is the public HTTPS edge for Android. It forwards only the explicit
/v1 auth, chats and messages allow-list to the Go ParsRubika bridge and injects
the private bridge bearer token. The APK must never contain that token.

## Required configuration

Set Worker environment values:
- RUBIDESK_BRIDGE_ORIGIN: HTTPS origin of the deployed Go bridge, without a trailing slash.
- RUBIDESK_API_TOKEN: secret matching the Go bridge environment variable. Store it as a Worker secret.

The bridge must have durable encrypted session storage and HTTPS reachability
before this gateway is configured. Account data is never cached.

## Current deployment state

The source is committed, but the live Worker has no upstream origin or token
configured. API calls return 503 bridge_not_configured until the Go bridge is
deployed and the secrets are configured.
