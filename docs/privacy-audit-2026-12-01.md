# Privacy source audit — 2026-12-01

## Reviewed source

Fork head before this merge: `f1d3d7cf8ab42f87594997a317220b05f50932fb`. Upstream merged: `yetone/magpie` `ee7b1701acd3d9419be94682d8c4df611ff931d5` (`upstream/main`, 253 commits ahead of previous merged upstream `8a4610ea21735899395f57533a694bf8142f9b2a`). The final tree is the merge commit that carries this file.

## Source disposition

- Removed or kept removed from incoming upstream code across Go packages, embedded GUI/gateway assets, and `site/`:
  - **Container update webhook (`UpdateHook` / `UpdateHookToken` / `MAGPIE_UPDATE_HOOK`)**: removed `internal/update/hook.go`, `internal/update/hook_test.go`, `internal/settings/updatehook.go`, `internal/gui/assets/updatehook.js`, `internal/gui/tests/update-hook.test.cjs`, `internal/gui/update_hook_test.go`, `internal/cli/update_cli.go`, `internal/cli/serve_update.go`, `internal/cli/update_container_cli_test.go`, and references from `internal/settings/settings.go`, `internal/settingsapi/settingsapi.go`, `internal/backup/backup.go`, `internal/backup/saved_proxies_test.go`, `internal/gui/api.go`, `internal/gui/update.go`, `internal/gui/update_remote.go`, `internal/gui/update_wait.go`, `internal/gui/settings_keep_test.go`, and `internal/gui/assets/app.js` (including the lazy `./updatehook.js` import). Kept `internal/settings/privacy_build_test.go` extended to verify `updateHook`/`updateHookToken` are dropped on save.
  - **Core update proxy & feed readers**: removed `UpdateProxy`, `UpdateProxyCustom`, `UpdateSource`, and `updatesource.js` conflicts; kept `updateAsked` inert in `internal/gui/update_remote.go` and kept `mirroredit.js` in `app.js`.
  - **Bark notifications & daily summary**: removed `internal/gui/bark_daily.go`, `internal/gui/bark_text.go`, `internal/gui/assets/bark.js`, `internal/settings/bark_test.go`, `Bark*`/`ClockBarkDaily` fields and `POST /api/settings/bark` + `POST /api/bark/test` routes in `internal/gui/api.go`, `#barkDailyRow` in `internal/gui/assets/index.html`, and Bark sync/backup branches in `internal/davsync` and `internal/backup`. Preserved upstream's `TestCheckPushover` and `TestCheckTelegramAPI` in `internal/settings/chatpush_test.go`.
  - **OTel observability & retired stats keys**: dropped `noStats`, `noUsageStats`, and `otel` from `internal/settingsapi/settingsapi.go`, dropped `"updateProxy"` and `"otel"` from `internal/settingsmcp/settingsmcp.go` `Hidden`, dropped `#otelList` rules from `internal/gui/assets/app.css`, and dropped `Observability` from `docs/subsystems/gui-shell.md`.
  - **Shared routing-group likes/use counts & icon proxy**: removed `likeButton`, `groups/like`, `rt-gal-like`, and `c.uses` from `internal/gui/assets/plugins/routing/client.js` and `.rt-gal-like*` rules from `internal/gui/assets/plugins/routing/routing.css`; removed `uses`/`likes` counters from `site/groups.js`; kept `Icon()` local-only in `internal/library/market.go` (without `avatar`/`offered`/`fetchImage` remote icon fetching).
  - **Website sponsor tracking**: kept clean referral-free URLs in `site/sponsors.js` (including `modelgo` at `https://modelgo.ai/`), replaced `/go/modelgo/home` with `https://modelgo.ai/` in `site/public/index.html`, and regenerated `site/public/search/{en,ja,zh}.json` and `site/docs-index.sums`.
- Kept after audit as non-telemetry or user-configured functionality:
  - **Pushover (`PushoverToken`, `PushoverUser`, `chatpush.Pushover`) and custom Telegram Bot API server (`TelegramAPI`)**: user-configured alert channels in `internal/gui/alert_channels.go`, `internal/gui/assets/alertchannels.js`, `internal/chatpush/chatpush.go`, and `internal/settings/chatpush.go` (no Bark or scheduled daily statistics upload).
  - **`gatewayKeepDays` / `gatewayKeepMB`**: local disk retention settings for opt-in local gateway conversation recording (`internal/settingsapi/settingsapi.go`, `internal/sessions/`, `internal/gui/assets/plugins/sessions/settings.js`).
  - **Settings MCP (`internal/settingsmcp`)**: local MCP server exposing non-secret configuration/model controls (`get_config`, `list_models`, `list_settings`, `set_setting`, `set_agent_model`); no network upload paths.
  - **OpenRouter public endpoints lookup (`internal/provider/openrouter_upstream.go`)**: on-demand `GET https://openrouter.ai/api/v1/models/<model>/endpoints` for `GET /api/openrouter/endpoints`; no local keys or telemetry attached.
  - **Gateway `billion-context` helper update (`internal/library/bili_update.go`) & local MCP icon upload (`internal/library/server_icon.go`)**: user-initiated npm version check/install and local multipart icon upload with server-side SVG/image decoding.
- Extended privacy guards:
  - `internal/settings/privacy_source_test.go`: added `internal/update/hook.go`, `internal/settings/updatehook.go`, `internal/gui/assets/updatehook.js` to `TestPrivacyBuildContainsNoCoreFeedReaders`, and added `internal/gui/assets/plugins/routing/client.js`, `internal/gui/assets/plugins/routing/routing.css`, `groups/like`, `rt-gal-like`, `rt-ggal-like` to `TestPrivacyBuildContainsNoGroupShareReporting`.
  - `internal/settings/privacy_build_test.go`: extended `TestPrivacyBuildDropsRetiredUpdateProxyConfiguration` for `updateHook`/`updateHookToken`.
  - `site/privacy-source.test.mjs`: extended shared-group UI guard to match `/groups\/like|rt-g(?:gal|al)-like/`.

## Test-only changes made while merging

- `internal/cli/settings_cli_test.go`: removed `otel` case from `TestSettingsSetGetReset` (`otel` is excluded from `settingsapi.Keys`).
- `internal/settingsmcp/settingsmcp_test.go`: removed `s.UpdateProxy` setup from `TestNoSecretIsRead` (`UpdateProxy` field removed).
- `internal/backup/saved_proxies_test.go`: removed `TestUpdateHookStaysHome` (`UpdateHook` fields removed).
- `internal/gateway/deferred_usage_test.go`: added missing `"time"` import.
- `internal/library/market_test.go`: removed `offered(...)` assertions from `TestPublisherIcons` (`offered` removed with remote icon fetching).
- `internal/gui/alert_channels_test.go`, `internal/cli/settings_parity_test.go`, `internal/gui/tests/alert-pushover.test.cjs`, `internal/gui/tests/group-share.test.cjs`: updated for Pushover/`TelegramAPI` without Bark daily summary routes or gallery like/uses telemetry.

## Observed verification (Windows native, sandboxed temp `HOME`/`USERPROFILE`, pinned Go caches)

- Formatting, vetting, build, and compile checks (run after all `.go` edits):
  - `gofmt -l` on changed/added `.go` files: clean.
  - `go vet ./...` (Windows) and `GOOS=linux go vet -tags nogui ./...`: pass.
  - `go build` (Windows) and `GOOS=linux go build -tags nogui`: pass.
  - `go test -run '^$' ./...`: compiles all packages cleanly.
- Sandboxed Go tests:
  - `.` (root package): pass (6/6, including `TestNothingKeepsEveryMethod`, `TestEveryBuildIsLean`, `TestLeanTagsKeepTracingOut`, `TestAllLazyPatternsCompile`, `TestNoEagerPackageRegexps`, `TestNoticesFollowMoejs`).
  - `internal/settings`: pass (all non-skipped pass; 2 Unix-permission tests skipped on Windows).
  - `internal/settingsapi`, `internal/settingsmcp` (7/7), `internal/chatpush` (8/8), `internal/backup`, `internal/library`, `internal/update`: pass.
  - `internal/cli` (`-run 'Test.*Settings|TestSettings|TestRouteParity|TestParity|TestPrivacy'`), `internal/davsync` (`-run '^(TestGatewayKeysKeylessSettings|TestKeylessSettingsKeepAlertServers|TestPullPush|TestRoundTrip|TestPrivacy)'`), `internal/usage` (Windows cache tests), `internal/sessions` (Windows session + `GatewayKeep`), `internal/groupshare`, `internal/redact`, `internal/agent` (`-run '^TestVSCodeDetected$'`), `internal/provider` (`-run '^Test(Privacy|Partners|OpenRouter)'`), `internal/gateway` (`-run '^Test(Privacy|KeyPage|Telemetry|Archive|DeferredUsage)'`), and `internal/plugin` (`TestDrainStderrKeepsTheChildGoing` pass; `TestHostStartsPastAnOverlongStderrLine` skipped because `bun` is not on `PATH`): pass.
  - Note on non-filtered/disabled-feature Go runs observed on Windows: in `internal/gui` (`-run 'Test(Privacy|AlertChannels|Pushover|TelegramOwnAPI|StateSendsNo|SettingsKeep|Update|Builtin|MarketIcon)'`), privacy/alert/Pushover/TelegramAPI/builtin/state tests passed while 5 upstream core-updater tests (`TestUpdateChannelSwitch`, `TestUpdateFeedBehindKeepsDownload`, `TestUpdateAheadOfChannel`, `TestUpdateDownloadSaysStepAndSpeed`, `TestUpdateSlowDownloadOutlastsTheCheckBound`) failed because core update feeds are disabled (`update.ErrDisabled`); in full `internal/provider`, `TestRestartSwitchedCodexAppReal` panicked/failed on Windows process helper expectations.
- `site/` tests (`node --test privacy.test.mjs privacy-source.test.mjs groups.test.mjs worker.test.mjs credits.test.mjs search.test.mjs card.test.mjs docs-lint.test.mjs`): 150/150 pass (0 fail, 0 skipped).
- GUI Node source guards (`node --test nav-timeout.test.cjs i18n-keys.test.cjs i18n-en-no-cjk.test.cjs`): 9/9 pass (0 fail).

## Second sync the same day — upstream `de86fbdf8`

- Fork head before this merge: `d24b69320`. Upstream merged: `yetone/magpie` `de86fbdf8ed05de0ae95234e55fb3890f27e9e8a` (11 commits). Final tree is the merge commit that carries this section.
- Disposition: nothing to remove. The full diff (8 new files, including `internal/provider/limit_rest_off.go`, `internal/gui/assets/limitrest.js`, and the test-only `internal/gateway/{codex_t3_agent,plugin_limit_rest_off,search_held}_test.go`, `internal/gui/plugin_limit_rest_off_test.go`, `internal/gui/tests/library-copy-path.test.cjs`, `internal/provider/limit_rest_off_test.go`) adds no telemetry, analytics, statistics reporting, tracking relay or privacy-data upload path. Matches for the audited keywords sit only in unchanged context lines of `LESSONS.md`, `docs/subsystems/providers-accounts.md`, `internal/gui/api.go` and `internal/gui/assets/app.js`. The only newly added outbound URLs are test literals (`https://api.openai.com/v1`, `https://go.dev/dl/`, local test hosts).
- Leftover reference cleaned: `internal/gui/assets/app.js` still credited the retired `updatesource.js`'s `pillQuiet` for the Update pill's note; it now names `updatePillOff`, the function that decides it.
- Verified: `go build -tags nogui ./...`, `go test ./internal/settings ./internal/provider -run 'TestPrivacy|TestLimitRest|TestTakesLimit'`, and `site/` `privacy.test.mjs` + `privacy-source.test.mjs` (40/40) pass. Still unverified as above: native `internal/gui` (no `gtk4`/`webkitgtk-6.0` here) and the Playwright GUI specs (no `playwright` installed).

## Unverified limits

- Not run locally: Linux and macOS test suites (`wsl` failed to mount on this host), `bun` plugin host e2e test (`bun` not on `PATH`), full un-filtered Windows `go test ./...` (known Windows path/process/updater incompatibilities), and `site/install.test.mjs`.
- Headless Playwright GUI specs (`internal/gui/tests/*.test.cjs` requiring Chromium/WebKit browsers) did not launch locally because `internal/gui/tests` lacks a local `playwright` install and `@playwright/cli`'s bundled `playwright` requested browser revisions (`chromium-1232`, `webkit-2327`) different from those cached in `%LOCALAPPDATA%\ms-playwright` (`chromium-1255`, `webkit-2388`). Running `old-webkit.test.cjs` against its syntax/AST checks passed 3 subtests while failing `accountsbox.js` (upstream `9f1e8a427` static import in `advgroups.js`), pre-existing CSS `:has()`/`:focus-visible` rules in `app.css`, and WebKit launch.
- This is a source audit of Magpie-owned collection and reporting; third-party plugin internals, external agent behavior, live Cloudflare Worker runtime/KV config, and real network packet capture are out of scope.
