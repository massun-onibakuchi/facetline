import { bindings, defineConfig, triggers } from "cf/config";

/** Set when a release is deployed. Without it the Worker runs against a server on this machine. */
const domain = process.env.FACETLINE_DOMAIN ?? "";
const staging = domain.startsWith("staging.");
const zone = staging ? domain.slice("staging.".length) : domain;
const site = domain ? `https://${domain}` : undefined;

export default defineConfig({
  worker: {
    name: staging ? "facetline-staging" : "facetline",
    compatibilityDate: "2026-12-01",
    env: {
      API_URL: bindings.text(site ?? process.env.API_URL ?? "http://localhost:8080"),
      PUBLIC_URL: bindings.text(site ?? "http://localhost:5173"),
    },
    // Staging runs on the Workers Free plan, which has a fixed limit of 10 ms and refuses a setting.
    limits: staging ? undefined : { cpuMs: 50 },
    observability: { enabled: true, headSamplingRate: 0.05 },
    // A narrower route without a Worker sends /v1/ to the tunnel (ARCHITECTURE.md, section 10.6).
    triggers: domain ? [triggers.fetch({ pattern: `${domain}/*`, zone })] : [],
  },
});
