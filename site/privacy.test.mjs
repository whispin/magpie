import { test } from "node:test";
import assert from "node:assert/strict";
import worker, { served } from "./worker.js";
import { PARTNERS } from "./partners.js";
import { SPONSORS } from "./sponsors.js";
import { readFileSync, readdirSync } from "node:fs";

test("privacy: worker source contains no analytics or session recording sender", () => {
  const source = readFileSync(new URL("./worker.js", import.meta.url), "utf8");
  assert.doesNotMatch(source, /posthog|cloudflareinsights\.com|session_recording|enable_heatmaps|navigator\.sendBeacon|WEB_ANALYTICS/i);
});

test("privacy: public executable assets contain no telemetry sender", () => {
  const root = new URL("./public/", import.meta.url);
  const files = readdirSync(root, { recursive: true }).filter((name) => /\.(?:js|html)$/.test(name));
  assert.ok(files.length > 0, "no public executable assets inspected");
  for (const name of files) {
    const source = readFileSync(new URL(name.replaceAll("\\", "/"), root), "utf8");
    assert.doesNotMatch(source, /posthog\s*\.|cloudflareinsights\.com|navigator\.sendBeacon\s*\(|sentry\.init\s*\(|session_recording|enable_heatmaps|\/v1\/magpie\/omarchy/i, name);
  }
});

test("privacy: public sponsor links bypass the deployed tracking redirector", () => {
  for (const path of ["../README.md", "../README.zh-CN.md", "./public/index.html"]) {
    const text = readFileSync(new URL(path, import.meta.url), "utf8");
    assert.doesNotMatch(text, /(?:href="|\]\()(?:https:\/\/usemagpie\.ai)?\/go\//, path);
  }
});

test("privacy: sponsor destinations carry no referral or campaign attribution", () => {
  for (const sponsor of SPONSORS) {
    for (const where of ["home", "readme"]) {
      if (!sponsor[where]) continue;
      const url = new URL(sponsor[where]);
      assert.equal(url.search, "", `${sponsor.id}/${where} has campaign parameters`);
      assert.doesNotMatch(url.pathname, /\/(?:r|ref|invite)\//i, `${sponsor.id}/${where} has a referral path`);
    }
  }
});

test("privacy: partner and regional destinations carry no attribution", async (t) => {
  for (const partner of PARTNERS) {
    for (const entry of [partner, ...(partner.regions || [])]) {
      for (const where of ["keysUrl", "website"]) {
        if (!entry[where]) continue;
        await t.test(`${partner.id}/${entry.id || "default"}/${where}`, () => {
          const url = new URL(entry[where]);
          assert.equal(url.search, "", "destination has campaign parameters");
          assert.doesNotMatch(url.pathname, /\/(?:r|ref|invite)\//i, "destination has a referral path");
        });
      }
    }
  }
});

test("privacy: partner requests, redirects and HTML send no analytics", async (t) => {
  const previous = globalThis.fetch;
  const outbound = [];
  globalThis.fetch = async (url) => {
    outbound.push(String(url));
    throw new Error("unexpected outgoing request: " + url);
  };
  t.after(() => { globalThis.fetch = previous; });
  const pending = [];
  const ctx = { waitUntil: (promise) => pending.push(promise) };
  const html = "<!doctype html><html><head></head><body>Privacy build</body></html>";
  const env = { ASSETS: { fetch: async () => new Response(html, { headers: { "Content-Type": "text/html" } }) } };
  const ask = (path) => worker.fetch(new Request("https://usemagpie.ai" + path, { headers: { "Accept-Language": "en" } }), env, ctx);
  assert.equal((await ask("/api/partners")).status, 200);
  for (const partner of served(PARTNERS, 0)) {
    for (const entry of [partner, ...(partner.regions || [])]) {
      for (const [field, path] of [["keysUrl", "keys"], ["website", "site"]]) {
        if (!entry[field]) continue;
        const region = entry === partner ? "" : "/" + entry.id;
        const response = await ask(`/go/${partner.id}/${path}${region}`);
        assert.equal(response.status, 302);
        assert.equal(response.headers.get("Location"), entry[field]);
      }
    }
  }
  for (const sponsor of SPONSORS) {
    for (const where of ["home", "readme"]) {
      if (!sponsor[where]) continue;
      const response = await ask(`/go/${sponsor.id}/${where}`);
      assert.equal(response.status, 302);
      assert.equal(response.headers.get("Location"), sponsor[where]);
    }
  }
  for (const path of ["/", "/docs/privacy", "/docs/zh/privacy", "/docs/ja/privacy", "/docs/mcp-router", "/docs/zh/mcp-router", "/docs/ja/mcp-router"]) {
    const response = await ask(path);
    assert.equal(response.status, 200);
    assert.equal(await response.text(), html, "HTML must not gain analytics scripts");
  }
  await Promise.all(pending);
  assert.deepEqual(outbound, [], "no visit or click is sent to a collector");
});

test("privacy: localized vendor guides contain no affiliate attribution", () => {
  for (const lang of ["", "zh/", "ja/"]) {
    const page = readFileSync(new URL(`./public/docs/${lang}kimi.html`, import.meta.url), "utf8");
    const links = [...page.matchAll(/href="(https:[^"]+)"/g)].map((m) => new URL(m[1].replaceAll("&amp;", "&")));
    for (const link of links) assert.equal(link.searchParams.has("aff"), false, `${lang}${link.hostname} includes affiliate attribution`);
  }
});

test("privacy: retired plugin report and like endpoints neither store nor forward data", async (t) => {
  const previous = globalThis.fetch;
  const outgoing = [];
  globalThis.fetch = async (url) => { outgoing.push(String(url)); throw new Error("unexpected network request"); };
  t.after(() => { globalThis.fetch = previous; });
  const stored = [];
  const env = {
    ASSETS: { fetch: async () => new Response("not found", { status: 404 }) },
    PLUGINS: { prepare(sql) { stored.push(sql); throw new Error("removed collector accessed storage"); } },
  };
  const pending = [];
  const ctx = { waitUntil(p) { pending.push(p); } };
  for (const path of ["report", "like"]) {
    const req = new Request(`https://usemagpie.ai/api/plugins/${path}`, {
      method: "POST", headers: { "Content-Type": "application/json", "CF-Connecting-IP": "192.0.2.10" },
      body: JSON.stringify({ id: "a".repeat(32), plugins: ["private-plugin"], plugin: "private-plugin", on: true }),
    });
    assert.equal((await worker.fetch(req, env, ctx)).status, 404, path);
  }
  await Promise.all(pending);
  assert.deepEqual(stored, [], "no installed-plugin or address metadata reaches storage");
  assert.deepEqual(outgoing, [], "no plugin metadata leaves the worker");
});
