# Privacy source audit — 2026-12-06

## Reviewed source

Fork head before this merge: `593b721f4` (`privacy: align the fork's
disclosures with the merged code`). Upstream merged: `yetone/magpie`
`12d0c647d` (`upstream/main`, 448 commits past `615d505c7`). Against our head
the incoming diff changes 1,440 files (109,232 insertions, 6,803 deletions).
The final tree is the merge commit that carries this file.

Incoming commits, by area: gateway and gateway tests (routing groups, smart
group turn state, held-model compaction, remote allowances, OpenCode Go/Zen
free models), gui and gui tests (routing groups, plan tokens, providers add
bar, module split of Settings' alerts and plugin proxy), provider (Meta Model
API, TeleAI, llama.cpp, Kimi Code, check-in times, OpenCode 2.4.4, Mistral
Responses, Remote magpie accounts, renamed-provider refs), plugin host and
updates, agents (GitHub Copilot, Tinycast, Feynman, cc-haha, Claude Desktop
isolation, Codex pickers and threads), library (markets, skills, omp
plugins), backup/sync (Azure Blob Storage target), redact, usage, site/deck/
docs/lessons, and CI.

## Source disposition

- **Removed paths stay removed.** `internal/stats`, `internal/otlp`
  (upstream added `otel_agent_test.go`; the whole directory is deleted),
  `internal/bark`, `internal/iconproxy`, `internal/provider/partner_events.go`,
  `internal/groupshare`'s report/like, `internal/gui/{update*,bark*,plugins_counts,stable_install}*`,
  `internal/gateway/archive_bucket.go`, `internal/davsync/archive.go`,
  `site/pluginstats.js` and the Bark/update/OTEL browser specs are still
  absent. Upstream touched `internal/gui/update_test.go` (modify/delete): it
  stays deleted.
- **The fork's request archive stays local-only.** `internal/gateway/archive.go`
  keeps the local-computer comment; `internal/gui/archive.go` keeps
  `RequestArchiveLocal` only and no `archiveBucket`; `internal/cli/main.go`
  sets no `gateway.ArchiveBucket` and runs no `KeepBucketArchiveBounded`.
  Upstream's Azure Blob sync (`internal/davsync/azblob.go`) is kept for the
  backup itself, but the generic bucket API added for the remote request
  archive (`Bucket`/`SyncBucket`, `ErrNoObject`, `azure.open`) is not
  restored, nor is its `TestAzureArchiveBucket`.
- **Updates stay off.** `internal/update` still returns `ErrDisabled` from
  `LatestIn`/`LatestEvery`/`LatestStable` and the notes readers. Upstream's
  new automatic-download logic (`fetched.go`, `fetchOpen` in the GUI updater)
  is therefore inert; its `internal/gui/update_daily_test.go` is not restored,
  and the feed-dependent `TestWhatsNewSwitchOffKeepsItShut` carries the
  package's privacy skip.
- **No new Magpie-owned sender.** A keyword and URL scan over every added line
  of `615d505c7..12d0c647d`, and a review of the 424 files upstream added,
  found PostHog, partner-count and plugin-count code only in paths this fork
  does not carry. The 24 new GUI asset modules, the new site files and the
  changed workflows mention none of those senders.
- **Site reporting and likes stay removed.** `site/groups.js` and
  `site/libshares.js` keep no `report`/`like` handlers, `group_uses`/
  `group_likes`/`lib_uses`/`lib_likes` tables, use counts or `hot`/`liked`
  sorts; the auto-merged `COLUMNS` migrations and `bodyOf` helper that served
  them are gone. The site tests keep 404 guards for the removed routes and
  drop the tests that drove them. `site/worker.js` has no analytics sender,
  partner/page counter, plugin-stats route or `/go/` counting.
- **GUI likes and Bark stay removed.** `alerts.js` calls the fork's local
  `alertChannelsPaint` instead of `barkPaint`; `pluginproxy.js` has only the
  plugin-download proxy row (no app-update proxy row, whose field this build
  does not draw); the group gallery and library market offer only
  *Recently updated* and *Newest*, with `galSkeleton` kept and the like button
  gone.
- **Presets carry no attribution.** Meta Model API, TeleAI and llama.cpp are
  adopted; Kimi's and AIGoCode's `aff=magpie`/invite links are not restored.
- **OpenCode keeps no capture metadata.** The fork's client still sends no
  `b3`, `traceparent` or `x-opencode-project`. The incoming Zen free-model
  test that compares against the captured headers was adapted to leave those
  out and assert their absence.
- **Docs follow the code.** The privacy pages keep the fork's privacy-build
  text; `docs/reference.md` keeps its OTLP-removal note; `sync-backup.md`
  keeps the local-only archive paragraph; the library and provider references
  adopt upstream's new facts without the removed likes/uses or update-proxy
  rows. Generated site files were rebuilt with `node search-index.mjs` and
  `node llms-full.mjs`.

## Outbound hosts in added lines

Provider and account endpoints the user configures (OpenCode/Zen/Go, Meta,
TeleAI, Mistral, OpenRouter, DeepSeek, Vercel AI Gateway, GitHub Copilot and
the rest), local/LAN and test addresses, a user's own Azure Blob or S3 sync
target, the models.dev/price catalog, npm and GitHub downloads, and
`usemagpie.ai` only for user-initiated artifact/group/library sharing and
sign-in and the existing partner feed, which is off unless `MAGPIE_PARTNERS`
selects one. No added line sends Magpie-owned telemetry.

## Guards

No new guard was needed: the existing ones cover every identified path —
`internal/settings/privacy_source_test.go` (retired exporters, partner and
plugin reporting, remote update senders, remote request archive),
`internal/gui/privacy_assets_test.go`, `internal/update/privacy*.go`,
`internal/provider/{privacy_links,privacy_partners,opencode_privacy}_test.go`,
`internal/gateway/zenfree_key_test.go` and `site/privacy-source.test.mjs`.

## Observed verification

Environment: Linux arm64, root, Go 1.27.4, Node 24.22.3. No WebKitGTK and no
Playwright browsers.

Passing on the merged tree:

- `go build -tags nogui ./...`.
- `go vet -tags nogui ./...`.
- `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -tags nogui ./...` and
  `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go vet -tags production ./internal/gui`.
- `go test -tags nogui -run 'TestPrivacy|TestMovedBuiltinsSayTheirPlugin|TestRequestArchive|TestArchive'`
  over `internal/settings`, `internal/update`, `internal/provider`,
  `internal/gui`, `internal/gateway`, `internal/backup`, `internal/plugin`,
  `internal/library` and `internal/davsync`.
- `go test -tags nogui ./internal/backup ./internal/davsync ./internal/libshare ./internal/groupshare ./internal/skillscan`.
- `go test -tags nogui -run 'TestZen|TestOpenCode' ./internal/gateway`.
- `go test -tags nogui -run 'TestLibrary|TestMarket|TestShare|TestWhatsNew|TestSettingsKeep|TestPrivacy' ./internal/gui`.
- `go test -tags nogui -run 'TestMagpieSetupSkillNamesRealCommands' ./internal/cli`.
- `cd site && node --test *.test.mjs`: 295 tests, 295 passed.
- `gofmt -l` on the edited Go files: only `internal/library/skillgit_test.go`,
  which was unformatted upstream and at our head already.

Failing for environment or pre-existing reasons, reproduced in a clean
worktree at the pre-merge head `593b721f4`:

- `internal/cli TestEveryAgentFieldNameWritesNothing` (agent discovery writes
  files into the test home) and
  `TestAgentOpenCodeDefaultPutsBackTheModel/opencode` (OpenCode's own config
  keeps magpie's model after `default`).
- `internal/settings TestReleasePublishesWindowsDesktopWithoutCLI` and
  `TestReleasePublishesLinuxCLIForBothArches`, as before: the fork's macOS-off
  CI commit left these guards expecting a `build-darwin` job.

Unverified on this machine: the native GUI/webview build, the Playwright GUI
suites (including the market and partner tests), and macOS/Windows-only
runtime paths.
