import { DurableObject } from "cloudflare:workers";

export interface Env {
  RUBIDESK_BRIDGE_ORIGIN: string;
  RUBIDESK_API_TOKEN: string;
  RATE_LIMITER: DurableObjectNamespace<RateLimitDO>;
}

type RateLimitState = {
  count: number;
  reset_at: number;
};

const allowedMethods = new Set(["GET", "POST"]);
const allowedPath = /^\/v1\/(app\/(register|login|session|logout)|auth\/(start|status|verify|restore)|chats(\/[^/]+\/messages)?|messages)$/;

async function sha256Hex(value: string): Promise<string> {
  const digest = await crypto.subtle.digest("SHA-256", new TextEncoder().encode(value));
  return Array.from(new Uint8Array(digest), (byte) => byte.toString(16).padStart(2, "0")).join("");
}

async function consumeRateLimit(
  env: Env,
  bucket: string,
  limit: number,
  windowMs: number,
): Promise<Response | null> {
  if (!env.RATE_LIMITER) {
    return Response.json({ error: "rate_limiter_unavailable" }, { status: 503 });
  }
  try {
    const id = env.RATE_LIMITER.idFromName(await sha256Hex(bucket));
    const result = await env.RATE_LIMITER.get(id).consume(limit, windowMs);
    if (!result.allowed) {
      return new Response(JSON.stringify({ error: "rate_limit_exceeded" }), {
        status: 429,
        headers: {
          "content-type": "application/json; charset=utf-8",
          "retry-after": String(result.retryAfter),
          "cache-control": "no-store",
        },
      });
    }
    return null;
  } catch {
    return Response.json({ error: "rate_limiter_unavailable" }, { status: 503 });
  }
}

export class RateLimitDO extends DurableObject<Env> {
  constructor(ctx: DurableObjectState, env: Env) {
    super(ctx, env);
    this.ctx.storage.sql.exec(
      "CREATE TABLE IF NOT EXISTS rate_limits (id INTEGER PRIMARY KEY CHECK (id = 1), count INTEGER NOT NULL, reset_at INTEGER NOT NULL)"
    );
  }

  async consume(
    limit: number,
    windowMs: number,
  ): Promise<{ allowed: boolean; retryAfter: number }> {
    if (
      !Number.isSafeInteger(limit) || limit < 1 || limit > 10000 ||
      !Number.isSafeInteger(windowMs) || windowMs < 1000 || windowMs > 86400000
    ) {
      throw new Error("invalid_rate_limit_config");
    }

    const now = Date.now();
    const rows = this.ctx.storage.sql
      .exec<RateLimitState>("SELECT count, reset_at FROM rate_limits WHERE id = 1")
      .toArray();
    let current = rows[0];

    if (!current || now >= current.reset_at) {
      current = { count: 0, reset_at: now + windowMs };
    }

    if (current.count >= limit) {
      await this.ctx.storage.setAlarm(current.reset_at);
      return {
        allowed: false,
        retryAfter: Math.max(1, Math.ceil((current.reset_at - now) / 1000)),
      };
    }

    current.count += 1;
    this.ctx.storage.sql.exec(
      "INSERT INTO rate_limits (id, count, reset_at) VALUES (1, ?, ?) ON CONFLICT(id) DO UPDATE SET count = excluded.count, reset_at = excluded.reset_at",
      current.count,
      current.reset_at,
    );
    await this.ctx.storage.setAlarm(current.reset_at);
    return { allowed: true, retryAfter: 0 };
  }

  async alarm(): Promise<void> {
    this.ctx.storage.sql.exec("DELETE FROM rate_limits WHERE id = 1");
  }
}

export default {
  async fetch(request: Request, env: Env): Promise<Response> {
    const url = new URL(request.url);
    if (request.method === "GET" && url.pathname === "/health") {
      return Response.json({ service: "rubidesk-companion", status: "ok", version: "0.3.0" });
    }
    if (!allowedMethods.has(request.method) || !allowedPath.test(url.pathname)) {
      return new Response("Not Found", { status: 404, headers: { "content-type": "text/plain; charset=utf-8" } });
    }
    if (!env.RUBIDESK_BRIDGE_ORIGIN) {
      return Response.json({ error: "bridge_not_configured" }, { status: 503 });
    }

    const isIdentityWrite = request.method === "POST" &&
      (url.pathname === "/v1/app/register" || url.pathname === "/v1/app/login");
    const isTenantAccountRoute = /^\/v1\/(auth\/(start|status|verify|restore)|chats(\/[^/]+\/messages)?|messages)$/.test(url.pathname);
    const isAppSessionRoute = url.pathname === "/v1/app/session" || url.pathname === "/v1/app/logout";
    const clientIP = request.headers.get("cf-connecting-ip")?.trim() || "unknown";
    const authorization = request.headers.get("authorization")?.trim() ?? "";

    if (isIdentityWrite) {
      const limited = await consumeRateLimit(env, "identity:" + clientIP, 5, 15 * 60 * 1000);
      if (limited) return limited;
    } else if (isTenantAccountRoute || isAppSessionRoute) {
      const authenticated = authorization.startsWith("Bearer ") && authorization.length > 7;
      const bucket = authenticated
        ? "user:" + authorization.slice(7)
        : "unauthenticated:" + clientIP;
      const limited = await consumeRateLimit(env, bucket, authenticated ? 120 : 20, 60 * 1000);
      if (limited) return limited;
    }

    const origin = env.RUBIDESK_BRIDGE_ORIGIN.replace(/\/$/, "");
    const upstreamUrl = new URL(origin + url.pathname + url.search);
    if (upstreamUrl.protocol !== "https:") {
      return Response.json({ error: "upstream_must_use_https" }, { status: 503 });
    }

    const isAppIdentityRoute = url.pathname.startsWith("/v1/app/");
    const headers = new Headers({ accept: "application/json" });
    if (isAppIdentityRoute || isTenantAccountRoute) {
      if (!env.RUBIDESK_API_TOKEN) {
        return Response.json({ error: "bridge_not_configured" }, { status: 503 });
      }
      headers.set("x-rubidesk-worker-token", env.RUBIDESK_API_TOKEN);
      if (authorization && (
        url.pathname === "/v1/app/logout" ||
        url.pathname === "/v1/app/session" ||
        isTenantAccountRoute
      )) {
        headers.set("authorization", authorization);
      }
    }
    if (clientIP !== "unknown") headers.set("cf-connecting-ip", clientIP);
    const contentType = request.headers.get("content-type");
    if (contentType) headers.set("content-type", contentType);

    const upstream = await fetch(upstreamUrl, {
      method: request.method,
      headers,
      body: request.method === "POST" ? request.body : undefined,
      redirect: "error",
    });
    return new Response(upstream.body, {
      status: upstream.status,
      headers: {
        "content-type": upstream.headers.get("content-type") ?? "application/json",
        "cache-control": "no-store",
        "x-content-type-options": "nosniff",
      },
    });
  },
} satisfies ExportedHandler<Env>;
