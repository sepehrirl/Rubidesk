import { env } from "cloudflare:workers";
import { describe, expect, it } from "vitest";

describe("RateLimitDO", () => {
  it("allows requests up to the configured limit and rejects the next one", async () => {
    const id = env.RATE_LIMITER.idFromName("test-limit-" + crypto.randomUUID());
    const limiter = env.RATE_LIMITER.get(id);

    expect(await limiter.consume(2, 60_000)).toEqual({ allowed: true, retryAfter: 0 });
    expect(await limiter.consume(2, 60_000)).toEqual({ allowed: true, retryAfter: 0 });

    const rejected = await limiter.consume(2, 60_000);
    expect(rejected.allowed).toBe(false);
    expect(rejected.retryAfter).toBeGreaterThan(0);
  });

  it("keeps independent buckets isolated", async () => {
    const first = env.RATE_LIMITER.get(
      env.RATE_LIMITER.idFromName("test-isolation-a-" + crypto.randomUUID()),
    );
    const second = env.RATE_LIMITER.get(
      env.RATE_LIMITER.idFromName("test-isolation-b-" + crypto.randomUUID()),
    );

    expect(await first.consume(1, 60_000)).toEqual({ allowed: true, retryAfter: 0 });
    expect(await first.consume(1, 60_000)).toMatchObject({ allowed: false });
    expect(await second.consume(1, 60_000)).toEqual({ allowed: true, retryAfter: 0 });
  });

  it("rejects invalid limiter settings", async () => {
    const limiter = env.RATE_LIMITER.get(
      env.RATE_LIMITER.idFromName("test-invalid-" + crypto.randomUUID()),
    );

    await expect(limiter.consume(0, 60_000)).rejects.toThrow("invalid_rate_limit_config");
    await expect(limiter.consume(1, 100)).rejects.toThrow("invalid_rate_limit_config");
  });
});
