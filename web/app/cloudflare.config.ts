import { bindings, defineConfig, triggers } from "cf/config";

/** Set when a release is deployed. Without it the Worker runs against a server on this machine. */
const domain = process.env.FACETLINE_DOMAIN ?? "";
const staging = domain.startsWith("staging.");
const zone = staging ? domain.slice("staging.".length) : domain;
const site = domain ? `https://${domain}` : undefined;
/** The Workers Paid plan takes a limit; the Free plan has a fixed one of 10 ms and refuses this setting. */
const cpuMs = process.env.WORKER_CPU_MS;

export default defineConfig({
  worker: {
    name: staging ? "facetline-staging" : "facetline",
    compatibilityDate: "2026-12-01",
    // Only the zone route is covered by our Access and rate-limit policies.
    workersDev: false,
    previewUrls: false,
    env: {
      API_URL: bindings.text(site ?? process.env.API_URL ?? "http://localhost:8080"),
      PUBLIC_URL: bindings.text(site ?? process.env.PUBLIC_URL ?? "http://localhost:5173"),
    },
    limits: cpuMs ? { cpuMs: Number(cpuMs) } : undefined,
    observability: { enabled: true, headSamplingRate: 0.05 },
    // A narrower route without a Worker sends /v1/ to the tunnel (ARCHITECTURE.md, section 10.6).
    triggers: domain ? [triggers.fetch({ pattern: `${domain}/*`, zone })] : [],
  },
});
