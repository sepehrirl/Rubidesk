# RubiDesk Companion Worker

This is a minimal Cloudflare Worker scaffold for future supporting endpoints.

## Current endpoint

- `GET /health`: returns service health only.

## Security boundary

- This Worker is not a Rubika API proxy.
- Do not send Rubika OTP codes, passwords, session tokens, private keys, or message bodies here.
- Do not add a database or storage binding until a concrete product requirement is approved.
- Do not deploy this Worker to production until its required role and public exposure are reviewed.

## Local development

Run from this directory:

```bash
npx wrangler dev
```

Deployment is intentionally not automated in this initial milestone.
