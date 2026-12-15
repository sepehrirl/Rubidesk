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
if not bridge.get("read_only"):
    raise SystemExit("bridge root filesystem must be read-only")
if "no-new-privileges:true" not in bridge.get("security_opt", []):
    raise SystemExit("bridge must disable privilege escalation")
if "ALL" not in bridge.get("cap_drop", []):
    raise SystemExit("bridge must drop all Linux capabilities")
if not bridge.get("healthcheck", {}).get("test"):
    raise SystemExit("bridge must have a health check")
if tunnel.get("depends_on", {}).get("bridge", {}).get("condition") != "service_healthy":
    raise SystemExit("cloudflared must wait for a healthy bridge")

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

print("Compose topology checks passed: private bridge/database, hardened bridge, health-gated Tunnel, and persistent volumes.")
