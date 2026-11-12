# Privacy source audit — 2026-11-12

## Reviewed source

Pre-pull local revision: `47d455f6632ef971a95b386a566a4be297edaf80`. The worktree was clean; no empty preservation commit was made. Upstream reviewed: `59b411b56d24dabc272a4261e0f5d09b946d6075`, 226 incoming commits. The merge preserves the privacy fork and upstream functional changes. The package manifest identifies the exact committed revision and tree. No push, deployment or automatic installation is performed.

## Source disposition

- Removed the restored worker dispatch to the retired plugin inventory/like collector. Retained the new bodyless public plugin catalog and selected README retrieval: these neither serialize installed inventory nor forward visitor cookies, credentials or IP headers to GitHub/CDN.
- Removed newly restored updater-only proxy fields, validation, API/backup carry, transport wrapper, UI controls and translations. Legacy updateProxy/updateProxyCustom credentials are discarded on save; core feed, release-note readers and automatic remote updater remain disabled.
- Removed automatic favicon discovery triggered by pasting provider environment settings. Pasting and redrawing stay local; explicit icon choice and confirmed import remain functional. No deferred probe was added.
- Preserved absent statistics/OTLP exporters, PostHog/session recording, partner counters, icon relay, plugin inventory/likes collection, Bark notification/daily uploads and remote request-body archives. Old preferences/environment cannot restore missing senders. Native notifications and local usage views remain.
- No incoming go.mod/go.sum/third_party dependency changes were found. Go and browser/site audits traced final source-to-sink ownership, not just keywords. No unresolved Magpie-owned privacy-data upload/reporting sender was found in the reviewed scope.

## Intentional network behavior

Provider/model/authentication requests, public package/catalog/document retrieval, explicitly configured plugins and passphrase-encrypted setup/memory/usage sync remain. README retrieval necessarily reveals the requested package name and connection IP to its server; it is not an inventory report. Worker R2/KV writes hold public release files/history only. OpenCode vendor-version compatibility lookup remains; it carries a version rather than host/project/account data. External-agent telemetry controls configure those agents, not a Magpie sender.

## Observed verification

- Existing worker source guard failed on the restored pluginStats dispatch before removal; final site privacy/source/worker selection passed 75/75.
- New legacy updater-proxy persistence regression failed before removal (retained proxy credentials) and passed afterward.
- Provider-paste browser regression failed before removal on an unsolicited /api/icons/favicon call. Final provider-paste/confirmed-import selection passed 28/28 in Chromium and WebKit (paste en/zh at wide/narrow sizes; imports all five languages).
- Native Windows targeted privacy/archive/telemetry/route/settings/source/identity/catalog regressions passed in thirteen packages. Windows go vet ./... and Linux amd64 go vet -tags nogui ./... passed. Changed Go files are gofmt-clean.
- Chromium/WebKit privacy/local-notification/network-controls checks passed 10/10 across en, zh, zh-TW, ja and de; local request-archive checks passed 4/4. Safari-15 script parse/built-in and page-draw smoke checks passed. The lazy-module list was repaired to include headerpresets.js, navpages.js and pasteread.js, which app.js imports on demand; the corrected load-order guard passes.
- The expanded old-WebKit selection was not entirely green: an unrelated upstream .side-foot:has(> .nav-sub) rule fails its Safari-15 CSS guard. That macOS compatibility change is not modified by this Windows/privacy task.
- Complete root/settings/settingsapi/update/backup package run: root, settingsapi, update and backup passed; settings failed TestSaveConcurrent (780 incomplete-file reads) and TestSharedCheckedReadsOnceAndKnowsUnknown (14 allocations versus the test's limit). These failures are recorded, not relabelled as passing or silently retried. Privacy-specific settings regressions pass.
- Test-only scan cleanup excludes ignored dist source snapshots from the launch-regexp guard; the gateway-session test retains its real session-key assertion without the incidental assertion that a virtual clock never advances during I/O.

## Limits

This is a bounded local Windows privacy-source build, not upstream full-suite release acceptance or whole-machine zero-egress certification. Full Go/GUI suites, native desktop GUI interaction, live account/provider/plugin/sync operations and packet capture were not run. The named settings-package and macOS CSS guard failures remain outside this privacy change and are not claimed fixed. Third-party plugin internals, external Claude/Codex behavior, WebView2 diagnostics, Cloudflare dashboard injection/logging and previously stored production data are unverified. No running app, live gateway or real user agent configuration was changed.

Exact Windows GUI/CLI commands, packed-asset source gate, source metadata, native version/help/licenses smoke, PE AMD64/subsystem checks, ZIP integrity and hashes are retained beside the resulting package under evidence/. Binaries are unsigned.
