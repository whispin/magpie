# Privacy source audit — 2026-12-03

## Reviewed source

Fork head before this merge: `87638e292` (`Merge upstream/main (d332fd416)`).
Upstream merged: `yetone/magpie` `5741a3022` (`upstream/main`, 110 commits past
`d332fd416`). Against our head the incoming diff changes 494 files (108 added,
385 modified, 1 deleted). The final tree is the merge commit that carries this
file.

Incoming commits, by area:

- gateway (11) and gateway tests: key pools over a Remote magpie's accounts,
  key spend totals, timed-off accounts and keys, image classification, Mistral
  Responses, Codex cookies and app-server models, OpenCode Zen free requests as
  2.4.4 sends them, allowance/spend settlement.
- gui (15), gui tests (4), panel (2), routing (3), alerts (1), library (6),
  providers (3), provider (4), plugin (4), agents (4), accounts (1), quota (1),
  sessions (3), memory (4), backup (1), sync (2), update (1), opencode (1),
  cline (2), mistral (1), workbuddy (1), codex (1), wsl (2), search (1), names
  (1), balance (1), antigravity (1), filememo (1).
- site (5), deck (9), lessons (5), credits (3), build/darwin (1), and one
  `gui, agent` / `agent, gui` pair.

## Source disposition

- **No path removed from this fork reappears.** All 103 files the fork deleted
  relative to `d332fd416` are still absent from the merged tree:
  `internal/stats`, `internal/otlp`, `internal/bark`, `internal/groupshare`,
  `internal/cli/update*`, `internal/gui/{update*,bark*,installdir*,plugins_counts,stable_install}*`,
  `internal/gateway/{archive_bucket,omarchy}.go`, `internal/davsync/archive.go`,
  `internal/iconproxy`, `internal/gui/assets/{bark,updatesource,updatehook,plugincounts}.js`,
  `site/pluginstats.js`, the OTLP/Langfuse plugin pages, the partner-events
  collector and the Bark, update, partner-count and OTEL browser specs.
  Upstream touched three of them (`internal/gui/assets/bark.js`,
  `internal/gui/bark_daily.go`, `internal/gui/bark_text.go`); all three stay
  deleted.
- **No new Magpie-owned sender.** A keyword scan over every added line of
  `d332fd416..5741a3022` for PostHog, Sentry, OTLP/OpenTelemetry, Langfuse,
  Amplitude, Mixpanel, Segment, Google Analytics/Tag Manager, Cloudflare
  analytics or session recording, beacon sends, install/device ids, partner
  counters and telemetry returns only user-facing documentation, model
  catalogue text, existing translators/guards and the site's own
  privacy-page prose. No Go file added by the merge mentions those senders.
- **Outbound hosts in added lines** are provider endpoints the user configures
  (OpenCode/Zen, Mistral, OpenRouter, Cline, OpenAI, DeepSeek, `claude.ai`,
  `oapi.dingtalk.com`, `sctapi.ftqq.com`), local/LAN and test addresses, the npm
  registry, and `usemagpie.ai` only in the site's artifact-sharing and
  email-code sign-in pages (the existing user-initiated share and auth kind).
- **New code kept after audit** (local, user-configured or an intentional
  model/auth request):
  - `internal/provider/{remote_accounts,key_off_until,login_off_until,asked_only,mistral_responses,opencode_gzip,vianote}.go`,
    `internal/gateway/{classify_image,mistral_responses}.go`: routing to
    providers, accounts and Remote magpies the user set up. The image
    classifier sends a message's image to the model the user picked for a
    routing group, through the local gateway; the translation of market
    descriptions (`internal/library/market_translate.go`) sends public market
    text to that same own-work model. Neither is a Magpie-owned report.
  - `internal/agent/feynman.go`, `internal/library/{science,elsewhere,carry_parts,mcp_modern,mcp_os,skill_os,twins}.go`,
    `internal/davsync/agents.go`, `internal/gui/reaching.go`: another agent's
    files, the library's other computers and the loops that reach them; local
    state and the user's own sync.
  - `internal/gui/assets/{appsignin,gatewaymodepref,generalmore,menucap,offfor,plugindot}.js`,
    `internal/gui/assets/plugins/library/abouts.js`: UI split out of `app.js`,
    no network of its own. `pluginpartners.js` keeps its "new" dot but posts
    nothing; the counting route stays gone.
  - `site/signin.browser.mjs`, `site/shares.js`, `site/public/docs/*`: the
    site's posted-code sign-in and artifact sharing are user-initiated
    requests to usemagpie.ai, the same kind as before; the site's privacy
    pages stay the fork's own text.
- **Removed reporting stays removed where upstream touched it.**
  - Partner counting: upstream's new `POST /api/partner` / `/api/page` routes
    and `countPartner` calls are not restored. The incoming Go test that drove
    `/api/partner` (`internal/gui/plugin_partners_new_test.go`) was dropped,
    and `internal/gui/tests/plugin-partners.test.cjs` stays at our head, whose
    assertions are that no count is sent. The local "new partner" dot and its
    in-session clearing are kept, without a request.
  - Bark: the new DingTalk/ServerChan rows were ported into the fork's
    `alertchannels.js` / `alert_channels.go` / `index.html` with no daily
    summary and no Bark transport; the new
    `alert-dingtalk-serverchan.test.cjs` was trimmed of its Bark daily-summary
    case. `internal/settings/clockzone.go` and `internal/gui/fx_provider_test.go`
    lost their stale Bark comments.
  - Update hooks and the force-restarter: `internal/gui/update.go` stays at our
    head. `internal/gui/assets/pluginpartners.js` keeps no counting.
- **OpenCode 2.4.4.** Upstream's client sends `b3`, `traceparent` and
  `x-opencode-project` and writes the host directory and Git metadata into the
  environment block. The fork keeps upstream's 2.4.4 protocol (version, twelve
  tools, gzip bodies) with its sanitized `OpenCodeClient` and
  `OpenCodeEnvironment`: no trace or project header is generated, an existing
  caller-supplied project header is left as the caller's, and the environment
  block says only `Working directory: not provided`. The provider tests were
  moved to the 2.4.4 fixture with the capture's tracking headers filtered out
  and asserted absent, and its project-id and host-environment assertions
  replaced by the shape-only block test. The 2.2.5 fixture is not read any
  more, so it stays deleted as upstream had it; the 2.4.4 fixture serves the
  client, gateway and gzip tests.
- **DingTalk and ServerChan** are kept as user-configured alert channels
  (webhook + optional signing secret, SendKey), saved through
  `POST /api/settings/alert-channels`, never returned to the page, carried by
  backup/sync like the other alert credentials, and tried by
  `POST /api/alert-channels/test`. This is a notification the user sets up, not
  a Magpie-owned report.
- **Docs** follow the code: `docs/subsystems/gui-shell.md` names the five alert
  channels and their checks, and no longer mentions a Bark daily message;
  `docs/subsystems/provider-plugins.md` no longer claims a Bark daily summary
  is kept. The generated site index is rebuilt from the merged docs.

## Extended guards

None added. The paths above remain covered by
`internal/settings/privacy_source_test.go` (no retired exporters, partner
collection, icon relay, remote-update sender or core feed reader),
`internal/settings/privacy_build_test.go`, `internal/update/privacy*.go`,
`internal/gui/privacy_assets_test.go`, `internal/provider/*privacy*_test.go`,
`site/privacy-source.test.mjs` and `site/privacy.test.mjs`, all green on the
merged tree.

## Observed verification

Environment: Linux arm64 running as root, Go 1.26.8 (toolchain pinned by
`go.mod`; the system Go is 1.27.4), Node 24.22.3. No WebKitGTK and no
Playwright browsers are installed, so the native GUI build and the Playwright
suites were not run.

Passing on the merged tree:

- `go build -tags nogui ./...`.
- `make release-windows` — pass for `windows/amd64` and `windows/arm64`, the
  release command CI runs. The first post-merge CI run failed here:
  upstream's `internal/gui/elevated_windows.go` called `unanswerable` and
  `visibleDesktop`, which lived in the fork-deleted `internal/gui/installdir*.go`.
  Both now live in `elevated_windows.go` for the elevated-launch notice only;
  no install-folder dialog is restored.
- `GOOS=windows CGO_ENABLED=0 go vet -tags production ./internal/gui`.
- `go vet -tags nogui ./...` (every test file compiles).
- Go tests, `-tags nogui -count=1`: `internal/settings`,
  `internal/chatpush`, `internal/backup`, `internal/davsync`,
  `internal/cli` apart from the two failures below, `internal/provider`
  (including `TestOpenCodeClientIs244`, `TestOpenCodeToolsAre244s`,
  `TestOpenCodeVersionFromUpdater`), `internal/memory`, `internal/sessions`,
  `internal/plugin`, `internal/update`, `internal/settingsapi`,
  `internal/access`.
- `internal/gateway` apart from the failure below (the suite takes ~21
  minutes on this 4-core box).
- `node --test site/*.test.mjs`: 280 tests, 280 passed, including
  `site/privacy-source.test.mjs` and `site/privacy.test.mjs` (40).
- `node site/search-index.mjs`: the regenerated index and sums.

Failing for environment reasons only, identical at the pre-merge head
(`87638e292`) when the same tests are run from a clean checkout:

- `internal/gateway TestClaudeClientCacheAbsentUnchanged`: `/bin/sh` here is
  bash, whose `echo` does not expand `\n`; the test expects dash's expansion.
- `internal/agent` aside tests (`TestAsidePostReadFailuresNeverOfferOffline`,
  `TestAsideOfflineWriteFailureRollsBack`,
  `TestAsideDisconnectUnavailableOnlyAtInitialRead`,
  `TestAsideOfflineProviderWriteFailureRollsBackAllFiles`) and
  `internal/library TestArtifactsDenyNeedsTheRoutersEntry`: they use a
  read-only folder to force a write failure, and root may write anyway.
- `internal/cli TestEveryAgentFieldNameWritesNothing` and
  `TestAgentOpenCodeDefaultPutsBackTheModel`: pre-existing at the head, not
  touched by this merge.
- `internal/gui TestSessionReadsRoutes`: fails only in the full package run
  (a real-HOME OpenCode folder is found), passes when run alone, and fails
  the same way at the head.
- `internal/gui TestModelCountKeptWhileNothingChanged`: its 20× allocation
  bound is missed by ~2% in the full suite on this busy box; it passes when
  run alone, and the merge changes nothing it counts for Codex.

The GUI update-feed tests stopped at the privacy build's
`update.ErrDisabled`; `TestUpdateChannelSwitch`,
`TestUpdateFeedBehindKeepsDownload`, `TestStableUpToDateNamesNewest`,
`TestUpdateAheadOfChannel`, the `TestRestart*` and `TestAvailable*` cases,
`TestUpdateDownloadSaysStepAndSpeed`,
`TestUpdateSlowDownloadOutlastsTheCheckBound`, `TestStaleLatestIsNotUpToDate`
and `TestRestartWhenIdleIntoTheWaiting` now carry the same
`t.Skip("update checks are removed from this privacy build (update.ErrDisabled)")`
as `TestUpdateClickedDownloadStaysSharedBetweenWindows` already did. They
assert the release feed this build does not read; none carries a sender.

Unverified on this machine: the native GUI/webview build, the Playwright
browser suites (including the new DingTalk/ServerChan one and the partner
tests), and macOS/Windows-only paths.
