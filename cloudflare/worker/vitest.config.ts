import { cloudflareTest } from "@cloudflare/vitest-plugin";
import { defineConfig } from "vitest/config";

export default defineConfig({
  plugins: [
    cloudflareTest({
      wrangler: { configPath: "./wrangler.toml" },
      miniflare: {
        bindings: {
          RUBIDESK_BRIDGE_ORIGIN: "https://bridge.test.invalid",
          RUBIDESK_API_TOKEN: "test-worker-secret-not-for-production",
        },
      },
    }),
  ],
});
