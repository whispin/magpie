# Privacy source audit — 2026-11-07

Executable source reviewed: `254d11f123b3ab17e8d3e113a1b59745a844d07f`,
including upstream `c39d36644742a10a4730f0ffc5a03d877f185541` (172 incoming
commits after `6ddfc1584`). Merge: `3425771a1dd52363e6eb58a342ae513412ea006b`.
The audit-record commit changes documentation only; the package manifest names
the exact committed revision and tree used to build.

## Removed and preserved barriers

- Deleted the upstream-restored `internal/otlp/otel_wire.go`; no dormant
  exporter remains in `internal/stats`, `internal/otlp`,
  `plugins/observability` or `plugins/otel`. Legacy OTel configuration and
  environment overrides cannot activate a sender.
- Preserved removal of partner behavior collection, icon URL relays,
  website analytics/session recording, statistics reporting and startup
  reporting hooks. Request archives remain local-only, including with S3
  sync configured. OpenCode-generated tracking/project metadata stays absent.
- Replaced newly added README Markdown tracking redirects with direct
  Kimi vendor URLs in both languages. Extended the existing privacy
  assertion to cover Markdown as well as HTML links.
- Preserved disabled core update feeds and automatic executable-switching
  policy; removed newly introduced automatic installer dialog dependencies.
  Explicit launcher setup and uninstall cleanup remain supported.

## Sender review

Reviewed Go application and built-in module sources, embedded GUI and
gateway key page, bundled browser extension, plugin host, site worker and
public executable assets, Go dependency manifests and incoming network
call changes. No unresolved Magpie-owned privacy upload/reporting sender
was found within this scope. Keyword hits were classified by ownership
and source-to-sink behavior, not removed indiscriminately.

Retained intentional paths include provider/model/authentication requests,
Mistral billing identity and allowance reads, ModelScope balance reads,
public image-model catalogs, explicit skill repository checks/downloads,
configured encrypted sync, external plugin functionality and local usage
views. The browser extension sends tool results only to its configured
gateway; its downloaded key is scoped to browser access. Remote Magpie
discovery sends a nonce and key hash before verifying an address-bound
HMAC proof, not the secret or provider headers. New Go/plugin redirect
guards keep credentials at their origin. These features are not Magpie
analytics collectors.

## Verification actually run

- `TestPrivacyBuildContainsNoRetiredExporters` failed on the restored
  exporter before deletion, then passed after deletion.
- The Markdown link guard failed with the upstream redirect restored, then
  passed after restoring the direct vendor URL.
- Targeted privacy/archive/settings regression selection passed in nine
  Go packages: settings, settingsapi, source, update, library, provider,
  gui, gateway and cli.
- Site privacy/source/worker checks: 61 passed, zero failed.
- Chromium/WebKit: all 14 privacy-settings/archive checks passed. The
  larger three-file selection passed 17/18; Chromium Built-in plugins
  timed out waiting for the routing switch at `builtins.test.cjs:250`.
  This failure was inspected but is not claimed fixed.
- Native Windows `go vet ./...` passed. Linux amd64 `go vet -tags nogui
  ./...` and `go build -tags nogui` passed.
- Remote Magpie key-disclosure and same-origin redirect regression
  selection passed in provider and gateway packages.
- Full `go test -tags nogui ./... -count=1 -timeout=180s` did not pass.
  Failures/timeouts include agent (Alma allocations, WorkBuddy macOS
  fixtures and timeout), appdir allocations, profile timeout, provider
  Codex helper/panic, sessions paths/allocations, sqlitedb malformed Windows
  environment and old dist source scans, update stalled-download/dpkg
  fixtures, and usage account mapping. Detailed output is in the package
  evidence directory. These failures are not waived or described as passed.

## Limits

This is a bounded source-removal audit and privacy regression gate, not
full-suite release acceptance or whole-machine zero-egress certification.
No live accounts, production gateway, installed app or user agent
configuration were changed. Native GUI interaction and packet capture
were not run; third-party plugin internals and WebView2 diagnostics were
not audited. Windows package build/smoke/PE/checksum/ZIP evidence is
recorded separately beside the produced artifacts, not asserted here in
advance. The local package is unsigned and is not an upstream release.
