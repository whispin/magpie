# Privacy source audit — 2026-11-09

Upstream reviewed: `80ccaba6413488b1354b7753644e0062870e8cfe`, 163
incoming commits after `c39d36644742a10a4730f0ffc5a03d877f185541`.
The local pre-pull revision was `79ddb69e24a7d0eeb6f07263450dfe7ae8154f7f`;
the working tree was already clean, so no empty preservation commit was made.
This audit accompanies the merge and privacy removals. The package's
`evidence/source-review.json` and `build-manifest.json` identify the exact
committed source revision and tree built.

## Source removals

- Removed the incoming website PostHog relay and analytics/session-recording
  bootstrap, including the visitor-IP forwarding path. Kept deployment
  observability disabled and the existing direct, uncounted partner links.
  Preserved the new public release-file R2 mirror and GitHub download fallback.
- Removed automatic Remote Magpie update senders and scheduler, CLI startup
  registration, and dormant CLI/GUI remote download/install callbacks.
  Disabled release-feed functions alone did not cover this separate sender.
  The authenticated compatibility endpoint now always answers `unsupported`;
  no callback can activate an updater. Local legacy status display remains inert.
- Removed an existing Library marketplace icon cache-miss downloader and its
  image-only helpers. Listing icons now use embedded bytes or an existing local
  cache; missing icons show initials without retrying. Explicit resource
  searches/installs and icon imports keep their intentional functionality.
- Preserved absent stats/OTLP/partner-event exporters, inert saved telemetry
  settings/environment handling, local-only request archives, disabled core
  update feeds and automatic executable selection, and removed public icon relay.
- Extended the site source gate to all executable top-level `.js` helper modules.
  Updated affected tests and subsystem/reference documentation with the removal.

## Sender classification

Reviewed Go application, bundled modules/plugin host, dependency manifests,
embedded GUI, gateway key page, browser extension, site worker/public assets
and incoming network changes. Independent read-only Go and web reviews found
the remote-update and Library icon paths above; both were removed. No
unresolved Magpie-owned collection/reporting sender remains in this bounded
review.

Preserved intentional traffic includes configured provider/model/authentication
requests, search and Decisions requests, Codex WebSocket transport, configured
Remote Magpie model/quota reads, explicitly enabled partner feeds, public
catalogs and plugin/skill maintenance, and passphrase-encrypted configured
sync. User-requested browser recording is tool output, not website analytics.
Plugin-host memory observations travel over stdout IPC for local recycling,
not to an external collector. Client User-Agent forwarding reaches only the
selected configured provider; it is not a Magpie analytics pipeline.

No incoming `go.mod`, `go.sum` or `plugins/` change introduced a telemetry
dependency in this range. Third-party MCP catalog entries mentioning analytics
products are catalog metadata, not an activated collector.

## Verification actually run

- Existing site source regression failed on the restored PostHog code before
  removal. Final site privacy/source/worker run: 68 passed, zero failed.
- New `TestPrivacyBuildContainsNoRemoteUpdateSenders` failed on the live and
  dormant update paths before removal, then passed after deletion.
- New `TestPrivacyMarketIconsUseOnlyLocalBytes` failed with one outgoing request
  before removal, then passed with zero requests and a positive cached-image case.
- Targeted Go privacy/archive/market regressions passed in settings, settingsapi,
  source, update, library, provider, gui, gateway and davsync. The CLI package
  compiled successfully but had no matching tests after callback-test removal.
  The inert update endpoint is exercised with full, held, read-only and absent
  keys, browser origins and sharing boundaries.
- Chromium/WebKit privacy settings (five languages) and archive checks (en/zh):
  14 passed. Marketplace icon rendering: eight corner/initial checks and eight
  featured-skill checks passed in en/zh/ja/de. Total browser checks: 30 passed.
  Existing Playwright 1.62.1 and matching cached browsers were used after initial
  module/revision setup failures; no new project dependency was installed.
- Final native Windows `go vet ./...` and Linux amd64 `go vet -tags nogui
  ./...` passed. Changed Go files were formatted. Earlier merge/import errors
  and obsolete retry-count expectations were corrected, not waived.

## Limits

This is a local privacy-source build, not upstream release acceptance or
whole-machine zero-egress certification. Full Go/GUI suites, native GUI
interaction, live-account/provider/plugin/sync scenarios and packet capture
were not run. Third-party plugin internals and WebView2 diagnostics are outside
this source audit. Deployment-side Cloudflare dashboard analytics/injection
was not inspected or changed; source removal is not a deployment certification.

No production service, live account, agent configuration, installed application
or remote deployment was changed. No push or signing is performed. Windows
GUI/CLI build, PE metadata, version/help/license smoke and ZIP/hash evidence
are recorded beside the resulting artifacts after execution.

## Second refresh — upstream 195d79939

The later refresh preserves local `b7a1101e9ab07a4d9559cb223a5faf3ee63cb94d`
on `backup/local-before-upstream-20261109-b7a1101e9` and merges 70 incoming
commits through `195d79939e215828c8b1cca73650b1d5c5cb8318`. The worktree
was clean before pulling; no empty preservation commit was made. This section
and the new `dist/privacy-20261109-195d79939/evidence/` supersede the earlier
refresh record for the new package. They do not replace the earlier artifacts.

### Source disposition

- The merge restored `internal/otlp/otel_wire.go`, its exporter tests and
  `plugins/otel/otel.go`. The existing retired-exporter source regression
  failed on all three before removal. Deleted them and the gateway exporter
  tests; retained the absent exporter registration, collector assets and
  telemetry controls. Legacy settings/environment values remain inert.
- Resolved the automatic installer conflict in favor of the existing inert
  implementation: startup cannot switch to an unreviewed installed binary.
  Removed new tests of that retired installer; retained the valid stat helper
  test and the executable-identity behavioral privacy tests.
- Preserved the current worker without PostHog capture/bootstrap, analytics
  relay, visitor-IP forwarding or icon proxy. Wrangler observability stays
  disabled; partner/sponsor links remain direct and unattributed.
- Kept the privacy documentation in English, Chinese and Japanese, regenerated
  `llms-full.txt`, and replaced instructions for the removed collector tests.

### Checks observed for this refresh

- Privacy/archive/market and builtin checks passed in settings, settingsapi,
  source, update, library, provider, gui, gateway and davsync. Local observer
  and body-retention checks passed in usage, gateway and pluginrt.
- Site privacy/source/worker run: 70 passed, zero failed. Chromium/WebKit
  privacy settings in five languages and local archive checks in en/zh:
  14 passed, zero failed, using existing Playwright 1.62.1 and cached engines.
- Native Windows `go vet ./...` and Linux amd64 `go vet -tags nogui ./...`
  passed. After test-fixture repair, update vet passed on both platforms.
- Complete settings, settingsapi and source packages passed. The initial
  complete update run exposed a Windows dpkg fixture using an NTFS alternate
  stream (`magpie:amd64.list`) and a wall-clock moving-download test. The
  fixture now uses an ordinary file on Windows while keeping Linux multiarch
  coverage; the moving-download test uses a virtual clock and local pipe,
  still exercising download, byte integrity, single-attempt and step behavior.
  Both failed cases passed after repair; the complete update package then
  passed. No runtime timeout or package detection behavior was changed.

The earlier Limits section also applies to this refresh. Build identity,
PE metadata, binary smoke and archive verification are recorded against the
new committed source beside the artifacts after they actually execute.

### Final local-metadata boundary

The backend review found the website-readable `/v1/magpie/omarchy` endpoint:
it exposed local theme, palette and font metadata through a CORS/private-network
exception. This was not an outbound HTTP sender but disclosed local desktop
metadata to website code. Removed its handler, routes, origin/environment
exception and website polling/permission/cached-theme path. Native GUI theme
integration remains separate; the website keeps built-in palettes and the
browser light/dark preference.

`TestPrivacyWebsiteCannotReadLocalTheme` failed before removal on CORS and
private-network headers and successful OPTIONS responses. It passes after
removal through the real handler/lanGuard alongside foreign-page, proxy and
read-only-route checks. Remaining checks are recorded in artifact evidence.

Intentional external Codex telemetry forwarding creates no Magpie payload and
is preserved with provider/model/auth requests, encrypted sync and configured
plugins. The backend/dependency audit found no further Magpie-owned reporting
sender. Third-party plugin internals and live network behavior are not certified.

The native theme browser regression initially assumed one fixed 260px wheel
step revealed its control after font rows were added. It now uses the existing
reader `reach` helper; application layout and native theme code are unchanged.
Final browser and platform results appear in artifact evidence.
