// An import link's remote icon is fetched only after Add or Replace.
// Open, redraw, invalid input and Cancel make no request; icon failure
// still saves the provider. Every API, key and external URL is a fixture.
const assert = require("node:assert/strict");
const fs = require("node:fs/promises");
const path = require("node:path");
const { test } = require("node:test");
const { chromium, webkit } = require("playwright");
const assets = process.env.ASSET_DIR || path.resolve(__dirname, "../assets");
const engines = process.env.BROWSER ? [process.env.BROWSER] : ["chromium", "webkit"];

for (const engine of engines) {
  for (const lang of ["en", "zh", "zh-TW", "ja", "de"]) {
    test(`${engine} ${lang}: import icons wait for confirmation`, async (t) => {
      const browser = await (engine === "webkit" ? webkit.launch() : chromium.launch({ channel: "chromium" }));
      t.after(() => browser.close());
      const page = await browser.newPage({ viewport: { width: 900, height: 900 }, reducedMotion: "reduce" });
      page.setDefaultTimeout(7000);
      page.setDefaultNavigationTimeout(60000);
      const errors = [], events = [], foreign = [];
      page.on("pageerror", (e) => errors.push(e.stack || e.message));
      const linked = (id) => ({ id, name: "Icon Relay", chat: "https://relay.example/v1", key: "sk-fixture-icon", icon: "generic", iconUrl: "https://icons.example/logo.png?visitor=" + id });
      const state = { providers: [], presets: [], excluded: [], gateway: { running: true, window: true } };
      await page.route("**/*", async (route) => {
        const req = route.request(), url = new URL(req.url());
        const json = (data) => route.fulfill({ json: data });
        if (url.host !== "magpie.test") { foreign.push(req.url()); return route.abort(); }
        if (url.pathname === "/boot.js") return route.fulfill({ contentType: "text/javascript", body: "window.bootPrefs=" + JSON.stringify({ lang, theme: "light", web: true }) + ";" });
        if (url.pathname === "/api/state") return json({ agents: [], profiles: [], settings: { lang, theme: "light" } });
        if (url.pathname === "/api/providers") return json(state);
        if (url.pathname === "/api/groups") return json({ groups: [], pools: [] });
        if (url.pathname === "/api/import/icon") {
          const body = req.postDataJSON();
          events.push({ action: "icon", body });
          return body.url.endsWith("=failed") ? route.fulfill({ status: 400, json: { error: "fixture icon unavailable" } }) : json({ icon: "generic" });
        }
        if (url.pathname.startsWith("/api/import/")) {
          const id = url.pathname.split("/").pop();
          return json({ provider: linked(id), ...(id === "replace" ? { replaces: "Existing Relay" } : {}) });
        }
        if (url.pathname === "/api/provider/save") { events.push({ action: "save", body: req.postDataJSON() }); return json(state); }
        if (url.pathname === "/api/gateway/trace") return new Promise(() => {});
        if (url.pathname.startsWith("/api/")) return json({});
        const file = path.join(assets, url.pathname === "/" ? "index.html" : url.pathname);
        const contentType = { ".html": "text/html", ".js": "text/javascript", ".css": "text/css", ".svg": "image/svg+xml", ".png": "image/png" }[path.extname(file)];
        try { await route.fulfill({ body: await fs.readFile(file), contentType }); } catch { await route.fulfill({ status: 404, body: "" }); }
      });
      for (const [id, width] of [["cancel", 420], ["add", 1100], ["replace", 420], ["failed", 1100]]) {
        events.length = 0;
        await page.setViewportSize({ width, height: 900 });
        await page.goto("http://magpie.test/?view=providers&import=" + id);
        const ed = page.locator(".editor.import");
        await ed.waitFor();
        await page.evaluate(() => { renderProviders(); return new Promise(requestAnimationFrame); });
        assert.deepEqual(events, [], "opening and redrawing must not fetch the link's icon");
        if (id === "cancel") {
          await ed.locator(".bar button:not(.primary)").click();
          await ed.waitFor({ state: "hidden" });
          assert.deepEqual(events, [], "cancelling must not fetch or save");
          continue;
        }
        await ed.locator(".bar button.primary").click();
        await page.waitForFunction(() => !importing);
        assert.deepEqual(events.map((e) => e.action), ["icon", "save"], "confirmed icon acquisition precedes provider save");
        assert.equal(events[0].body.url, linked(id).iconUrl);
        assert.equal(events[1].body.id, id);
        assert.equal(events[1].body.icon, "generic");
        assert.equal(events[1].body.key, "sk-fixture-icon");
        assert.equal(events[1].body.iconUrl, undefined, "save must not carry a deferred remote URL");
      }
      assert.deepEqual(foreign, [], "the browser never loads the link's external image");
      assert.deepEqual(errors, []);
    });
  }
}
