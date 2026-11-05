# Privacy Source Audit

Reviewed source: local privacy baseline `f75858cc1a8d499354ca469dd77b95026867e345` merged with upstream snapshot `b61c71448c4fbbce97a664efb1b72e70633dc454` (`v0.1.2953`), followed by the removals recorded in this change.

Removed or kept absent from the merged source:

- PostHog usage statistics sender and its startup hooks.
- Partner behavior collection and its event persistence/send path.
- OTLP request/session exporter, plugin, settings page and activation paths. Legacy settings remain inert; `OTelExport` returns an empty configuration and ignores environment overrides.
- Magpie icon URL proxy and its caller-side URL rewriting. The site route returns 404 without fetching a caller-supplied URL.
- Website analytics/session recording, PostHog relay and counted sponsor/download events. Worker platform observability remains disabled.

Kept: local usage views, vendor/model requests, third-party plugin behavior, agent relays serving user requests, and explicitly configured encrypted sync. Update feed requests remain for update functionality; this audit found no account, prompt, session or installation identifier added to them.

Checks run:

- `go test ./internal/settings ./internal/settingsapi` passed.
- `go test ./internal/settings -run '^TestPrivacyBuild' -count=1` passed.
- `node --test site/privacy.test.mjs site/privacy-source.test.mjs` passed (33 tests).
- `node --test site/worker.test.mjs` passed (28 tests).
- Full related Go package checks were attempted. `internal/provider` failed in a real Codex restart test; rerunning with that test skipped still failed `TestGitOnDiskIsWhatGitFinds` and `TestGitOnDiskAgreesWithGit` for linked worktrees. These failures are outside the privacy changes.
- Windows amd64 app build passed using the `release-windows` resource and build flags. PE machine type is `0x8664`.

Artifact: `dist/magpie-windows-amd64-v0.1.2953-privacy.exe`, SHA-256 `0CEE845668FC6847270AF04CABCB8B51B9B54DBA36BFDCF32C84F79AA9FEBE0E`.

Limits: source checks establish the reviewed code paths and tests, not a whole-machine network trace. Third-party plugins and intentional provider/model traffic are outside Magpie-owned reporting. The GUI, update and library package test outcomes were not retained by the test runner and are not claimed as passed.
