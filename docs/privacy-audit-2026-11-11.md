# Privacy source audit — 2026-11-11

## Reviewed source

Pre-pull local revision: `363168b5b049cd5fd9515cdcea2c9f8021145c24`. The worktree was already clean, so no empty preservation commit was created. Upstream reviewed: `d8b6a2f555553aa3cf7470187fb074cea1651dbc`, 300 incoming commits after `2545bce6e775d4259513e01db5d936959cbc5cbd`. The merge preserves the local privacy fork and upstream functional changes. The package build manifest records the exact committed revision and tree. No push or deployment is performed.

## Source disposition

- Removed restored daily PostHog statistics and the new installed-plugin/like reports, including persistent identifier creation, plugin inventory collection, GUI counts and like routes, the executable browser module, ranking/controls, website receiver and pruning code, and its D1 database binding. Source/environment overrides cannot reactivate a missing sender.
- Removed Bark automatic alert forwarding and daily spend/request/allowance reporting, its HTTP transport, scheduler, collection-only helper, configuration and test-send routes, settings fields/normalization, browser controls/styles/translations and backup/sync credential carry. Native notification delivery and local usage views remain. Old Bark JSON preferences are ignored and cannot activate uploads.
- Preserved absent OTLP exporter packages/registration, partner event collection, public icon proxy, plaintext remote request-body archival and remote updater. `LatestIn`/`LatestEvery` remain disabled; release-note readers and automatic installation remain inert.
- Kept OpenCode environment construction free of discovered host/workspace/Git/platform data and generated trace/project identifiers. Caller-supplied metadata stays the caller’s.
- Removed `aff=magpie` from new localized Kimi documentation links; current sponsor links bypass the deployed tracking redirector. Updated obsolete privacy/metadata statements and regenerated `llms-full.txt`.

## Ownership classification

Reviewed Go core and incoming dependency changes; embedded GUI, key page, plugin host/bundled modules and built-in plugin registration; browser extension; site worker/helpers/public assets and deployment source. Three independent read-only audits identified the plugin reporting chain, Bark pipeline and documentation attribution; each was resolved at its source. A source-reference sweep found no remaining runtime references to the removed senders.

Retained intentional network behavior: selected provider/model/authentication and configured plugin operations, public model/package catalogs and documentation, explicitly enabled partner catalog, confirmed direct public icon import, selected Remote Magpie authentication, and configured passphrase-encrypted synchronization. Release R2/KV writes use public release files/history, not visitor data. Plugin-host usage/memory observations are local IPC. JSON Schema compilation uses an explicit loader that rejects external HTTPS/file references; the bundled dependency adds no telemetry SDK. External agents, user-defined hooks and plugins keep their configured behavior.

## Observed regression evidence

- Existing retired-exporter source guard failed on restored `internal/stats` before deletion, then passed.
- New installed-plugin reporting source guard and website collector/deployment guard failed before deletion, then passed. New real-worker checks reject report/like POSTs with no database access or forwarding.
- New localized vendor-link regression failed on `platform.kimi.ai?aff=magpie` before removal, then passed.
- New saved-Bark-configuration transport-trap regression failed before removal: both upload routes answered 200 and five notification requests reached the fake server. After removal the routes answer 404 and notification kinds produce zero uploads. The notification source-removal guard also failed before and passed after removal.
- Site privacy/source/worker selection passed: 73 tests, zero failures. Chromium/WebKit privacy, archive, plugin-kind and confirmed-import selection passed: 46 tests. Final post-Bark checks are recorded in the package verification evidence.
- Privacy/archive/settings/route/identity checks passed in settings, settingsapi, source, update, library, provider, GUI, gateway, davsync, CLI and redaction. Windows `go vet ./...` and Linux amd64 `go vet -tags nogui ./...` passed; final notification-removal checks are recorded beside the package.
- Merged tests referencing retired updater/icon-proxy features were removed. The settings-save test now covers preservation of inert telemetry preferences. An upstream healthcheck test had reached the machine’s live default gateway after a stale PID; its fallback now uses a dedicated local fake server and the regression passes. No production behavior or live service was changed for that fixture correction.
- Final native GUI privacy/local-notification checks and the targeted selection in twelve Go packages (including backup and schema-loader guards) passed after Bark removal. Final Windows and Linux vet passed. The post-removal browser selection passed all ten privacy/local-notification cases and every UI smoke; its Japanese/German placeholder errors were fixed, and all three locale placeholder checks then passed. The plugin-word ownership scan now excludes ignored `dist/` build snapshots rather than treating older packaged sources as live callers.

## Limits

This is a bounded source-removal/privacy-regression build, not upstream full-suite release acceptance or a whole-machine zero-egress certification. Full Go/GUI suites, live provider/account/plugin/sync scenarios, native desktop interaction and packet capture were not run. Third-party plugin internals, external Claude/Codex telemetry and Microsoft WebView2 diagnostics are outside this Magpie-owned source audit. Cloudflare dashboard injection/logging and previously stored production data were not inspected or changed.

Windows GUI/CLI build commands, source identity, PE machine/subsystem metadata, version/help/license smoke, archive contents and SHA-256 values are recorded under the resulting package’s `evidence/` after execution. Binaries are unsigned and are not automatically installed.
