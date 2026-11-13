// Run with Node's test runner and Playwright on the module path; see README.md.
// The privacy build has no telemetry controls or collector page. Settings
// still renders without errors in every language; the API is faked here.
const assert = require("node:assert/strict");
const fs = require("node:fs/promises");
const path = require("node:path");
const { test } = require("node:test");
const { chromium, webkit } = require("playwright");
const { watchSettingsReads, settingsDrawn } = require("./reader.cjs");

const assets = path.resolve(__dirname, "../assets");

function serve(lang, settings, saved) {
  return async (route) => {
    const req = route.request(), url = new URL(req.url());
    const json = (data) => route.fulfill({ json: data });
    if (url.pathname === "/boot.js") return route.fulfill({ contentType: "text/javascript", body: `window.bootPrefs = {lang:"${lang}",theme:"light",web:true};` });
    if (url.pathname === "/wails/runtime.js") return route.fulfill({ contentType: "text/javascript", body: "export const Window = {};" });
    if (url.pathname === "/api/state") return json({ agents: [], profiles: [], settings });
    if (url.pathname === "/api/settings") {
      if (req.method() === "POST") { const b = req.postDataJSON(); saved.push(b); Object.assign(settings, b); }
      return json(settings);
    }
    if (url.pathname === "/api/providers") return json({ providers: [], presets: [], excluded: [], gateway: { running: true, window: true } });
    if (url.pathname === "/api/groups") return json({ groups: [], models: [] });
    if (url.pathname === "/api/plugins") return json({ plugins: [] });
    if (url.pathname.startsWith("/api/")) return json({});
    const file = path.join(assets, url.pathname === "/" ? "index.html" : url.pathname);
    const contentType = { ".html": "text/html", ".js": "text/javascript", ".css": "text/css", ".svg": "image/svg+xml", ".png": "image/png" }[path.extname(file)];
    try { await route.fulfill({ body: await fs.readFile(file), contentType }); } catch { await route.fulfill({ status: 404, body: "" }); }
  };
}

const words = {
  en: { count: "Count me as a user", share: "Share the agents, providers, models and plugins I use", personal: "Mask personal data", on: "On", off: "Off" },
  zh: { count: "计入用户数", share: "分享我用的 agent、provider、模型和插件", personal: "脱敏个人信息", on: "开启", off: "关闭" },
};

for (const engine of (process.env.BROWSER ? [process.env.BROWSER] : ["chromium", "webkit"])) {
  for (const lang of ["en", "zh", "zh-TW", "ja", "de"]) {
    const w = words[lang] || words.en;
    test(`${engine} ${lang}: Privacy has no telemetry sharing controls`, async (t) => {
      const browser = await (engine === "webkit" ? webkit.launch() : chromium.launch({ channel: "chromium" }));
      t.after(() => browser.close());
      const errors = [];
      const settings = { theme: "light", lang, tray: "panel", currency: "usd" }, saved = [];
      const context = await browser.newContext({ viewport: { width: 900, height: 760 }, reducedMotion: "reduce" });
      const page = await context.newPage();
      page.setDefaultTimeout(5000);
      page.setDefaultNavigationTimeout(60000);
      page.on("pageerror", (e) => errors.push(e.message));
      await page.route("**/*", serve(lang, settings, saved));
      await watchSettingsReads(page);
      await page.goto("http://magpie.test/?view=settings&tab=privacy");
      await settingsDrawn(page); // rows found are the ones that stay (#1659)
      assert.equal(await page.getByText(w.count, { exact: true }).count(), 0);
      assert.equal(await page.getByText(w.share, { exact: true }).count(), 0);
      assert.equal(await page.locator("#setTab-otel, #setPage-otel").count(), 0);
      assert.deepEqual(saved, []);
      await page.goto("http://magpie.test/?view=settings&tab=usage");
      await settingsDrawn(page);
      assert.equal(await page.locator("#barkRow, #barkDailyRow").count(), 0);
      assert.equal(await page.locator("#turnDoneSegs").count(), 1, "local notification controls remain");
      await page.goto("http://magpie.test/?view=settings&tab=network");
      await settingsDrawn(page);
      assert.equal(await page.locator("#updateProxyRow").count(), 0, "retired updater has no proxy control");
      assert.equal(await page.locator("#updateSourceRow").count(), 0, "retired updater has no source control");
      assert.equal(await page.locator("#pluginProxyRow").count(), 1, "plugin downloads keep their proxy control");
      await context.close();
      assert.deepEqual(errors, []);
    });
  }
}
