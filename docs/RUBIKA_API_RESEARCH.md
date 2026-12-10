# Rubika API research — 2026-12-10

## Verified public developer interface

The public Rubika developer documentation currently available at https://rubika.ir/botapi describes creating and managing **bots**:
- Create a bot through BotFather and use its bot token.
- Send HTTPS POST requests to `https://botapi.rubika.ir/v3/{token}/{method}`.
- Receive bot events using `getUpdates` (long polling) or a public HTTPS webhook configured with `updateBotEndpoint`.
- The documentation's examples describe updates delivered to a bot and replies made by that bot.

This is not documentation for replacing the official Rubika Android client or synchronizing a person's full private inbox, contacts, and account session.

## RubiDesk decision

1. Keep the current chat UI backed by clearly labelled local demo data.
2. Do not request or store a user's Rubika password, one-time code, or session token.
3. Do not implement private/undocumented account endpoints or reverse-engineered login/session flows.
4. A future Bot API adapter may be added as a separate optional feature, with a bot token stored only in a protected backend secret store, explicit user configuration, scoped use, and no token in the Android app or source control.
5. Full personal-account integration remains blocked until Rubika publishes or explicitly authorizes a supported client API and its terms can be verified.

## Sources

- Official Rubika Bot API introduction: https://rubika.ir/botapi
- Official documentation states bot creation, token-based POST requests, polling, and HTTPS webhook behavior.

Research status: public Bot API identified; no public, documented, authorized personal-account client API verified for this project.
