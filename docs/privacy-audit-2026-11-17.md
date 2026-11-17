# Privacy source audit — 2026-11-17

## Reviewed source

Pre-pull local revision: `fbe8eed64058fa6fe18ad0b05b576f5c8e0584ab`. The initial worktree was clean; existing local changes were already committed, so no empty preservation commit was created. Fetched upstream: `c5f2a67d0bbe9c12af6319861209f71b094e4f02`, 53 incoming commits. The merge keeps upstream functional changes and the privacy fork's source removals. Seven conflicted paths were integrated, including three regenerated search indexes. The package manifest records the exact committed source revision and tree. No push, deployment or automatic installation is performed.

## Source disposition

- Magpie-owned statistics/OTLP exporters, website PostHog/session recording and relay, plugin inventory/likes collection, partner counters, icon relay, Bark notification/daily uploads and remote request-body archives remain source-removed. Saved preferences or environment variables cannot restore those removed implementations.
- Adopted the upstream sponsor list while keeping README destinations direct, without first-party tracking redirects or referral/campaign attribution. The site worker retains uncounted redirects and public release/catalog retrieval. Regenerated documentation text, search indexes and their input checksums from the resolved privacy pages.
- Preserved disabled core update feeds, automatic installation/provenance barriers and the local-only About feedback flow. Incoming feedback architecture detection adds only local system facts: diagnostics are copied locally, then a fixed community page opens explicitly; no diagnostic values are attached to its URL or submitted automatically.
- Retained upstream instance-name settings without restoring removed Bark preferences. Repaired the load-order guard to recognize actual dynamic imports, including the new Kimi, maximum-image and instance-name modules and existing header presets, navigation pages, pasted setup, provider picker and Windows caption modules. No runtime behavior was changed for that test repair.
- Production import inspection contains no Magpie statistics/OTLP packages, OTLP exporter or SDK trace/metric provider. OpenTelemetry API/no-op dependencies used by public-artifact signature/attestation verification are not exporters and remain. No incoming `go.mod`, `go.sum`, `third_party` or bundled plugin dependency changes were found.
- Windows release resources now include Microsoft's pinned ConPTY 1.25.260930003 package. Its package SHA-512 and every embedded DLL/executable SHA-256 are checked by the upstream build tool; both GUI and CLI builds use `conptypair`.

## Intentional network boundaries

Provider/model/authentication traffic, configured plugins and tools, public catalog/README/release/signature retrieval, native notifications, local usage and explicitly configured passphrase-encrypted sync remain. The partner catalog is off by default; explicitly setting `MAGPIE_PARTNERS` requests the selected public feed and its icons without usage/inventory reporting. Static feed GETs are not a collection/export pipeline and are preserved. External agents and third-party runtimes retain their own behavior.

## Observed verification

- Native Windows privacy/source/legacy-settings/archive/relay/feedback/route selection passes in settings, settingsapi, source, update, GUI, gateway, provider, library and davsync. Usage and CLI compiled with no matching selected tests; no test pass is claimed for those selections. Root privacy/lazy/launch guards pass (two tests).
- Complete update, settingsapi, source, conptypair, winarm and testenv package tests pass. Windows `go vet ./...` and Linux amd64 `go vet -tags nogui ./...` pass. The changed Go fixture is gofmt-clean.
- Site privacy/source/worker/search selection passes 82/82. After final sponsor-list integration, both direct-sponsor guards pass. Tests fake remote APIs; error/status lines in worker fixtures are expected test scenarios.
- Chromium/WebKit privacy controls, confirmed icon imports and local request archive checks pass 24/24, across all five languages for privacy/import and English/Chinese for archives. The first attempt failed because package-default browser revisions were absent; selecting the already installed executables fixed the prerequisite without changing application source.
- Safari-15 JavaScript syntax and WebKit panel/window page-draw smoke pass. The load-order guard initially failed on omitted lazy modules; after confirming their real dynamic imports, its corrected full assertion passes. The historical macOS CSS compatibility guard was not rerun or claimed fixed.
- About feedback browser checks pass 20/20 in Chromium/WebKit and five languages at desktop/mobile widths. The first run exposed a settings-redraw race in the test: About was opened before the second settings response redrew the page. The fixture now uses the existing `watchSettingsReads`/`settingsDrawn` helper before selecting About; no production code or test assertions were weakened.
- Final bundled scan inspected 158 owned executable source files plus 90 executable members in the embedded chat archive. The sole pattern hit is a Library hook-command input placeholder (`client.js:4733`, `curl -s https://api.day.app/KEY/done`), not a default command or executable sender; users must explicitly configure hooks. Its existing user-defined hook functionality is preserved. The audit agent failed before its GUI summary; Main recovered its transcript and completed the source-to-sink review directly.

## Limits

This is a bounded local Windows privacy-source build, not upstream full-suite release acceptance or whole-machine zero-egress certification. Full Go/GUI suites, native desktop window interaction, live provider/account/plugin/sync operations and runtime packet capture were not run. Third-party plugin internals, external Claude/Codex behavior, WebView2 diagnostics, externally attached instrumentation, deployed Cloudflare dashboard injection/logging and previously stored production data remain outside this source audit. No running app, live gateway or real user agent configuration is changed. Binaries are unsigned.

Before each executable is built, the packaging script checks the actual packed executable assets and source-removal gates; production exporter closure and ConPTY pin/bundle tests are mandatory. Build commands, source revision/tree, native version/help/licenses smoke, PE AMD64/subsystem checks, ZIP CRC/per-entry hashes and SHA-256 checksums are retained under the package's `evidence/` directory. A failed mandatory gate stops packaging.
