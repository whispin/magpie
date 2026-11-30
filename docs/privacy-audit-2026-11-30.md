# Privacy source audit — 2026-11-30

## Reviewed source

Fork head before this merge: `52293a371ad7985876373a1704c959e3a1ca3035`. Upstream merged: `yetone/magpie` `8a4610ea21735899395f57533a694bf8142f9b2a` (resolved as one merge; the intermediate `eebdfd7ad` and the 14 later commits are both included). The final tree is the merge commit that carries this file.

## Source disposition

- Incoming upstream code that had restored Magpie-owned reporting was removed again: Cloudflare/PostHog analytics injection and session recording in `site/worker.js`, the `/i/v0/e` and `/r/` relays, Worker observability, the plugin inventory/likes collector (`site/pluginstats.js`, `internal/stats`, `plugins/counts`), shared routing-group report/like and daily inventory report, partner counters, the usage/OTLP exporters, Bark uploads and request-archive maintenance, and the core update feed readers.
- Kept: provider/model/auth traffic, plugins, explicit user actions, explicitly configured encrypted sync, Telegram/Discord alert channels the user configures themselves (`internal/gui/alert_channels.go`, `internal/chatpush`), the version lookup for imported public routing groups (up to 50 de-duplicated public group IDs; no install ID, account, prompt or group content), and local-only usage.
- New in the last 14 upstream commits, reviewed and kept as non-telemetry:
  - `X-Magpie-Router` now carries a chain of per-process random IDs, sent only to an MCP hub the user configured (loop detection). Not an install ID, not a collector.
  - `site/credits-cli.mjs` reads public GitHub profile social links at site build time (`api.github.com/graphql`) and joins Discord accounts only from reviewed alias lines; no Magpie user data. No `discord:` alias line exists yet.
  - Z-Image uses DashScope's native image API, the user's own configured provider.
- Fork CI: `.github/workflows/release.yml` runs only on pushes to `main` (no `workflow_dispatch`); other workflows are disabled on the fork. Upstream's `channels.yml` is guarded by `github.repository == 'yetone/magpie'` and does not run on this fork.
- Regressions added or kept: `internal/settings/privacy_source_test.go` (including the main-push-only release guard), `site/privacy-source.test.mjs`, `site/privacy.test.mjs`, embedded-asset guards in `internal/gui`. They were run against the raw upstream snapshot and failed there (7 of 8 source guards), then pass on the resolved tree.

## Test-only changes made while merging

- Removed `internal/gui/whatsnew_restart_test.go`; `t.Skip` on `TestRelaunchWithoutATempFolder`, `TestRelaunchMarkerNotAGuessableName` and `TestUpdateClickedDownloadStaysSharedBetweenWindows`: new upstream tests of update and release-note features this build removes (`update.ErrDisabled`).
- Removed the omarchy route from `internal/gateway/key_surface_test.go`'s list, since the route is removed here.
- `site/install.test.mjs` builds `PATH` with the platform delimiter so the fixture can run under Git Bash on Windows.

## Observed verification (Windows native, sandboxed HOME, pinned Go caches)

- Site: privacy, privacy-source, groups, worker and credits tests pass. The whole site suite except `install.test.mjs` passed (233/233) before the last merge step.
- Go privacy/alert/settings regressions pass in `settings`, `gui`, `cli`, `update`; `gofmt -l` is clean on the 1528 changed Go files; `git diff --cached --check` passes.
- Chromium and WebKit, five languages: the alert-channel UI tests pass (60).
- Full native `go test ./...` is **red**: about 150 top-level tests. A rerun of exactly those tests on the pre-merge fork head `52293a371` was red in 102 of them. 21 were red only after the merge, 20 of which are tests new in upstream. Of those, the annotations pair (caused by this merge, fixed here), the omarchy key-surface test (fixed) and the update tests (skipped/removed above) are resolved; the rest fail on Windows-specific behavior (paths, file locks, missing `sh`/`git`, TLS, allocation counts).
- `site/install.test.mjs`: 24 of 33 pass under Git Bash; the 9 failures are in desktop uninstall and package-manager branches whose child processes return no status on this host.

## Limits

- Not run: Linux and macOS test suites (WSL image would not mount), the full GUI Playwright suite (only the alert pages and privacy pages), real provider/account/plugin/sync operations, packet capture.
- `gateway`, `provider` and `pii` panicked under Windows in the full run, so tests after the panic in those packages did not run.
- This is a source audit of Magpie-owned collection, not whole-machine zero-egress. Avatars and public images on the website still load from GitHub/X. Third-party plugin internals, external agent behavior, deployed Cloudflare dashboard settings and previously stored production data are out of scope. Binaries are built by GitHub Actions on `main` push and are unsigned.
