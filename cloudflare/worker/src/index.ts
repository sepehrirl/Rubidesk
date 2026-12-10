export interface Env {
  RUBIDESK_BRIDGE_ORIGIN: string;
  RUBIDESK_API_TOKEN: string;
}

const allowedMethods = new Set(["GET", "POST"]);
const allowedPath = /^\/v1\/(app\/(register|login|session|logout)|auth\/(start|status|verify)|chats(\/[^/]+\/messages)?|messages)$/;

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
    const headers = new Headers({ accept: "application/json" });
    if (isAppIdentityRoute) {
      if (!env.RUBIDESK_API_TOKEN) {
        return Response.json({ error: "bridge_not_configured" }, { status: 503 });
      }
      // Worker credential and user session token use separate headers.
      headers.set("x-rubidesk-worker-token", env.RUBIDESK_API_TOKEN);
      const userAuthorization = request.headers.get("authorization");
      if ((url.pathname === "/v1/app/logout" || url.pathname === "/v1/app/session") && userAuthorization) {
        headers.set("authorization", userAuthorization);
      }
    } else {
      if (!env.RUBIDESK_API_TOKEN) {
        return Response.json({ error: "bridge_not_configured" }, { status: 503 });
      }
      headers.set("authorization", "Bearer " + env.RUBIDESK_API_TOKEN);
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
