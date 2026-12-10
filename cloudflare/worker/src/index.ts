export interface Env {
  RUBIDESK_BRIDGE_ORIGIN: string;
  RUBIDESK_API_TOKEN: string;
}

const allowedMethods = new Set(["GET", "POST"]);
const allowedPath = /^\/v1\/(app\/(register|login|session|logout)|auth\/(start|status|verify|restore)|chats(\/[^/]+\/messages)?|messages)$/;

export default {
  async fetch(request: Request, env: Env): Promise<Response> {
    const url = new URL(request.url);
    if (request.method === "GET" && url.pathname === "/health") {
      return Response.json({ service: "rubidesk-companion", status: "ok", version: "0.2.0" });
    }
    if (!allowedMethods.has(request.method) || !allowedPath.test(url.pathname)) {
      return new Response("Not Found", { status: 404, headers: { "content-type": "text/plain; charset=utf-8" } });
    }
    if (!env.RUBIDESK_BRIDGE_ORIGIN) {
      return Response.json({ error: "bridge_not_configured" }, { status: 503 });
    }
    const origin = env.RUBIDESK_BRIDGE_ORIGIN.replace(/\/$/, "");
    const upstreamUrl = new URL(origin + url.pathname + url.search);
    if (upstreamUrl.protocol !== "https:") {
      return Response.json({ error: "upstream_must_use_https" }, { status: 503 });
    }
    const isAppIdentityRoute = url.pathname.startsWith("/v1/app/");
    const isTenantAccountRoute = /^\/v1\/(auth\/(start|status|verify|restore)|chats(\/[^/]+\/messages)?|messages)$/.test(url.pathname);
    const headers = new Headers({ accept: "application/json" });
    if (isAppIdentityRoute || isTenantAccountRoute) {
      if (!env.RUBIDESK_API_TOKEN) {
        return Response.json({ error: "bridge_not_configured" }, { status: 503 });
      }
      // The Worker secret proves the request came through this gateway.
      headers.set("x-rubidesk-worker-token", env.RUBIDESK_API_TOKEN);
      // Account routes additionally require the caller's independent app-user token.
      const userAuthorization = request.headers.get("authorization");
      if (userAuthorization && (
        url.pathname === "/v1/app/logout" ||
        url.pathname === "/v1/app/session" ||
        isTenantAccountRoute
      )) {
        headers.set("authorization", userAuthorization);
      }
    }
    const clientIP = request.headers.get("cf-connecting-ip");
    if (clientIP) headers.set("cf-connecting-ip", clientIP);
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
