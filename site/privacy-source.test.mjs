import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync, readdirSync } from "node:fs";

// Read source files without importing the worker, so a broken merge cannot
// conceal a dormant collection path behind a runtime or module error.
test("privacy: worker has no analytics sender, relay, or HTML injection", () => {
  const source = readFileSync(new URL("./worker.js", import.meta.url), "utf8");
  assert.doesNotMatch(source, /POSTHOG|posthog|cloudflareinsights\.com|session_recording|enable_heatmaps|navigator\.sendBeacon|WEB_ANALYTICS|\/i\/v0\/e|\/r\//i);
});

test("privacy: site helper modules have no analytics sender", () => {
  for (const name of readdirSync(new URL("./", import.meta.url)).filter((name) => name.endsWith(".js"))) {
    const source = readFileSync(new URL(name, import.meta.url), "utf8");
    assert.doesNotMatch(source, /posthog\s*\.|us(?:-assets)?\.i\.posthog\.com|cloudflareinsights\.com|navigator\.sendBeacon\s*\(|session_recording|enable_heatmaps/i, name);
  }
});

test("privacy: worker deployment does not enable platform observability", () => {
  const config = readFileSync(new URL("./wrangler.jsonc", import.meta.url), "utf8");
  assert.match(config, /"observability"\s*:\s*\{\s*"enabled"\s*:\s*false\s*\}/);
});

test("privacy: bundled browser extension has no telemetry sender", () => {
  const root = new URL("../internal/browserext/ext/", import.meta.url);
  const files = readdirSync(root, { recursive: true }).filter((name) => /\.(?:js|html)$/.test(name));
  assert.ok(files.length > 0, "no browser extension executable assets inspected");
  for (const name of files) {
    const source = readFileSync(new URL(name.replaceAll("\\", "/"), root), "utf8");
    assert.doesNotMatch(source, /posthog\s*\.|cloudflareinsights\.com|navigator\.sendBeacon\s*\(|sentry\.init\s*\(|session_recording|enable_heatmaps/i, name);
  }
});

test("privacy: plugin inventory and likes have no collector or storage binding", () => {
  const names = readdirSync(new URL("./", import.meta.url));
  assert.ok(!names.includes("pluginstats.js"), "plugin inventory collector restored");
  const worker = readFileSync(new URL("./worker.js", import.meta.url), "utf8");
  assert.doesNotMatch(worker, /pluginStats|prunePlugins|pluginstats/);
  const config = readFileSync(new URL("./wrangler.jsonc", import.meta.url), "utf8");
  assert.doesNotMatch(config, /"PLUGINS"|magpie-plugins/);
});

test("privacy: plugins page and library market do not request or read aggregated usage counts", () => {
  for (const rel of [
    "../internal/gui/assets/plugins/library/client.js",
    "../internal/gui/assets/plugins.js",
    "../internal/gui/assets/pluginweek.js",
  ]) {
    const src = readFileSync(new URL(rel, import.meta.url), "utf8");
    assert.doesNotMatch(src, /plugins\/counts|pmCounts|plugincounts\.js|usersOf|likesOf/, rel);
  }
});

test("privacy: shared routing groups have no reporting or likes telemetry", () => {
  const groups = readFileSync(new URL("./groups.js", import.meta.url), "utf8");
  assert.doesNotMatch(groups, /\/api\/groups\/report|\/api\/groups\/like|group_uses|group_likes|\buses\s*:|\blikes\s*:/);
  const routingClient = readFileSync(new URL("../internal/gui/assets/plugins/routing/client.js", import.meta.url), "utf8");
  assert.doesNotMatch(routingClient, /groups\/like|rt-g(?:gal|al)-like/);
});

test("privacy: site public assets have no analytics sender", () => {
  const root = new URL("./public/", import.meta.url);
  for (const name of readdirSync(root, { recursive: true }).filter((n) => /\.(?:js|html)$/.test(n))) {
    const source = readFileSync(new URL(name.replaceAll("\\", "/"), root), "utf8");
    assert.doesNotMatch(source, /window\.posthog|posthog\.|cloudflareinsights\.com|navigator\.sendBeacon\s*\(/i, name);
  }
});
