# Privacy source audit — 2026-12-04

## Reviewed source

Fork head before this merge: `8fbc17688` (`ci: turn off the macOS builds for now`).
Upstream merged: `yetone/magpie` `615d505c7` (`upstream/main`, 268 commits past
`5741a3022`). Against our head the incoming diff changes 917 files (57,931
insertions, 3,770 deletions). The final tree is the merge commit that carries
this file.

Incoming commits, by area: gateway and gateway tests (routing groups, key
holders, Remote magpie allowances, fallbacks, OpenCode Go/Zen free models,
Claude windows), gui and gui tests (market tabs, Remote routing groups,
allowances, update pill, tray Quit), provider (agy-cli, Cursor mover min,
OpenCode 2.4.4, model id variants), plugin host, agents (cc-haha, Feynman,
OpenCode Desktop, Pi compat, ZCode subagents), library (skill and MCP checks,
billion-context for WSL, markets), skillscan (new), applog (new), autostart,
proc, usage/usageapi, sessions, memory, backup (iCloud), sync, routing,
translate, site/deck/docs/lessons, and CI.

## Source disposition

- **Removed paths stay removed.** `internal/stats/stats.go` (modified upstream
  to add `libshare.Report`), `internal/update/install_test.go` and
  `internal/gui/update_blocked_test.go` stay deleted. Upstream's `site/pluginstats.js`,
  `internal/otlp`, `internal/bark`, `internal/iconproxy` and
  `internal/provider/partner_events.go` were not restored.
- **The one new Magpie-owned reporting surface is removed.** Upstream added
  Rules/Instructions markets with `internal/libshare`: `Report` (a daily batch
  of imported share ids under `stats.InstallID`, called from the deleted
  `internal/stats`) and `Like` (a like keyed by the same install id). The fork
  keeps the user-initiated market and sharing — `Publish`, `Unpublish`,
  `Fetch`, `List`, `Imported`, `Forget`, `Renamed`, `Public` — and removes
  `Report`, `Like`, the liked/uses bookkeeping (`shared-library.json` keeps
  only what was shared and imported), and the GUI heart. `internal/gui/library_share.go`
  has no `internal/stats` import and no `like` action. `site/libshares.js`
  serves share/publish/unpublish/list/get, the item pages and the markets, and
  has no `/api/library/report`, `/api/library/like`, `lib_uses`/`lib_likes`
  tables, page LIKE script, or uses/likes counts; "top" falls back to the
  updated order. `site/groups.js` regained only the generic `bodyOf` helper the
  markets use; its LIKE/count script stays deleted.
- **The site's own analytics stay removed.** `site/worker.js` has no PostHog
  capture, `/i/v0/e` or `/r/` relay, beacon injection, `/install.sh` capture,
  plugin-count import, or `/api/icon` proxy (404). `/api/partners` serves the
  user-configured list and `/go/` redirects with no count, no referral
  parameter, and no visitor id.
- **OpenCode 2.4.4 is adopted with no local metadata.** `OpenCodeClient` takes
  upstream's `parent` session and forwards subagent affinity, `zenFreeProbe`
  takes OpenCode's own system message, `openCodeChatBody`/`OpenCodeOutput` and
  Go's own free models are kept. The client generates no `b3`, `traceparent` or
  `x-opencode-project`; its `dir` is retained for compatibility and never
  inspected; a caller's project header stays the caller's.
  `OpenCodeEnvironment` stays the fork's host-independent block
  (`Working directory: not provided`), and the gateway calls
  `OpenCodePrompt(model, "", now)`. Tests that upstream wrote around the
  capture's trace/project headers and the host's temp folder were rewritten to
  assert their absence.
- **Updates stay off.** `internal/update/install.go` keeps the privacy stubs
  (`Settle` → `""`, `""`; `Forward` → `ErrDisabled`; `isDownload` false;
  `AskFolder` never called). An inert `InstalledApp() string { return "" }` was
  added because upstream's Windows autostart now references it; it never names
  or switches to an installed copy. The feed-dependent GUI test upstream
  refactored to read the notes feed (`TestWhatsNewKeyedByChannel`) carries the
  package's privacy skip. `internal/update/download_test.go` keeps the fork's
  `synctest` timing test.
- **Alert channels keep their functionality.** `alertchannels.js` (the fork's
  rename of upstream's Bark file) keeps its channel flows and gains upstream's
  unified `chatPaint`/`chatField` and Telegram Save pointer retention; Bark
  stays gone.
- **Docs follow the code.** The privacy pages keep the fork's privacy-build
  text (no PostHog/analytics/OTLP/icon-proxy claims), and the import pages say
  an imported icon is fetched directly from its public https host, through the
  user's proxy when set. `docs/reference.md` keeps
  the fork's privacy statement; `docs/subsystems/library.md` describes the
  markets without a daily report or likes; the provider and GUI references keep
  upstream's new facts; READMEs keep the fork's Privacy paragraph and adopt
  upstream's agent list. Generated site files were rebuilt with
  `node search-index.mjs` and `node llms-full.mjs`.
- **CI** keeps HEAD's macOS builds commented off and adds upstream's Linux
  `race` matrix part and its gates.

## Outbound hosts in added lines

Provider and account endpoints the user configures (OpenCode/Zen/Go, Mistral,
OpenRouter, Cline, DeepSeek, Kimi, Z.ai, Volcengine Ark, StepFun, MiMo,
OpenAI/`chatgpt.com` usage and models, Ollama), the agents' own install scripts
(`chatgpt.com/codex/install.sh`, `get.dashkit.pro` in a scan fixture), the
models.dev/price catalog and npm/GitHub downloads, a user's own iCloud backup
folder, local/LAN and test addresses, and `usemagpie.ai` only for user-initiated
artifact sharing/sign-in and the existing partner feed's list and redirects.
No added line sends Magpie-owned telemetry.

## Extended guards

None added. The paths above remain covered by
`internal/settings/privacy_source_test.go` (no retired exporters, partner
collection, icon relay, remote-update sender or core feed reader),
`internal/settings/privacy_build_test.go`, `internal/update/privacy*.go`,
`internal/gui/privacy_assets_test.go`, `internal/provider/opencode_privacy_test.go`,
`internal/provider/*privacy*_test.go`, `site/privacy-source.test.mjs` and
`site/privacy.test.mjs`.

Note: `internal/groupshare` is present at this head (it was already present
before the merge) and holds only share/lookup code: no `Like`, `Report`, install
id or `usemagpie.ai/api/groups/` sender.

## Observed verification

Environment: Linux arm64, root, Go toolchain pinned by `go.mod`, Node 24.22.3.
No WebKitGTK and no Playwright browsers.

Passing on the merged tree:

- `go build -tags nogui ./...`.
- `go vet -tags nogui ./...`.
- `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -tags nogui ./...` and
  `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go vet -tags production ./internal/gui`.
- `go test -tags nogui -run TestPrivacy ./internal/settings ./internal/update
  ./internal/provider ./internal/gui ./internal/gateway ./internal/backup ./internal/plugin`.
- `go test -tags nogui ./internal/update ./internal/libshare ./internal/groupshare`
  and `./internal/skillscan`.
- `go test -tags nogui -run 'TestZen|TestOpenCode|TestPrivacy' ./internal/gateway`
  and `-run 'TestKeySurface|TestKeySlots|TestCORS' ./internal/gateway`.
- `go test -tags nogui -run 'TestLibrary|TestMarket|TestShare' ./internal/gui ./internal/library`.
- `go test -tags nogui -run 'TestWhatsNew|TestSettingsKeep' ./internal/gui`.
- `cd site && node --test *.test.mjs`: 290 tests, 290 passed.
- `gofmt -l` on every edited Go file.

Failing for environment reasons only, identical at the pre-merge head
`8fbc17688` when run from a clean checkout:

- `internal/settings TestReleasePublishesWindowsDesktopWithoutCLI` and
  `TestReleasePublishesLinuxCLIForBothArches`: the fork's macOS-off CI commit
  left these guards expecting a `build-darwin` job; unrelated to this merge.
- `internal/gui TestSessionReadsRoutes` fails only in the full package run (a
  real-HOME OpenCode folder is found) and passes when run alone.
- `internal/gui TestLaneLimitRoutes` fails on this machine alone: upstream's
  new `gateway.OwnerLanes` finds a magpie already serving `127.0.0.1:3425`
  here and returns its lanes, where the test's sandbox expects none. In CI, and
  at the pre-merge head (which had no `OwnerLanes`), nothing answers there.

Unverified on this machine: the native GUI/webview build, the Playwright
browser suites (including the market tests), macOS/Windows-only runtime paths,
and the full `internal/gateway` suite.
