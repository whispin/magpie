import { test } from "node:test";
import assert from "node:assert/strict";
import worker from "./worker.js";
import { PARTNERS } from "./partners.js";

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
  const partner = PARTNERS.find((p) => p.keysUrl || p.website);
  if (partner) assert.equal((await ask(`/go/${partner.id}/${partner.keysUrl ? "keys" : "site"}`)).status, 302);
  for (const path of ["/", "/docs/privacy"]) {
    const response = await ask(path);
    assert.equal(response.status, 200);
    assert.equal(await response.text(), html, "HTML must not gain analytics scripts");
  }
  await Promise.all(pending);
  assert.deepEqual(outbound, [], "no visit or click is sent to a collector");
});
