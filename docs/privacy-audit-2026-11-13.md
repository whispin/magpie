# Privacy source audit — 2026-11-13

## Reviewed source

Pre-pull local revision: `780aa20ef`. The worktree was clean; no empty preservation commit was made. Fetched upstream: `1f4f1874b5cd31ca6a6b8c4e6e11aadd4140c238` (`v0.1.3962`), 223 incoming commits since `59b411b56`. Eleven merge conflicts were resolved while keeping the existing privacy removals and incoming functional changes. The package manifest identifies the exact committed revision and tree. No push, deployment or automatic installation is performed.

## Source disposition

- Removed newly restored core update feed fallback readers (`internal/update/fallback.go`), source selector (`source.go`), source preferences/constants/API choices, downloader selection branch, unused feed address synthesis, browser module/import/controls and translations. Tests for the removed feature were removed; inert public update entrypoints remain covered by no-network tests. Old update-source/proxy preferences are discarded on save.
- Kept direct sponsor links while adopting the upstream sponsor list. Plugin icons retain the new local file-stat cache but no download worker or fetch callback. Library logo metadata remains; the newly added test assertion for the retired icon allowlist was removed, not its metadata assertions.
- Statistics/OTLP exporters, PostHog/session recording, partner counters, icon relay, plugin inventory/likes collection, Bark notification/daily uploads and remote request-body archives remain source-removed. Legacy preferences/environment do not restore these senders. Native notifications and local usage remain.
- Preserved the new local feedback flow: version/OS/architecture are copied locally, then a fixed community page opens explicitly. No diagnostics are attached to that URL or submitted automatically.
- Preserved signed checksum and Sigstore attestation verification. The latter requests a public release-artifact digest from GitHub, not user data. Its resolved production import closure contains OpenTelemetry API/no-op instrumentation but no OTLP exporter, SDK trace/metric provider or exporter initialization. Removing those API dependencies by keyword would break verification without removing a sender.
- Independent read-only audits cover Go startup/gateway/provider/settings, GUI executable assets, bundled plugins/native/browser assets and site worker/public resources. No unresolved Magpie-owned privacy-data upload/reporting sender was identified in this scope.

## Intentional network behavior

Provider/model/authentication requests, public package/catalog/document retrieval, explicit icon imports, user-configured plugins, browser tools and passphrase-encrypted setup/memory/usage sync remain. Public README/catalog/attestation retrieval necessarily exposes the requested public resource and connection metadata. Inbound privileged management and usage APIs, local gateway restart maintenance, local logs and native notifications are not telemetry upload. External-agent telemetry settings continue to configure those agents rather than Magpie exporters.

## Observed verification

- New core-feed source regression failed on the restored fallback/source/browser module before removal and passed afterward. Legacy updater preference persistence and disabled feed/startup protections pass.
- Site privacy/source tests: 37 passed. Worker tests: 39 passed, including download/install event suppression, removed analytics/icon relays and direct sponsor links.
- Chromium and WebKit: 40 passed across English, Simplified/Traditional Chinese, Japanese and German, covering privacy/network/local-notification controls, explicit import icons and About feedback. The initial attempt used a mismatched cached Playwright package and failed to launch browsers; selecting the already installed matching runtime resolved that prerequisite.
- Native Windows privacy and boundary selection passes across settings, settingsapi, update, source, GUI, gateway, provider, library, usage, CLI and agent packages. The initial merged selection found a retired library-icon helper reference and an omitted privileged admin route in the read-only guard; both were corrected and the affected checks pass.
- Complete update/settingsapi/source package run passes. Windows `go vet ./...` passes. Root/GUI privacy, launch-regexp, script-budget and feedback checks pass. Lazy-module load-order regression passes. Changed Go files were formatted.

## Limits

This is a bounded local Windows privacy-source build, not upstream full-suite release acceptance or whole-machine zero-egress certification. Full Go/GUI suites, native desktop GUI interaction, live account/provider/plugin/sync operations and runtime packet capture were not run. Earlier recorded unrelated Windows settings concurrency/allocation and macOS CSS compatibility failures were not re-tested or claimed fixed. Third-party plugin internals, external Claude/Codex telemetry, WebView2 diagnostics, externally attached instrumentation, Cloudflare dashboard injection/logging and previously stored production data remain outside this source audit. No running app, live gateway or real user agent configuration was changed.

Build commands, packed-asset gate, source metadata, native version/help/licenses smoke, PE AMD64/subsystem checks, ZIP integrity and hashes are retained in the package directory under `evidence/`. The binaries are unsigned.
