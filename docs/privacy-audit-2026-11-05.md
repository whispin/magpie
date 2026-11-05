# Privacy Source Audit

Reviewed source: `3846f42cb793ccf23b14ed056de8bd6c851094c5`, which merges
the local privacy-removal commit `180e82b27` with upstream `4cb7159f1`
(`origin/main`). The upstream changes from `6abacd46` through `4cb7159f1`
were reviewed for senders in the Go application, embedded GUI, site worker,
browser extension and public assets. The final Go changes through
`4cb7159f1` were also reviewed for new network paths. No new Magpie-owned
privacy-data upload, telemetry/analytics sender, usage-statistics reporter,
or browser tracking script was found.

Removed or kept absent from the merged source:

- PostHog usage statistics and startup reporting hooks.
- Partner behavior collection, persistence and reporting.
- OTLP request/session export, its plugin, settings page and activation
  paths. Legacy settings are inert; `OTelExport` is empty and ignores
  environment overrides.
- Magpie icon URL proxying and caller-side URL rewriting. The site route
  does not fetch a caller-supplied image URL.
- Website analytics/session recording, PostHog relay and counted
  sponsor/download events.
- Magpie-generated OpenCode tracing headers, project fingerprints and
  machine environment metadata. Caller-provided values are preserved.

Reviewed remote changes with privacy-relevant local behavior:

- Search request and response bodies are kept in Recent Calls memory and
  are written to the local request archive only when local archiving is
  enabled. This path is not added to usage sync or sent to a Magpie server.
- Remote Magpie model listings carry a random per-process loop-detection
  identity and route history. `X-Magpie-Hops` is set only for configured
  Remote Magpie requests; ordinary vendor requests do not receive it.
- GLM Coding Plan search sends a user-requested query to the configured
  plan's search service with its plan credential. It is not Magpie
  telemetry.

Kept: local usage views, intentional provider/model and authentication
requests, external plugin functionality, user-requested search, agent relays
serving user requests, update functionality, and explicitly configured
encrypted sync. Third-party plugins may make their own requests and are
outside this source audit.

Checks run against the reviewed source:

- Targeted Go privacy, OpenCode and Remote Magpie tests passed for
  `internal/provider`, `internal/settings`, `internal/settingsapi`,
  `internal/source`, `internal/update`, `internal/library`, `internal/gui`,
  `internal/gateway` and `internal/catalog`.
- `node --test site/privacy.test.mjs site/privacy-source.test.mjs
  site/worker.test.mjs` passed: 61 tests.
- `GOOS=windows go vet ./...` passed.
- The full `go test -tags nogui ./...` run did not pass. It reported a
  10-minute timeout in `internal/agent` at
  `TestClaudeTierPickedAsTheMainModelStays`, and failures in
  `TestWorkBuddyRestartOnMac`,
  `TestWorkBuddyOwnSaveAfterStartIsNoChange/darwin`,
  `TestAsideOfflineDisconnectRestoresWithoutDaemon` and
  `internal/appdir/TestFoldersJoinedOnce`; the run was then interrupted.
- Windows amd64 desktop app built with the repository's `production` and
  `comlauncher` tags at version `v0.1.3005-48-g3846f42cb`. Running
  `version` reported that version. PE machine type is `0x8664`; the ZIP
  contains the matching EXE.

Artifacts:

- `dist/magpie-windows-amd64-v0.1.3005-48-g3846f42cb-privacy.exe`, SHA-256
  `B546D207F5133AB16B85BACCD151B5374AE6804B3D65A32220D912AD582A7057`.
- `dist/magpie-windows-amd64-v0.1.3005-48-g3846f42cb-privacy.zip`, SHA-256
  `0E41D6C06248124BEF83C114AAE2EAABB49D07C2B4705A0F7898B649E09E277A`.

Limits: this was a source and regression-test audit, not a live network
capture or a claim of whole-machine zero egress. The full Go suite did not
complete successfully. Third-party plugin internals and native WebView2
runtime diagnostics were not audited.
