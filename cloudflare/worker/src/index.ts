export interface Env {
  RUBIDESK_BRIDGE_ORIGIN: string;
  RUBIDESK_API_TOKEN: string;
  RATE_LIMITER: DurableObjectNamespace;
}

type RateLimitConfig = {
  limit: number;
  windowMs: number;
};

type RateLimitState = {
  count: number;
  resetAt: number;
};

const allowedMethods = new Set(["GET", "POST"]);
const allowedPath = /^\\/v1\\/(app\\/(register|login|session|logout)|auth\\/(start|status|verify|restore)|chats(\\/[^/]+\\/messages)?|messages)$/;

async function sha256Hex(value: string): Promise<string> {
  const digest = await crypto.subtle.digest("SHA-256", new TextEncoder().encode(value));
  return Array.from(new Uint8Array(digest), (byte) => byte.toString(16).padStart(2, "0")).join("");
}

async function consumeRateLimit(
  env: Env,
  bucket: string,
  config: RateLimitConfig,
): Promise<Response | null> {
  if (!env.RATE_LIMITER) {
    return Response.json({ error: "rate_limiter_unavailable" }, { status: 503 });
  }
  try {
    const id = env.RATE_LIMITER.idFromName(await sha256Hex(bucket));
    const stub = env.RATE_LIMITER.get(id);
    const result = await stub.fetch("https://rate-limit.internal/consume", {
      method: "POST",
      headers: { "content-type": "application/json" },
      body: JSON.stringify(config),
    });
    if (result.status === 429) {
      return new Response(JSON.stringify({ error: "rate_limit_exceeded" }), {
        status: 429,
        headers: {
          "content-type": "application/json; charset=utf-8",
          "retry-after": result.headers.get("retry-after") ?? "60",
          "cache-control": "no-store",
        },
      });
    }
    if (!result.ok) {
      return Response.json({ error: "rate_limiter_unavailable" }, { status: 503 });
    }
    return null;
  } catch {
    // Fail closed: protected routes must not bypass limits during DO outages.
    return Response.json({ error: "rate_limiter_unavailable" }, { status: 503 });
  }
}

export class RateLimitDO {
  constructor(private readonly state: DurableObjectState) {}

  async fetch(request: Request): Promise<Response> {
    if (request.method !== "POST" || new URL(request.url).pathname !== "/consume") {
      return new Response("Not Found", { status: 404 });
    }

    let config: RateLimitConfig;
    try {
      config = await request.json() as RateLimitConfig;
    } catch {
      return Response.json({ error: "invalid_rate_limit_config" }, { status: 400 });
    }
    if (
      !Number.isSafeInteger(config.limit) || config.limit < 1 || config.limit > 10000 ||
      !Number.isSafeInteger(config.windowMs) || config.windowMs < 1000 || config.windowMs > 86400000
    ) {
      return Response.json({ error: "invalid_rate_limit_config" }, { status: 400 });
    }

    const now = Date.now();
    const outcome = await this.state.storage.transaction(async (txn) => {
      let current = await txn.get<RateLimitState>("bucket");
      if (!current || now >= current.resetAt) {
        current = { count: 0, resetAt: now + config.windowMs };
      }
      if (current.count >= config.limit) {
        return { allowed: false, resetAt: current.resetAt };
      }
      current.count += 1;
      await txn.put("bucket", current);
      return { allowed: true, resetAt: current.resetAt };
    });

    await this.state.storage.setAlarm(outcome.resetAt);
    if (!outcome.allowed) {
      const retryAfter = Math.max(1, Math.ceil((outcome.resetAt - now) / 1000));
      return Response.json(
        { allowed: false },
        { status: 429, headers: { "retry-after": String(retryAfter) } },
      );
    }
    return Response.json({ allowed: true });
  }

  async alarm(): Promise<void> {
    await this.state.storage.delete("bucket");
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
    const isTenantAccountRoute = /^\\/v1\\/(auth\\/(start|status|verify|restore)|chats(\\/[^/]+\\/messages)?|messages)$/.test(url.pathname);
    const isAppSessionRoute = url.pathname === "/v1/app/session" || url.pathname === "/v1/app/logout";
    const clientIP = request.headers.get("cf-connecting-ip")?.trim() || "unknown";
    const authorization = request.headers.get("authorization")?.trim() ?? "";

    if (isIdentityWrite) {
      const limited = await consumeRateLimit(env, `identity:${clientIP}`, { limit: 5, windowMs: 15 * 60 * 1000 });
      if (limited) return limited;
    } else if (isTenantAccountRoute || isAppSessionRoute) {
      const bucket = authorization.startsWith("Bearer ") && authorization.length > 7
        ? `user:${authorization.slice(7)}`
        : `unauthenticated:${clientIP}`;
      const limited = await consumeRateLimit(env, bucket, {
        limit: bucket.startsWith("user:") ? 120 : 20,
        windowMs: 60 * 1000,
      });
      if (limited) return limited;
    }

    const origin = env.RUBIDESK_BRIDGE_ORIGIN.replace(/\\/$/, "");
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
