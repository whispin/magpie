# Privacy source audit — 2026-12-02

## Reviewed source

Fork head before this merge: `07adc4941` (`docs: require a privacy audit before every commit and push`). Upstream merged: `yetone/magpie` `811e0cf0289d7eb6a7c76f01a683425d11a3c461` (tag v0.1.5367, `upstream/main`, 36 commits ahead of `92a30f5267`), which is itself 132 commits ahead of the previously merged upstream `de6fbdf8e`. 621 files changed against our head, 160 added, none deleted. The final tree is the merge commit that carries this file.

A first attempt at merging `92a30f5267` was verified in a working tree that was never committed and was lost again; it was redone together with these 36 commits, and every conflict resolution and check below was applied and re-run on this tree.

## Source disposition

- Removed or kept removed from incoming upstream code across Go packages, embedded GUI/gateway assets, and `site/`:
  - **Shared routing group likes and use counts (restored by upstream)** — `internal/groupshare/groupshare.go` upstream had `Like`, `Liked` and `Report` (posting `stats.InstallID`-keyed import lists to `usemagpie.ai/api/groups/{like,report}`), plus `Ever`/`Liked` record fields. Kept removed: the merged file has no `Like`/`Liked`/`Report`/`api/groups/`, and no `groupshare.Like|Report` caller in `internal/gui`.
  - **Routing gallery like button and "used by" count (restored by upstream)** — upstream re-added `likeButton`, the `HEART` glyph, `rt-gal-like` cards and the `used by {n}` fact in `internal/gui/assets/plugins/routing/client.js`. Kept removed: the merged client has no `likeButton`. Upstream's unrelated gallery stage (`galFlow`), models fold (`galModels`), `ruleLine`, `moveLine` and `planRest` are kept.
  - **Group page like button and report/like API** — `site/groups.js` upstream had re-added a `/api/groups/like` sender, a `magpie.web` browser id in localStorage, the `like` line in three languages, the `HEART` glyph, the like-button markup and its CSS, and a `connect-src 'self'` CSP widening. Kept removed: the page has no like control, no browser id, no `/api/groups/report` or `/api/groups/like` route and no `connect-src`. Upstream's unrelated caption `fit()`, `said`, `ResizeObserver` and reduced-motion CSS fixes are kept.
  - **Group endpoint holdback** — `site/groups.test.mjs`: kept our test "report and like endpoints are gone; prune still drops old asks", dropped upstream's report/like/use-count tests, and replaced upstream's like-button/`connect-src` assertions with `class="like"` and `fetch("/api/groups/like"` being absent. `site/privacy-source.test.mjs` still holds `site/groups.js` to no `/api/groups/report`, `/api/groups/like`, `group_uses`, `group_likes`, `uses:` or `likes:`.
  - **Remote update ask** — `internal/gateway/remote_update.go` conflict: kept our answer (`state: unsupported`, `why: source`, `Version` always set) rather than upstream's `selfUpdater.Load()` / `log.Printf` path. `TestPrivacyBuildContainsNoRemoteUpdateSenders` stays green.
  - **Update source picker and update webhook** — `internal/gui/assets/app.js` conflict: kept our `mirroredit.js` Download-source line rather than upstream's `updatesource.js`/`updatehook.js` (`modDraw("renderUpdateMirror", …)`) block.
  - **Auto-install of a download (`update.Settle` / `Forward` / `Settled`)** — `internal/update/install.go` conflict: upstream had grown a full installer. Kept the privacy stubs (`Settle` → `"", ""`, `Forward` → `ErrDisabled`, `Settled` and `forwards` no-ops, `isDownload` → false) so the build never installs or switches to an executable of unknown provenance. The helpers the rest of the package still calls (`downloadFolder`, `fileVersion`, `AskFolder`, `ErrNeedsAdmin`, `ErrDownloadFolder`) are retained for the companion/stage-cleanup code, but settle no install. `internal/update/install_test.go` (upstream's installer tests) stays deleted; `privacy_install_test.go` holds the stubs to refusing.
  - **Windows beside-an-administrator launch** — `internal/gui/app.go` conflict: took upstream's `stopBesideElevated()` guard only, dropping its `askInstallFolder()`/`update.Settle()`/`update.Forward()` startup block.
  - **Docs** — `docs/reference.md`: the `install-id`/`stats-sent` line stays "inert; this build never reads or sends them" (upstream's "the user count's random id and the last day it went" is kept out); upstream's `runtimes/bun/` note is kept. `docs/subsystems/providers-accounts.md`: kept our Pasted-environment row and Saved-proxies row (no "app updates"), dropped upstream's duplicate Pasted row, and rewrote the Routing-groups row's gallery sentence so it no longer describes the removed daily report, use counts and likes.
  - **Generated search index** — `site/public/search/{en,ja,zh}.json` conflicts resolved to our side and regenerated (see below).
- Kept after audit as non-telemetry or user-configured functionality:
  - **Plugin automatic updates** (`internal/plugin/autoupdate.go`, `pluginupdates.js`, `agentsupdateall.js`): per-plugin, user-set switch over the existing npm/Plugin updates path; no vendor reporting.
  - **Bun kept in `~/.config/magpie/runtimes`** (`internal/appdir/runtime.go`) and the `runtimes/bun/` note: local install location only.
  - **Contributor deck** (`/cards`: `site/deck/`, `site/public/deck.js`, `site/deck/build.mjs`, `deck.test.mjs`): a static WebGL page over checked-in `public/contributors/` JSON; its only fetch is `/contributors/deck.json` and `/img/magpie-small.svg` on its own origin; no beacon, no analytics.
  - **New agent and gateway features** (`internal/agent/popagent.go`, `protocol_kept.go`, `internal/gateway/{review,moves,client_fwd,gather_messages,effort_clamp,video_model}.go`, `internal/gui/{elevated*,assets/{keyeye,modelsfresh,quotagroups}.js}`, `internal/provider/{agy_asked,modelproxy,opencode_listed,quota_groups,quota_models_off}.go`, `internal/sessions/carry_*`, `stepcode.go`, `transcript_zcode.go`, `internal/update/swap_*`): local routing, proxy choice, quota and session features; none carries an install id or a reporting sender.
  - **`/api/stat*` grep hits**: all are `/api/state`, the local page API; no statistics endpoint exists.
- Extended guards: none added this round; the existing `internal/settings/privacy_source_test.go`, `privacy_build_test.go`, `internal/update/privacy*.go` tests, `site/privacy-source.test.mjs` and `site/privacy.test.mjs` cover each path above.

## Test-only changes made while merging

- `internal/update/install_test.go`: dropped (upstream installer tests for code the privacy build does not have).
- `internal/gui/tests/settings-update-source.test.cjs`: dropped (tests the removed update-source picker).
- `site/groups.test.mjs`: kept our "report and like endpoints are gone" test; dropped upstream's report/like/use tests and the gallery like-button and `fetch("/api/groups/like"` assertions.

## Observed verification (Linux arm64, Go 1.27.4, Node 24.22.3)

See the merge commit message for the exact commands and outcomes. Run on this tree after the merge commit: `go build -tags nogui ./...`, `go vet` on the touched packages, `go test` for `internal/settings`, `internal/update`, `internal/plugin`, `internal/groupshare`, `internal/backup` and the `TestPrivacy` set in `internal/gui`, `cd site && node docs-index.mjs`, and the `site/` `node --test` suite.

## Unverified limits

- Native `internal/gui` build (no `gtk4`/`webkitgtk-6.0` on this host) and the Playwright GUI specs (`internal/gui/tests/*.test.cjs` need a `playwright` install and browser revisions); `group-share.test.cjs` was reviewed, not run, and its gallery section already asserts no `.rt-gal-like` control.
- `bun site/deck/build.mjs` was not run (`bun` is not on `PATH`); `deck.test.mjs` checks the checked-in `public/deck.js` against its sources wherever it can run without `bun`.
- This is a source audit of Magpie-owned collection and reporting; third-party plugin internals, external agent behavior and the live Cloudflare Worker runtime are out of scope.
