# Private RubiDesk bridge deployment

This deployment keeps the Go bridge and PostgreSQL off the public host
interface. Only the Cloudflare Tunnel connector publishes a route to the
bridge. The Docker Compose file intentionally contains no host port mapping
for either service.

## Before starting

1. Provision a server with Docker Engine and the Docker Compose plugin.
2. In Cloudflare Zero Trust, create a remotely-managed Tunnel and add a
   public hostname such as `bridge.example.com` with service
   `http://bridge:8080`. Use the exact service hostname `bridge` and port
   `8080`; the connector runs on the same Compose network.
3. Do not create a DNS-only A/AAAA record pointing at the server. The hostname
   must be routed through the Tunnel. Do not attach a Worker route to this
   bridge hostname; it is the Worker upstream hostname.
4. Copy `.env.example` to `.env`. Replace every placeholder, use independent
   cryptographically random secrets of at least 32 bytes, and pin
   `CLOUDFLARED_IMAGE` to an explicit version. Keep `.env` private.
5. Set the Worker's `RUBIDESK_BRIDGE_ORIGIN` to
   `https://bridge.example.com`, and set its `RUBIDESK_API_TOKEN` secret to
   exactly the same value as the bridge's `RUBIDESK_API_TOKEN`.

Generate independent URL-safe values for the bridge secrets, for example
with a trusted password manager or a cryptographically secure random
generator. Never commit `.env`, paste secrets into chat, or put the bridge
credential in the Android app.

## Start

From this directory, after configuring `.env`:

```sh
docker compose --env-file .env config
docker compose --env-file .env up -d --build
docker compose --env-file .env ps
docker compose --env-file .env logs --tail=100 bridge cloudflared
```

The first command validates Compose interpolation and renders the effective
configuration. Review it locally before starting. The PostgreSQL database and
encrypted per-user session directory use named persistent volumes.

## Network and origin verification

- The bridge listens on container port 8080 and is only exposed to the private
  Compose network. There is intentionally no `ports:` entry.
- The bridge container uses a read-only root filesystem, drops all Linux
  capabilities, enables `no-new-privileges`, and has only a small `/tmp`
  tmpfs plus the persistent `/data` volume writable.
- The bridge health check must pass before the Tunnel connector starts.
- Do not add a host port mapping, public reverse proxy, or public load-balancer
  route to the bridge.
- At the host firewall and cloud-provider firewall, allow only the
  administration access you need. The bridge needs no inbound public port;
  Cloudflare Tunnel establishes outbound connections.
- Configure the Tunnel hostname to target `http://bridge:8080` from the
  connector container. Do not target the host's public IP.
- The Worker must use the Tunnel hostname as its HTTPS upstream and continue
  injecting the private `X-RubiDesk-Worker-Token`.
- Check that the host has no listener published for bridge port 8080. From a
  separate network, a direct request to the server's public IP on port 8080
  must fail. The public Tunnel hostname should return the bridge health
  response at `/health`.
- Keep `/health` informational only; it is not an authentication mechanism.

Cloudflare Tunnel removes the need to expose an inbound bridge port. It does
not replace app-user authentication, the Worker-to-bridge secret, rate
limiting, secure host administration, or backups.

## Operations

```sh
docker compose --env-file .env logs -f bridge cloudflared
docker compose --env-file .env pull cloudflared
docker compose --env-file .env up -d cloudflared
```

Back up both named volumes. Test restoring them before production use.
PostgreSQL holds app identity records; `rubidesk_sessions` holds encrypted
Rubika session files. Losing either volume has different consequences.

Do not run `docker compose down -v` on a live installation: it deletes the
persistent database and session volumes. Rotate the Worker and bridge
credential together if it is exposed.

## Not yet production-verified

This is a deployment template, not a deployed service. A real deployment still
needs a configured Tunnel, pinned image, secrets, firewall review, backups,
restore drill, and end-to-end tests through the Worker. Do not claim origin
protection is active until the direct-IP test has been performed from outside
the server network.
