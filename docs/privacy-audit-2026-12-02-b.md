# Privacy source audit — 2026-12-02 (second sync)

## Reviewed source

Fork head before this merge: `f08195a30` (`Merge upstream/main (811e0cf02)`).
Upstream merged: `yetone/magpie` `b8b6754ba` (tag v0.1.5369, `upstream/main`,
3 commits past `811e0cf02`). The final tree is the merge commit that carries
this file.

Incoming commits:

- `377476b81` gui: libWay moves into the library plugin, the Library it opens
- `122f952f4` panel: the Agents tab shows the newest artifacts (tag v0.1.5368)
- `b8b6754ba` catalog: the shipped models.dev copy prices GLM-5.4 (tag v0.1.5369)

## Source disposition

- `internal/catalog/bundled.go` / `bundled/api.json.gz`: only the copy's
  timestamp and payload change (models.dev data, refreshed 2026-12-02). The
  data is shipped offline; no new sender or endpoint. `glm54_price_test.go`
  and its `testdata/glm54_catalog.json` are usage-price tests over that copy.
- `internal/gui/artifacts.go` / `artifacts_test.go`: `GET /api/artifacts?recent=N`
  now takes `recent` (held to 20) and drops an empty list's `agents` field. A
  local page API read from this computer; no reporting.
- `internal/gui/assets/app.js`, `app.css`, `index.html`, `i18n.js`,
  `plugins/library/{client.js,library.css,panelart.js}`: the tray panel's
  Agents tab reads `/api/artifacts?recent=5` at most once per two seconds and
  renders the newest artifacts; `libWay` is a local settings row that turns
  the Library on. No fetch leaves the origin, no install id, no beacon.
- `internal/gui/tests/panel-artifacts.test.cjs`: page-drive test over the
  local page; nothing new to hold out.
- `docs/subsystems/{artifacts,gui-shell}.md`: prose for the above.

None of the paths already removed from the fork reappear: no
`groupshare.Like/Liked/Report`, no `/api/groups/{like,report}`, no like button
or use count in the routing gallery or the group page, no remote-update sender
or installer. The existing guards (`internal/settings/privacy_source_test.go`,
`privacy_build_test.go`, `internal/update/privacy*.go`, `site/privacy-source.test.mjs`,
`site/privacy.test.mjs`) stay as they were; none needed a change.

## Local uncommitted edits carried over

- `site/groups.test.mjs`: the CSP assertion stays `connect-src` absent (the
  group page has no sender); upstream's `connect-src 'self'` would widen it.
- `site/public/search/{en,ja,zh}.json`: equal to the committed index after
  regeneration (`cd site && node docs-index.mjs`), so nothing changes on disk.

## Observed verification (Linux, Go, Node 24)

- `go build -tags nogui ./...`
- `go test ./internal/settings ./internal/update ./internal/catalog ./internal/usage`
  (privacy set and the new bundled/GLM price tests)
- `site/`: `node --test groups.test.mjs privacy-source.test.mjs privacy.test.mjs`
  — 53 pass
- `cd site && node docs-index.mjs` — no diff

## Unverified limits

- Native `internal/gui` build (no gtk4/webkitgtk-6.0 here) and the Playwright
  GUI specs (`panel-artifacts.test.cjs` was reviewed, not run).
