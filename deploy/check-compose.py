#!/usr/bin/env python3
"""Validate the rendered Compose topology without printing interpolated secrets."""

import json
import sys

config = json.load(sys.stdin)
services = config.get("services", {})
required = {"postgres", "bridge", "cloudflared"}
missing = required - services.keys()
if missing:
    raise SystemExit(f"missing services: {', '.join(sorted(missing))}")

bridge = services["bridge"]
postgres = services["postgres"]
tunnel = services["cloudflared"]

if bridge.get("ports"):
    raise SystemExit("bridge must not publish host ports")
if postgres.get("ports"):
    raise SystemExit("postgres must not publish host ports")
if "8080" not in bridge.get("expose", []):
    raise SystemExit("bridge must expose 8080 only to its Docker network")

bridge_volumes = bridge.get("volumes", [])
if not any(v.get("source") == "rubidesk_sessions" and v.get("target") == "/data" for v in bridge_volumes):
    raise SystemExit("bridge must persist encrypted sessions in rubidesk_sessions")
postgres_volumes = postgres.get("volumes", [])
if not any(v.get("source") == "rubidesk_postgres" and v.get("target") == "/var/lib/postgresql/data" for v in postgres_volumes):
    raise SystemExit("postgres must persist its database")

bridge_networks = set(bridge.get("networks", {}))
tunnel_networks = set(tunnel.get("networks", {}))
if not bridge_networks.intersection(tunnel_networks):
    raise SystemExit("cloudflared and bridge must share a private Docker network")
if "bridge" not in tunnel.get("depends_on", {}):
    raise SystemExit("cloudflared must start after the bridge service is created")

print("Compose topology checks passed: no public bridge/database ports; persistent volumes; shared Tunnel network.")
