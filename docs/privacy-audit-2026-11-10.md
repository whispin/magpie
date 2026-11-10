# Privacy source audit — 2026-11-10

## Reviewed source

Local pre-pull revision: d8053000198972764d3f9f38efa63baa0627448c.
The worktree was already clean; no empty preservation commit was created.
Incoming origin/main: 2545bce6e775d4259513e01db5d936959cbc5cbd (135 incoming commits).
Merge and update-feed removal: 2c0b05b0ee8f78703adee0bf28bb1a8b0f97afa8.
The package evidence records the exact final committed source and tree.

## Source disposition

- Preserved deletion of Magpie statistics/OTLP exporters, plugin registration,
  partner collection, icon relay, automatic remote updater and website analytics.
  Legacy saved telemetry settings and environment variables remain inert.
- Removed the new every-version release-feed sender: LatestEvery returns
  ErrDisabled, like LatestIn. Deleted the dormant latestAt sender and its feed
  helpers/imports. The behavioral regression intercepted three requests with
  upstream code, then passed after removal.
- Removed import-dialog render-time remote icon acquisition. Opening, redrawing
  and cancelling a link no longer asks its author's icon host. Add/Replace
  explicitly acquires the icon before saving; a failed icon does not block import.
  The browser regression failed on a uniquely tagged icon request before consent,
  then passed across Chromium/WebKit, five languages and narrow/wide windows.
- Kept request archives local-only even with configured encrypted S3 sync.
  Preserved source mirror credential boundaries and startup executable identity.
- Refreshed generated llms-full.txt after merging privacy documentation.

## Sender classification

Three independent read-only reviews covered Go/dependencies, embedded GUI and
bundled JS/native filter, and website worker/public assets. The concrete owned
paths requiring action were the new feed helper and pre-confirmation icon GET.
Both are resolved; no concrete unresolved owned collection sender remains in
this bounded review. Evidence includes the individual audit inventories.

Preserved intentional provider/model/auth/search/media requests, plugin and
public catalog maintenance, explicit diagnostics, local usage, and configured
passphrase-encrypted sync. Website release APIs/R2 copy public release bytes,
not visitor events. Plugin host memory/usage messages are local stdout IPC.

Incoming memory distillation is off unless enabled; model-based distillation
and manual Tidy send historical text/memories through the selected gateway
model and normal masking/routing. This is intentional model functionality,
not a claim that every memory operation is local-only. Enabled plugin sign-in
hooks receive account labels (potentially email), not credentials; third-party
plugin behavior remains outside Magpie-owned collector removal.
New client IPs stay in the local ledger and are stripped from inspected sync
and remote-ledger outputs. Corresponding boundary regressions passed.

## Verification actually observed

- Red-before/green-after proofs for every-version update feed and import icon
  consent. Initial compile/fixture failures were corrected before behavioral proof.
- Targeted privacy tests passed in settings, settingsapi, source, update,
  library, provider, GUI, gateway and davsync. Local usage observer/body capture
  tests passed. pluginrt had no tests matching that observer filter.
- Complete update package passed. New client-IP, memory/model and middleware
  boundaries passed in usage, GUI, middleware, plugins/middleware and memdistill;
  gateway had no matching tests in that additional boundary filter.
- Site privacy/source/worker: 70 passed, zero failed. Its initial generated-text
  mismatch was fixed by regenerating llms-full.txt, not by weakening the test.
- Chromium/WebKit privacy controls/archive: 14 passed. Import icon, balance and
  Gemini import: 50 passed across all five languages and narrow/wide windows.
  Existing cached Playwright 1.62.1 and matching engines were used.
- Native Windows amd64 go vet ./... and Linux amd64 go vet -tags nogui ./...
  passed. Changed Go formatting check printed nothing.
- Tests use isolated temporary HOME/config with pinned Go caches; browser APIs,
  model endpoints and credentials are fixtures, never live account data.

## Limits

This is a local unsigned source build, not upstream release acceptance or
whole-machine zero-egress certification. Full Go/GUI suites, interactive native
GUI checks, packet capture and live provider/plugin/sync scenarios were not run.
An optional broader core-package run was interrupted by executor kernel timeout
and is not counted as a pass; no surviving child was observed afterward.
Third-party plugins, external Claude/Codex, WebView2 diagnostics and external
native helper dependencies are separate ownership boundaries. Cloudflare
hosting dashboard injection/logging was not inspected or changed.

No push, signing, remote deployment, installation, live configuration or running
service replacement is performed. Actual build, PE/version/help/license smoke,
archive integrity and SHA-256 results live alongside the resulting package.
