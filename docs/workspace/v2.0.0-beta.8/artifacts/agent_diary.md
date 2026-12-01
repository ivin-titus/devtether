# Agent Diary — v2.0.0-beta.8

Append-only working record. New entries are prepended newest-first. Earlier entries include both prepended and appended historical records, so the leading date is authoritative; do not reorder history for presentation.

## 2026-12-01 — CLI stderr blocker resolution (Devin: selected mode SWE-2 Flash Max; runtime model not independently confirmed)

- Implemented `cmd/devtether/main_test.go`: TestMain builds the real binary once; table-driven subprocess cases cover up/status/routes/routes add/routes remove/logs/init/doctor/down known-failing paths with isolated XDG_RUNTIME_DIR/TMPDIR/log dirs, separate stdout/stderr, bounded deadlines, and no host daemon/DNS/sudo/installed-binary contact. `TestRoutesCheckOfflineExitCode` starts an isolated daemon and verifies the `routes --check` exit-2 contract.
- Sensitivity proven in a disposable worktree: removing main.go's centralized stderr print makes `TestCLIErrorVisibility` fail for every case with empty stderr. Focused `go test ./cmd/devtether` passes.
- Corrected the beta.8 CHANGELOG: static backends check configured+actual proxy ports, live backends check the actual listener only; consolidated overlap; added 404 guidance/regression/tooling notes; detached-log wording is limited to final components.
- Exact historical SHAs recorded for known integrated references: `be6d5b6`, `a063319`, `7274f70`, `f05b76e`, `0e15e5d`; unrecoverable historical feature/devin SHAs remain subject-only. Verification: focused tests, sensitivity, `make test` 8/0, functional QA 24/0; independent review `ea0ea58162124aa897ab5aa09f95708c` returned APPROVE after the GoReleaser latest-release record was corrected.

## 2026-12-01 — Commit-reference normalization (Devin: selected mode SWE-2 Flash Max; runtime model not independently confirmed)

- Replaced verified unsigned commit-hash citations with commit messages and kept signed commit hashes after a repo-wide Markdown hash scan. Non-Markdown hits were binary/test fixtures, not commit references.
- Verification: `git diff --check`; commit-message references checked against `git log` subjects; signed (`%G?` = E) hashes left unchanged.

## 2026-12-01 — Governance and release-compliance audit (Devin: selected mode SWE-2 Flash Max; runtime model not independently confirmed)

- Audited `AGENTS.md`, `CONTRIBUTING.md`, ADR-010, engineering standards, workspace conventions/agent skills, GitHub templates, and CI/release configuration; corrected CONTRIBUTING CI-enforcement wording, PR-template `make test` mandatory/CI-authority wording, and the bug-report Go version example.
- Recorded owner-disposition findings: mandated table-driven CLI stderr regression coverage is not present under `internal/cli`; current engineering standards contain no `internal/daemon` test exemption, so the beta.7 deferred exemption appears obsolete while tracker reconciliation remains reserved.
- Attribution: this session and the previous UX session/review child report selected Devin mode `swe-2-flash-max` (picker selection; runtime model not independently confirmed); recent commits carry the Devin co-author trailer and no `Signed-off-by` was observed; owner accountability and signed integration/DCO acceptance remain pending.
- Licensing/provenance: no dependency or vendored asset changes; `go.mod`/`go.sum` unchanged; beta.8 dependency maintenance updated `x/sync`, `x/term`, and `x/sys`; license texts are not vendored and this documentation amendment introduces no new attribution obligation.
- Verification: `git diff --check` clean; `PATH=$HOME/.local/bin:$HOME/go/bin:$PATH make test` = 8 passed / 0 skipped. Focused independent post-edit review `7183b4b7cfbf46edb74706201a80c98c` returned APPROVE on the 97-line governance delta with no blocking findings.

## 2026-12-01 — Final documentation correction pass (Devin: model not recorded)

- Applied the owner-directed final narrow documentation corrections on top of the amended `docs: reconcile documentation and source comments` commit: precise add-time/startup/on-demand health-probe wording, middleware 1xx/101/hijack comment, uid-0 trusted-system runtime-directory exception, ADR-011/README non-TTY `--setcap` versus interactive-only resolver guidance, ADR-006 Linux-only capability wording, unambiguous port-8080 static-versus-live restrictions, OS-specific privileged-port guidance, and Quick Start foreground-terminal guidance.
- Verification: `gofmt`, `git diff --check`, and `PATH=$HOME/.local/bin:$HOME/go/bin:$PATH make test` — 8 passed / 0 skipped (golangci-lint v2.15.0, govulncheck v1.7.0, vet, `go test -race -count=1 ./...`, darwin/arm64 cross-compile, linux build). Documentation QA: 119 tracked files / 51 Markdown / 44 Go; beta.8 wording stayed candidate/unreleased-only; `go.mod`/`go.sum` and `CHANGELOG.md` unchanged.
- Focused independent review `7183b4b7cfbf46edb74706201a80c98c` returned APPROVE on the 210-line correction diff with no blocking findings; this verification record was appended after that verdict. Linux runtime only; owner acceptance/signed integration pending.

## 2026-12-01 — Repository-wide documentation reconciliation (Devin: model not recorded)

- Executed the approved beta.8 documentation audit/correction batch on `feature/devin`: corrected README onboarding/install/proxy wording, SECURITY support-table/contact wording, the issue-template architecture pointer, PRD/engineering/architecture/ADR accuracy, config/daemon/DNS/logger/CLI comments and help, and renamed `internal/proxy/objective7_test.go` to `internal/proxy/proxy_edge_behavior_test.go`.
- Preserved beta.8 scope wording per owner direction: PRD uses explicit `v2.0.0-beta.8`; no CHANGELOG, release closeout, tracker reconciliation, merge, or release publication.
- Verification: `gofmt`, `git diff --check`, and `PATH=$HOME/go/bin:$PATH make test` — 6 passed / 2 skipped (golangci-lint and govulncheck unavailable locally); module verify/tidy, vet, `go test -race`, darwin/arm64 cross-compile, and linux build passed. Linux runtime only; final owner review remains pending.

## 2026-11-30 — Objective 7 focused corrections after owner preliminary review (Devin: model not recorded)

- Applied the owner-requested corrections before amending the objective-7 handover:
  proxy-generated failure access summaries are `DEBUG` with one throttled `WARN`
  diagnostic per target URL/cooldown; backend-generated `5xx` remain `ERROR`;
  hijacked upgrades log a neutral `DEBUG` `→ hijacked` outcome instead of a
  fabricated `101`; `ValidateAuthority` rejects percent-encoded/non-ASCII host
  forms; `sanitize` covers method/host/path/query metadata.
- Added regression coverage for bounded default-mode output, deterministic
  shared-target throttle behavior, backend `5xx` `ERROR`, verbose visibility,
  sanitization, implicit final `200`, no-final-response no-summary, and neutral
  hijack reporting; retained failed-upgrade/streaming/health contracts.
- Independent post-correction review `db27403243d5477697a76215de8ca979` returned
  sound-with-conditions with no product-code defects; its test-coverage
  conditions were addressed. Verification: `gofmt`, focused `go test`,
  `PATH=$HOME/go/bin:$PATH make test` 8 passed / 0 skipped, `git diff --check`.
  Evidence: `audit_report.md` §1ae.

## 2026-11-30 — Objective 7 forwarded headers + proxy logging implemented (Devin: model not recorded)

- Implemented beta.8 objective 7 on `feature/devin` baseline `8cd3a63`:
  `netutil.ValidateAuthority` rejects malformed HTTP authorities before
  normalization; proxy forwarding preserves the validated original authority in
  `X-Forwarded-Host`, removes untrusted `X-Forwarded-Port`, and keeps `SetURL`
  backend `Host` policy; proxy access summaries moved from `[access]` to
  `[proxy]`; proxy-generated backend failures emit throttled WARN diagnostics
  keyed by route host + target URL while backend-generated 5xx remain ERROR;
  response-state logging handles 1xx/final/implicit-200/cancelled/hijacked-101
  cases without fabricating success; `sanitize` strips terminal controls.
- Independent pre-mortem `456f86fd7e87426ca8ac24bd4e3c4575` returned
  sound-with-conditions; post-implementation review
  `7f6fc038667a4e6cac58b3b8fe0c753c` returned sound with no confirmed defects.
  The reviewer noted `ValidateAuthority` is intentionally narrower than full RFC
  authority grammar for `.localhost` routing scope.
- Verification: `gofmt`, focused regressions, `go test -race -count=1 ./...`,
  `go vet ./...`, `go mod verify`, `git diff --check`, and `make test` 8 passed /
  0 skipped with CI-pinned `golangci-lint` v2.15.0 and `govulncheck` v1.7.0.
  Linux runtime only; darwin/arm64 remains cross-compile evidence. Evidence:
  `audit_report.md` §1ad.
- Committed and pushed as one objective-7 handover commit for owner review;
  owner verification and signed integration remain pending. Beta.8 remains
  open; no PR/merge/release/closeout.

## 2026-11-30 — Objective 6 owner-requested correction pass (Devin: model not recorded)

- Applied only the owner's focused corrections to the objective-6 implementation:
  DNS `Serve` tests now use already-bound ephemeral UDP sockets instead of
  reserve-close-rebind ports; `ValidateDNSBind` explicitly rejects bracketed
  forms such as `[127.0.0.1]:5335`; the fallback startup regression now checks
  TCP+UDP cleanup, IPC absence, and cannot hang on unexpected success; live
  fallback-port rejection coverage proves no router/tracker/probe mutation; and
  detached child-failure propagation is covered through `daemonize`.
- Docs/workspace synchronized, including explicit bracketed-form rejection in
  user docs. No production DNS validation weakening, dependencies, redesign,
  objective-7 work, PR, merge, or release closeout.
- Verification: focused regressions, `go test -race -count=1 ./...`, `go vet
  ./...`, `go mod verify`, `make test` 8 passed/0 skipped, `git diff --check`.
  Linux runtime only; darwin/arm64 remains cross-compile evidence. Evidence:
  `audit_report.md` §1ab.
- Owner verification and signed integration remain pending; beta.8 remains open.

## 2026-11-30 — Objective 6 DNS bind + proxy-target prevention implemented (Devin: model not recorded)

- Implemented beta.8 objective 6 on `feature/devin` baseline `c5f8a24`:
  `dns.bind` is validated as literal IPv4 loopback `127.0.0.1:<port>` with a
  numeric port 1-65535 in config and again at `dns.Server.Listen`; static
  routes reject backend port == configured `proxy.port`; startup re-checks
  static routes against the actual bound proxy port after DNS/proxy bind and
  before tracker registration, IPC, readiness, serving, or health probes,
  closing opened listeners on rejection; live `POST /routes` rejects the
  daemon's immutable actual `RuntimeInfo.ProxyPort` before engine/tracker
  mutation or probing and fails closed on missing metadata; stopped-doctor
  preflight fails when the 8080 fallback would collide with a configured
  backend.
- Port 8080 is not globally reserved: it remains valid whenever the proxy is
  not actually bound there. No DNS answer/resolution behavior, dependencies,
  config schema, IPC schema, or objective-7 work changed.
- Verification: `gofmt`, `go test ./...`, `go test -race -count=1 ./...`,
  `go vet ./...`, `go mod verify`, `make test` 8 passed/0 skipped with
  CI-pinned `golangci-lint` v2.15.0 and `govulncheck` v1.7.0, `git diff
  --check`. Linux runtime only; darwin/arm64 is cross-compile evidence.
- Independent reviews: pre-mortem `dadcc4f95f144c5f8222201231a89110` returned
  sound-with-conditions (conditions resolved by the owner prompt); post-review
  `dbd956675b1648849b8bfb484705471b` returned sound-with-conditions with no
  confirmed code defects. Its low findings were resolved: PRD wording
  qualified static-vs-live checks, this diary entry added, and
  `TestRunUpRejectsFallbackProxyTargetBeforeServing` added for the fallback
  actual-bound startup failure path. Evidence: `audit_report.md` §1z/§1aa.
- Committed and pushed as one objective-6 handover commit for owner review;
  owner verification and signed integration remain pending. Beta.8 remains
  open; no PR/merge/release/closeout.

## 2026-11-30 — Beta.8 dependency maintenance (Devin: SWE-2 Flash Max)

- Investigated Dependabot PRs #17/#18: both failed only `Security &
  Vulnerability` because they target `main`'s Go 1.27.1 graph; `govulncheck`
  reported affecting standard-library vulnerabilities fixed in Go
  1.27.2/1.27.3/1.27.4. The other five checks passed; this was not a dependency
  incompatibility.
- Applied the compatible updates together on `feature/devin`: `x/sync`
  v0.24.0 → v0.25.0, `x/term` v0.47.0 → v0.48.0, and required direct `x/sys`
  v0.49.0 → v0.50.0; `.github/dependabot.yml` now targets `develop` for gomod
  and github-actions updates.
- Verification: `go mod verify`, `go mod tidy`, `make test` 8 passed/0 skipped
  (lint, vet, govulncheck, race tests, darwin/arm64 cross-compile, linux build),
  `git diff --check`; Linux runtime only, macOS remains cross-compile/CI
  evidence. Working tree only; no commit/push/merge/PR/tag; #17/#18 untouched.

## 2026-11-30 — Beta.8 workspace reconciliation corrections (Devin: SWE-2 Flash Max)

- Owner accepted the pushed workspace-reconciliation commit subject to minor
  corrections; this entry supersedes the `model not recorded` attribution for
  the reconciliation/runtime-diagnostics session: session metadata reported
  selected Devin mode `swe-2-flash-max` (picker selection; runtime model not
  independently confirmed), recorded as `SWE-2 Flash Max`.
- Corrected objective 6 wording to DNS listener binding validation plus invalid
  proxy-target prevention, explicitly not a DNS answer/resolution change; fixed
  objective 3's evidence reference away from `implementation_plan.md` §8; marked
  the workspace reconciliation task committed/pushed/owner-accepted with signed
  integration still pending; clarified the `fix(cli): clarify doctor diagnostics output` commit as the verified
  pre-reconciliation baseline rather than current HEAD.
- Documentation-only amendment of the reconciliation commit; no code, tests,
  dependencies, config, merge, PR, tag, or beta.8 closeout.

## 2026-11-30 — Beta.8 workspace reconciliation (Devin: model not recorded)

- Read the mandated references and beta.7 workspace, then reconciled beta.8
  `tracker.md` to the seven approved release objectives plus separate
  documentation/QA/closeout tasks; verified `origin/develop` = `be6d5b6` and
  `origin/feature/devin` = the `fix(cli): clarify doctor diagnostics output` commit.
- Added release-oriented front matter to `implementation_plan.md`, a
  release-wide index and pending-objective scope note to
  `discussion_space.md`, a current-state summary/navigation index to
  `audit_report.md`, and documented the diary ordering convention.
- Corrected README's beta.8 status wording only; no code, test, dependency,
  config, or release-closeout changes. Recorded the owner's clarification
  that beta.8 Devin work was predominantly SWE-2 with some SWE-2 Flash and
  Fable limited to one task; per-task model attribution remains recorded only
  where already evidenced, otherwise `model not recorded`; the human owner
  remains accountable.
- Documentation-only working-tree changes; no commit/push/merge/tag/closeout.

## 2026-11-30 — Final owner verification recorded for doctor diagnostics (Devin)

- Owner verified the `fix(cli): clarify doctor diagnostics output` commit and
  accepted the runtime listener visibility and daemon-aware diagnostics
  improvement, including the UX polish; running/stopped diagnostics,
  privileged/unprivileged configs, representative DNS route messaging, config
  mismatch warnings, runtime listener visibility, and exit behavior all passed.
- Owner-reported local `make test` passed all 8 checks with zero skips.
- Recorded final verification in the tracker, `audit_report.md` §1x, and the
  implementation plan. Workspace record update only; beta.8 remains open.

## 2026-11-30 — Doctor CLI UX polish + owner verification recorded (Devin)

- Owner functional verification passed for runtime listener visibility,
  running/stopped daemon diagnostics, embedded and system DNS checks,
  configuration mismatch detection, and fallback reporting; local `make test`
  passed all 8 checks with zero skips.
- Applied the approved presentation-only polish: DNS diagnostics now identify
  the selected `.localhost` domain as a representative test route, Embedded DNS
  and System DNS messages are shorter and parallel, Linux setcap guidance is
  optional/context-aware for stopped privileged binds only, config-mismatch
  paths are split onto separate lines, and doctor labels align consistently.
- Updated focused doctor tests plus README and architecture wording. No
  diagnostic mechanism, security boundary, exit semantics, dependency, or
  runtime metadata change.
- Verification: `go test ./internal/cli` ok; manual stopped `doctor --config`
  checks for unprivileged and privileged binds on Linux showed the intended
  output; `make test` passed 8/0 after the polish. Linux runtime only.
- Evidence recorded in `audit_report.md` §1w. Owner authorized one follow-up
  commit and normal push to `origin/feature/devin`; no merge/PR/beta.8 closeout.

## 2026-11-30 — Runtime diagnostics correction pass + authorized integration (Devin)

- Applied owner-requested corrections: embedded DNS proof now uses a direct
  bounded `miekg/dns` A-record query to the daemon-reported DNS listener and
  validates loopback answers; `doctor` reports `Embedded DNS` and `System DNS`
  separately; live-route retrieval failure is fatal; permission stays warning;
  held-lock/missing-socket and unsafe-path IPC cases have regression coverage.
- Reclassified the tracker entry as a `[Chore]` improvement under the release's
  valid categories while preserving §1t/§1u history; README and implementation
  plan updated to match.
- Verification: CI-pinned `golangci-lint` v2.15.0 and `govulncheck` v1.7.0
  installed under ignored `bin/`; `make test` 8 passed/0 skipped (lint 0 issues,
  vet ok, govulncheck no affecting vulnerabilities, race tests ok,
  cross-compile/build ok); `git diff --check` clean. Linux runtime only.
- Owner authorized one commit `feat(cli): expose runtime listeners and improve
  daemon diagnostics` and normal push to `origin/feature/devin`; no merge/PR/
  beta.8 closeout.

## 2026-11-30 — Runtime listener visibility + daemon-aware diagnostics implemented (Devin)

- Implemented the approved batch on `feature/devin` as uncommitted changes:
  daemon `/status` now carries immutable bind-derived `RuntimeInfo` (actual
  proxy/DNS addresses, configured proxy port, fallback reason) plus the
  absolute loaded config path; `status` renders the new rows; `doctor` is
  daemon-aware for running/stopped/unexpected-IPC states and warns on
  different-project config selection.
- Verification: focused `-race` tests for cli/daemon/proxy ok, `go vet ./...`
  ok, `make test` all checks passed (6 passed, 2 skipped — golangci-lint and
  govulncheck not installed locally), `git diff --check` clean, gofmt clean.
  Linux runtime verification only; darwin cross-compile is not macOS runtime
  verification.
- Evidence and remaining owner checks recorded in `audit_report.md` §1u.
  No commit/push/PR; beta.8 remains open pending owner verification.

## 2026-11-30 — Runtime listener visibility + daemon-aware diagnostics approved (Devin)

- Owner supplied the beta.8 batch brief and approved implementation in-session:
  actual bound proxy/DNS listeners, configured proxy port, fallback reason, and
  absolute loaded config path in daemon `/status`; `status` rendering;
  daemon-aware `doctor` for running/stopped/unexpected-IPC states and
  different-project config handling.
- Recorded scope in tracker, implementation plan §8, discussion decisions, and
  focused pre-mortem in audit_report §1t before code changes. Key conditions:
  immutable bind-derived metadata before IPC serve; absolute config path only
  for identification; doctor must not bind ports held by the running daemon;
  IPC absence requires the existing flock probe; embedded-DNS proof must query
  the bound DNS address; stopped-daemon DNS resolution is a warning limitation.
- No production code changed yet; no commit/push/PR. Beta.8 remains open.

## 2026-11-10 — Detached daemon log UID ownership UX refinement (Devin)

- Owner-side test: `sudo ./devtether up` after deleting `.logs` failed with
  `owned by uid 1000, not 0`. Investigated before editing.
- Finding: no code defect. `openLogFileForWrite` creates via `os.MkdirAll`
  before validation; reproduced on ext4 that root creation yields uid-0
  dir/file and passes. The uid 1000 implies the path is on a filesystem that
  does not honor Unix ownership (NTFS/exFAT/FUSE mounted uid=1000) or a
  pre-existing uid-1000 dir; cannot confirm owner's fs from here.
- Change (uncommitted): appended actionable recovery guidance to the two
  UID-mismatch errors only (same execution mode OR separate
  `settings.log_path`; non-POSIX fs note). No check weakened, no auto
  repair. Added 4 regression tests (first-run creation ownership/modes,
  foreign-owner dir/file via synthetic `unix.Stat_t`, concurrent creation).
  Updated architecture.md + advanced-port-configuration.md. No new deps.
- Verification: gofmt/vet/build/race-tests/lint(0)/cross-compile(linux+darwin)/
  diff-check pass; `bash scripts/test.sh` all checks passed (lint/govulncheck
  skipped by script PATH; lint run manually = 0 issues). Not committed/pushed.
- Security finding remains open; beta.8 stays open.

## 2026-11-10 — Detached daemon log safe-open: ownership-UID review + commit push (Devin)

- Owner asked for a focused read-only review of the ownership-UID wording
  discrepancy, then to commit/push the slice.
- Committed the completed slice as `bcb20c3` (`fix(cli): reject unsafe
  symlinked daemon log paths`) and pushed to `origin/feature/devin`
  (one commit ahead of `origin/develop` @ `f897117`). Working tree clean.
- UID review findings: `internal/cli/logfile.go` uses `os.Getuid()` =
  **real** UID, not the effective UID claimed in the implementation report.
  Verified Go semantics (`os.Getuid()`=real, `os.Geteuid()`=effective) and
  sudo behavior (`sudo id -u` and `sudo id -ru` both return `0`, so real ==
  effective under sudo). In every supported execution mode (normal, sudo,
  setcap) real == effective, so the choice has no behavioral effect.
  `logfile.go` matches the existing `internal/daemon/lifecycle.go`
  ownership check (also `os.Getuid()`); no production code uses
  `os.Geteuid()`. Code comments/docs/tracker say "current user" and are
  consistent; only pre-mortem PM-6 said "effective uid" (corrected).
- Recommendation (pending owner decision, no production code changed): keep
  `os.Getuid()` for consistency with `lifecycle.go` and fail-closed edge
  behavior; `os.Geteuid()` would match file-creation ownership semantics but
  diverges from the runtime-dir check and is behaviorally identical in all
  supported modes.
- Corrected workspace artifacts only (no production code): tracker status
  now records commit `bcb20c3` pushed; audit_report PM-6 wording fixed and a
  follow-up UID-review subsection added. Security finding remains open;
  beta.8 stays open.

## 2026-11-10 — Detached daemon log safe-open slice implemented + verified (Devin)

- Implemented the owner-approved safe-open helper `internal/cli/logfile.go`
  using `golang.org/x/sys/unix` (`Open`/`Openat`/`Fstat`), promoted `x/sys`
  to a direct dependency (`go mod tidy`; `go.mod` only, `go.sum` unchanged).
- Wired all three call sites through it: `daemonize()` writes,
  `lastStartupError()` reads, `devtether logs` reads. Unsafe paths fail
  closed before the detached child is spawned; FD 3 readiness, append mode,
  0700/0644 modes, and startup-error reporting preserved.
- Added 18 isolated `t.TempDir()` regression tests in
  `internal/cli/logfile_test.go` (file/dir symlink, trailing-slash dir
  symlink, custom `log_path` symlink, hardlink, group/world-writable
  dir+file, FIFO non-regular, safe read, `lastStartupError` symlink,
  daemonize fail-before-spawn, daemonize safe-path readiness round-trip,
  relative/default path resolution). Fake-child `TestMain` re-execs the
  test binary and signals readiness on FD 3.
- Discovered + handled two Linux quirks in tests/code: `ENOTDIR` (not
  `ELOOP`) for `O_DIRECTORY|O_NOFOLLOW` on a symlink-to-dir (message-only
  `Lstat` after failed open, never the security boundary), and trailing-
  slash `O_NOFOLLOW` bypass (neutralized by `filepath.Clean`).
- Verification: gofmt clean; `go test -race -count=1 ./internal/...` all
  ok; `go build ./...` ok; `go vet ./...` ok; `golangci-lint` v2.15.0
  `0 issues`; cross-compile linux/darwin amd64+arm64 ok; `git diff
  --check` clean. `bash scripts/test.sh` module-hygiene fails only due to
  intentionally uncommitted `go.mod` (x/sys promotion); govulncheck not
  installed. Details in `audit_report.md` §1l.
- Updated docs: `docs/advanced-port-configuration.md` §3 and
  `docs/architecture.md` detached-logs note now state the fail-closed
  boundary (final dir + `devtether.log` only; intermediate ancestors may be
  symlinks). Tracker task marked implemented+verified.
- No commit/push/PR/merge/release. beta.8 open. Security finding NOT marked
  resolved — awaiting independent review.

## 2026-11-10 — Detached daemon log safe-open slice started (Devin)

- Owner approved the read-only investigation's recommended remediation and
  requested implementation as one isolated security slice on `feature/devin`
  (baseline `develop` @ `f897117`). No commit/PR/release; beta.8 stays open;
  the security finding stays unresolved until independent review.
- Verified branch state: local `feature/devin` created tracking
  `origin/feature/devin` @ `f897117`, clean tree, `f897117` is the baseline.
- Pre-mortem recorded in `audit_report.md` §1l (PM-1..PM-8): final-component-
  only `O_NOFOLLOW` boundary, fd-anchored `Openat`+`Fstat` (no path-based
  check-then-open), hard-link rejection via `Nlink==1`, FIFO/device rejection
  via `S_ISREG`+`O_NONBLOCK`, umask/ownership strictness, portability
  (linux/darwin amd64+arm64), scope exclusions.
- Tracker: new `[Security]` active task added.
- Next: implement `internal/cli/logfile.go`, wire `daemonize()`/
  `lastStartupError()`/`devtether logs`, add regression tests, run full
  verification, update docs.

## 2026-11-10 — Independent audit of Slice 4 Batch 2 + 2.1; workspace reconciliation (Devin)

- Owner requested a read-only independent audit of the combined Batch 2
  (`71c2160`) and Batch 2.1 (`1bedca7`) changes. Audit executed against
  actual source and tests at HEAD `1bedca7`; test suite run independently
  (`go test -race -count=1 ./internal/...`, `bash scripts/test.sh` 6
  passed/2 skipped, build/vet/diff-check clean).
- Verdict: ACCEPT WITH CONDITIONS — no confirmed code defects. Conditions:
  tracker status reconciliation (done in this update) and two recorded
  observations: owner-side TTY verification still pending; UNKNOWN footnote
  less actionable in config-fallback mode (optional future UX polish, not
  a defect).
- Tracker updated: Batch 2.1 recorded as pushed at `1bedca7` and reviewed;
  audit verdict and observations recorded. Historical diary/audit entries
  preserved unchanged. Slice 4 and beta.8 remain open; no CHANGELOG entry;
  security finding untouched.

## 2026-11-10 — Slice 4 Batch 2.1 UX accuracy corrections (Devin)

- Owner reviewed pushed Batch 2 (`71c2160`) and approved two narrow
  corrections only: precise UNKNOWN/health-observation wording, and the
  `up` no-routes hint covering both static and live workflows.
- Correction 1: `routes add` success output, `routes add` help, `routes`
  help and the `printRoutes` UNKNOWN footnote now say a conclusive
  observation may come from proxied traffic or `routes --check`, and that
  not every proxied request produces a conclusive observation (client
  cancellations and certain post-connect failures are inconclusive per
  existing proxy semantics). No health implementation, probe, tracker,
  budget or timeout changes.
- Correction 2: `noRoutesHint()` in `internal/cli/up.go` now offers both
  workflows — static routes in `devtether.yaml` (requires a daemon restart)
  or an ephemeral live route on the running daemon via `devtether routes
  add <domain> <port>`. Startup behavior and empty-config tolerance
  unchanged.
- Tests: `TestRoutesAddCreatesLiveRoute` asserts the conclusive-observation
  wording and rejects "the first proxied request" phrasing;
  `TestPrintRoutesUnknownFootnote` pins "not every proxied request is
  conclusive"; new `TestRoutesHelpHealthWording` pins the help text;
  `TestNoRoutesHint` rewritten for both workflows and absence of the
  obsolete YAML-only restart instruction.
- Verification: focused CLI tests, `go test -race -count=1 ./internal/...`,
  `go build ./...`, `go vet ./...`, `bash scripts/test.sh` (6 passed, 2
  skipped), `git diff --check` — all clean. No commit/push per stop
  conditions.

## 2026-11-10 — Slice 4 Batch 2 CLI/proxy UX (Devin)

- Owner approved Batch 2 scope: proxy 404 guidance, `routes` health-status
  clarity, `routes add` feedback, add-side domain validation and duplicate
  error mapping, CLI help/exit-code accuracy. Health-probe behavior
  explicitly deferred; no IPC contract or status-code changes.
- `internal/proxy/handler.go`: 404 page no longer assumes YAML is the only
  route source; guidance now covers static (devtether.yaml, runtime removal
  returns on restart) and live (`devtether routes add`) routes.
- `internal/cli/routes.go`: `printRoutes` prints a one-line UNKNOWN
  footnote only when a route lacks a conclusive observation; `routes` Long
  help explains observational health (UNKNOWN ≠ OFFLINE, registration/DNS
  separate from backend health, live routes skip the startup check) and
  scopes exit codes to `--check`; `routes add` Long help notes the initial
  UNKNOWN state; `runRoutesAdd` validates the literal domain via
  `config.ValidateRouteDomain` before normalization/IPC (mirroring
  `routes remove`), normalizes before IPC, maps daemon 409 to a clear
  "already registered" error naming the domain, and its success output now
  states daemon-only scope, ephemerality, no YAML write, and the initial
  UNKNOWN health.
- Tests: new `TestRouteNotFoundPage` (proxy), `TestPrintRoutesUnknownFootnote`,
  `TestRoutesAddRejectsNonCanonicalDomain`, `TestRoutesAddAcceptsUppercaseHostname`;
  `TestRoutesAddCreatesLiveRoute` extended for the richer output and the
  mapped duplicate error.
- Verification: `go test -race -count=1 ./internal/...`, `go build ./...`,
  `go vet ./...`, `bash scripts/test.sh` (6 passed, 2 skipped), and
  `git diff --check` all clean. No commit/push per stop conditions.
- Out of scope (flagged, not changed): `up`'s `noRoutesHint` still says
  "Edit %s to add routes, then restart the daemon" (audit C7) — not part of
  the approved Batch 2 scope.

## 2026-11-10 — Slice 4 Batch 1 documentation consistency (Devin)

- Owner approved the Slice 4 read-only audit direction (verdict READY
  WITH CONDITIONS) and authorized Batch 1 only: documentation
  corrections, no code, no CHANGELOG entry, no release-status claims.
- Corrected stale "route changes require a restart" claims in `README.md`
  and `docs/PRD.md`; distinguished YAML edits (restart required) from
  runtime route mutation (no restart, no YAML write).
- `README.md`: added `routes add`/`routes remove`/`routes --check` to Core
  Commands and a new "Live routes" subsection (ephemeral vs static-removal
  semantics, `UNKNOWN` ≠ `OFFLINE` health note).
- `docs/PRD.md`: fixed the restart claim, added runtime-route clarification
  in §5, extended the current-commands list.
- `docs/architecture.md`: §5 router (static vs runtime mutation,
  incarnation), §6 IPC endpoint table (POST `/routes`, DELETE
  `/routes/{domain}?inc=N` with status codes; no YAML writes/hot reload),
  §7 CLI table (live-route operations), §9 health (incarnation scoping,
  no ticker, startup check covers static routes only, live routes start
  `unknown`, not every proxied request is conclusive).
- `docs/adr/005-yaml-config-schema.md`: reconciled 2026-11-10 — principle 4
  now distinguishes unsupported YAML live-reload/persistence from
  supported runtime-only route mutation; historical decision and rationale
  preserved (no new ADR; clarification follows the repo's Reconciled-date
  convention).
- Deferred per owner: CHANGELOG beta.8 entry, Batch 2 CLI/HTTP messaging,
  probe-on-add, GUI, release status. All changes uncommitted on
  `feature/devin`.

## 2026-11-10 — Slice 3 implemented, verified, published; closure pass (Devin)

- Owner authorized Slice 3 implementation against `0c955a4` (approved
  plan §3/§5/§6 as the contract). Implemented: exported
  `config.ValidateRouteDomain` (F1), daemon `POST /routes` (strict
  `json.Decoder.Token()` JSON — exact key set/casing, digits-only port
  with overflow-checked conversion, 8KB `MaxBytesReader` bound, nonce,
  server-side port range 1–65535) and `DELETE /routes/{domain}?inc=N`
  (canonical `[1-9][0-9]*` single-value grammar, RemoveRoute-first
  404/409 disambiguation, no unconditional path), additive
  `incarnation` on `RouteResponse`, client `AddRoute`/`RemoveRoute` with
  typed `APIError{StatusCode, Body}`, and CLI `routes add` /
  `routes remove [-y|--yes]` with type-specific warnings, TTY-gated
  confirmation via `cmd.InOrStdin()`, non-TTY fail-safe, and a 409
  re-confirm path that never silently retries.
- Published as `1dd37bb` ("feat(daemon): live route management over IPC
  with CLI subcommands", 8 files, +1550/−12) on owner instruction for
  external review. Verification: `go build`/`go vet` clean,
  `go test -race` all packages pass (new stress tests ×5), `bash
  scripts/test.sh` 6 passed / 2 skipped (golangci-lint + govulncheck not
  installed locally, pre-existing), and a real-socket smoke test
  covering add/duplicate/non-TTY refuse/`-y` remove of live+static /
  YAML byte-identical / restart semantics.
- Focused closure pass (uncommitted): `runRoutesRemove` now validates
  the literal argument with `config.ValidateRouteDomain` before
  `netutil.NormalizeHost` (regression tests reject `app.localhost:80`
  and `app.localhost.` without touching the engine); the incarnation
  number was removed from the `routes add` output (API field and
  conditional DELETE unchanged); stale `routes` Long help corrected
  (live routes are ephemeral; static removal is runtime-only).
- Pending human verification (TTY prompt): interactive y/n/empty/EOF
  accept/abort behavior — recorded in `audit_report.md` §1g. Slice 4
  (ADR-005, architecture.md, CHANGELOG, `noRoutesHint`) not started.

## 2026-11-10 — Slice 3 docs correction pass F1–F3 (Devin)

- Owner reviewed published docs commit `7ff7e67` against its parent and
  the actual source: Slice 3 design accepted, no architecture reopened;
  three documentation findings.
- F1: plan's DELETE step cited `config.ValidateRoute` but its signature
  is `ValidateRoute(domain string, port int) error` and DELETE has no
  port — resolved by owner-approved `config.ValidateRouteDomain(domain)`
  helper (Slice 3 file list gains `internal/config/config.go` +
  `internal/config/config_test.go`); no `ValidateRoute(domain, 1)`
  workaround.
- F2: POST `json.Number`→int conversion pinned — overflow-checked parse,
  400 on conversion failure or out-of-range port, never 500 for malformed
  client input; test matrix extended.
- F3: consolidated status map gains 500 for unexpected internal errors,
  distinct from 400/403/404/409/413.
- Documentation-only; no source/test/ADR changes; no commit/push.
  Implementation still awaits explicit owner approval.

## 2026-11-10 — Slice 3 pre-implementation audit accepted; design recorded (Devin)

- Read-only audit of the proposed Slice 3 (IPC + CLI) design against
  `feature/devin` @ `7c25ff5`: verdict READY WITH CONDITIONS, no confirmed
  defects (no Slice 3 code exists yet). Probe-verified ServeMux precedence,
  query parsing, and JSON decoding facts recorded in `audit_report.md` §1e.
- Owner accepted the audit and all seven conditions (C1–C7) plus
  clarifications, and decided: canonical `inc` grammar `[1-9][0-9]*` (400
  on zero/negative/empty/malformed/overflow/duplicate/leading-zero);
  strict POST JSON — exactly one object with exactly `domain`+`port`,
  exact casing, stdlib `json.Decoder.Token()` stream (no new dependency);
  CLI subcommands in `internal/cli/routes.go` (no `routes_mutate.go`).
- Documentation-only update (narrow owner-authorized exception to the
  AGENTS.md Native Tool Priority rule for this task — no native file
  editor exists in this Devin environment): `implementation_plan.md`
  §1/§5/§6/§7, `tracker.md`, `audit_report.md` §1e, this diary. No source,
  test, or ADR changes; no commit/push.
- Status: Slice 3 implementation NOT started — awaiting explicit owner
  approval. Slice 4 unchanged.

## 2026-11-07 — Slice 2 implemented, verified, published (Devin)

- Slice 2 (health incarnation integration) implemented per approved
  `implementation_plan.md` §7 and conditions C1–C5: `cur`/`hi` incarnation
  model in `internal/health` (`Register`/`Unregister`/`Observe`/
  `ObserveNow`, `Target.Incarnation`); proxy `ModifyResponse` target read and
  `ErrorHandler` target-read hoist via `targetCtxKey`; boot `Register` loop
  after `daemon.NewServer`, before binds/workers; `Incarnation` plumbed at
  both production `health.Target` construction sites (grep-verified: no
  third site); test fixtures registered across health/proxy/daemon/cli/stress.
- Verification: `go build ./...` + `go vet` clean; focused `go test -race`
  green (health/proxy/daemon/cli/dns/router/config); `bash scripts/test.sh`
  all checks passed (6 passed, 2 skipped — golangci-lint/govulncheck not
  installed locally, pre-existing). Independent verifier session
  `5cb39b240f3343939aca83d4d48f8c0e`: verdict **SOUND**, no confirmed
  defects, with four non-blocking notes.
- Published as `babaaf42` on `feature/devin` (fast-forward from `20ef459`).
- Independent review of `babaaf42` vs `20ef459` (fresh Devin read-only audit
  with clean-checkout verification, plus owner-commissioned external
  review): **no confirmed code defects**. Closure pass (this change,
  uncommitted): renamed `TestConcurrentRegisterUnregisterObserve` →
  `TestConcurrentUnregisterObserve` (it never raced `Register` calls) and
  added `TestConcurrentRegisterHighestIncarnationWins` +
  `TestHealthStaleIncarnationOfflineObservationRejected`; boot-registration
  integration-test gap assessed and rationale recorded in
  `audit_report.md` §1d; tracker/audit/diary status reconciled.
- Status: Slice 1 (`20ef459`) and Slice 2 (`babaaf42`) implemented, tested,
  independently verified, and pushed — pending owner acceptance. Slices 3–4
  NOT started; awaiting explicit owner approval.

## 2026-11-07 — Slice 1 corrective changes published (Devin)

- Owner reviewed `feature/devin` @ `20ef459` against `develop`, including the
  corrective diff: verdict **no confirmed code defects**.
- Publication: corrective commit `20ef459` pushed to `feature/devin`
  (fast-forward from `6540532`, no force-push); working tree clean after push.
- Status: Slice 1 (config + router) implemented, tested, independently
  verified, and pushed — pending owner acceptance. Slice 2 (health
  incarnations) NOT started; awaiting explicit owner approval.
- Documentation-only consistency update followed (tracker status, B8-2/B8-3
  findings status, this entry). No code, tests, or dependencies changed.

## 2026-11-01 — Slice 1 corrective review changes (Devin) — awaiting owner review

- Owner-commissioned corrective review of `6540532` (audit/change/Ponytail
  skills + full upstream/downstream trace): 2 confirmed findings fixed,
  1 ADR-007 question resolved without an ADR change.
- `internal/config/config.go`: `validateRoutes` rejects duplicate normalized
  route identities via `netutil.NormalizeHost` — error names both raw domains
  and the normalized identity; applies through `LoadConfig` (all callers:
  `up`, `routes`, `doctor`, `logs`); `ValidateRoute` stays literal/strict and
  the config acceptance set is unchanged.
- `internal/config/config_test.go`: case-variant duplicates (same and
  different ports) rejected via `LoadConfig`; exact-duplicate parser behavior
  pinned ("already defined"); new
  `TestValidateRoutesRejectsNormalizedDuplicates` matrix.
- `internal/router/router_test.go`:
  `TestEngine_StaleIncarnationCannotRemoveReplacement` — stale inc1 removal
  fails, inc2 replacement survives in `Resolve` + `GetAllRoutes`.
- Verification: `go build ./...` clean; focused config/router tests pass;
  `go test -race -count=1` green across config/router/cli/daemon/dns/proxy;
  `bash scripts/test.sh` all checks passed (govulncheck skipped as usual).
- Independent verification (session `a91220db08bb48d3848d975b3bd92fe8`,
  clean `6540532` checkout + diff): verdict **sound — no confirmed defects**;
  two low observations logged in `audit_report.md` §1c.
- No commit/push. Slice 2 (health incarnations) NOT started.

## 2026-11-01 — Slice 1 implemented (Devin) — awaiting owner review

- `internal/config/config.go`: extracted exported `ValidateRoute(domain, port)`;
  `validateRoutes` delegates with a `routes: %w` wrap — error text byte-identical.
- `internal/router/router.go`: `nextInc` counter; `ErrRouteExists`; atomic
  `AddRoute` → `(uint64, error)` (exists-check + insert under one write lock);
  `RemoveRoute(domain, expectedInc)` → `(uint64, bool)` — sole delete path,
  incarnation required, 0 rejected; `Incarnation` on `Target`/`RouteView`
  (copied in `Resolve` deep-copy and `GetAllRoutes`); `RouteLive` const.
- Call-site updates only where signatures forced them: `up.go` + 5 test files.
- New tests: router — unique/non-zero incarnations, duplicate rejection
  (incl. case-normalized), re-add gets higher incarnation, wrong/zero/missing
  incarnation removal rejected, 16-way concurrent create (exactly 1 success),
  16-way concurrent remove (exactly 1 ok), add/remove/lookup churn under
  `-race`; config — `TestValidateRoute` parity table vs `validateRoutes`.
- Verification: `go build ./...`, `go vet` clean; focused `go test -race` on
  router+config green; full `bash scripts/test.sh` green (all packages,
  race, lint, cross-compile, build; govulncheck skipped as usual).
- Observation (not a deviation): `TestEngine_Concurrency` now exercises
  duplicate rejection on repeat adds of `web.localhost` — still a valid race test.
- Independent verification (session `96ff0c8c1999428a9c8d56df58a760a0`,
  isolated checkout with the diff applied): verdict **sound — no confirmed
  defects**; race safety, atomicity, `errors.Is` wrapping, incarnation
  plumbing in both `Resolve` and `GetAllRoutes`, and test determinism all
  confirmed; build + focused race tests re-run green.
- No commit/push. Slice 2 (health incarnations) NOT started.

## 2026-11-01 — Slice 1 pre-mortem (Devin)

Brief pre-mortem before Slice 1 edits, verified against `develop` baseline:

- **S1-PM-1 (mechanical):** `AddRoute` gains a `(uint64, error)` return and
  `RemoveRoute` becomes `RemoveRoute(domain, expectedInc)` — ~16 call sites
  across 6 test files + `up.go` must be updated; the compiler catches every
  miss. No production `RemoveRoute` callers exist yet (IPC DELETE is slice 3).
- **S1-PM-2 (checked):** duplicate `AddRoute` now errors (`ErrRouteExists`).
  Verified no existing test or production path relies on silent overwrite —
  DNS/proxy/daemon tests each build a fresh engine; `up.go` iterates unique
  YAML map keys.
- **S1-PM-3:** `Incarnation` must be copied in BOTH `Resolve` (deep-copy
  path) and `GetAllRoutes` — a missed copy silently breaks slice-2 plumbing.
- **S1-PM-4:** `ValidateRoute` error text must remain byte-identical after
  the `routes: %w` wrap so existing `config_test.go` expectations pass.
- **Accepted:** the engine itself does not validate domain/port (that stays
  at the config/IPC layer per the plan) — preserves existing `AddRoute`
  behavior for tests using arbitrary ports.
- **Slice-1 scope guard:** no health tracker, IPC, CLI, or docs-code changes.

## 2026-11-01 — Final consistency pass: confirmation-for-all + required-incarnation delete (Devin)

- Owner refinements: confirmation required for EVERY `routes remove` (static
  and live), warning tailored to type; D15 tightened — `?inc=` is mandatory
  (missing → 400), no unconditional DELETE path exists anywhere.
- Source-of-truth language sharpened: `devtether.yaml` authoritative for
  persistent config; daemon router holds runtime state; no write-back.
- All five artifacts reconciled; consistency audit clean. Workspace ready
  for Slice 1 — awaiting owner approval.

## 2026-11-01 — Owner finalized remove semantics (Devin)

- Owner ruling D14 (supersedes D13): `routes remove` applies to static AND
  live routes, runtime-only, never writes `devtether.yaml`. Confirmation is required for EVERY remove (warning tailored to type)
  (static: YAML unchanged, returns after restart; live: ephemeral, must be
  re-added); `-y`/`--yes` bypasses; no `--force`; non-TTY without `-y`
  fails safe.
- New race in the confirmation window closed by D15: `GET /routes` exposes
  an opaque `incarnation` (single justified D12 exception) so the CLI can
  issue `DELETE /routes/{domain}?inc=N` — mismatch → 409, concurrent
  replacement survives.
- `discussion_space.md` gained a persistent-vs-ephemeral section (semantics
  table, five confusing cases, trade-offs/rationale). Plan, tracker, audit
  report reconciled; post-design consistency audit clean.
- Awaiting owner approval for Slice 1.

## 2026-11-01 — Pre-mortem recorded (Devin)

- Independent pre-mortem completed by isolated session
  `devin-642d54ff3e2b40a18d84e21aa6fcb2bb`. Verdict: **sound to implement** —
  tombstone model held under every constructed interleaving.
- Recorded in `audit_report.md` §1: PM-1 (ADR-005 + `routes` Long doc updates
  mandatory), PM-2 (`Incarnation` plumbing at both `routeTargets` +
  `startupTargets`), PM-3 (static-DELETE gap → proposed D13), PM-4/5/6
  accepted risks, plus the verified-clean list.
- `implementation_plan.md` §7 now defines 4 slices: config+router → health
  incarnations → IPC+CLI → mandatory docs. Slice 1 awaits owner approval.
- ~~Open decision D13 (DELETE on static routes → proposed 409) needs owner
  sign-off before slice 3.~~ Resolved by owner ruling D14 (2026-11-01,
  above).

## 2026-11-01 — beta.7 closeout + beta.8 workspace creation (Devin)

- Owner confirmed completion of beta.7 Phase 4 Polish manual verification.
- beta.7 tracker: Phase 4 Polish task closed, release `Status: Complete`,
  closeout note recorded with verification date.
- `docs/workspace/README.md` §2: Current → `v2.0.0-beta.8`, Previous →
  `v2.0.0-beta.7`, Next → TBD.
- Created `docs/workspace/v2.0.0-beta.8/` per workspace anatomy §4:
  `tracker.md` + `artifacts/{implementation_plan,discussion_space,audit_report,agent_diary}.md`.
- Plan provenance: five owner-reviewed revisions of the live-route design
  (external working doc) migrated into `implementation_plan.md` and
  `discussion_space.md`. Design baseline `develop` @ `6fac500`; `develop` is
  `main` + `2b6a75f` (proxy test strengthening, PR #14) + `6fac500` (on-demand
  route health, PR #15) — both prerequisites of this feature.
- Repo-hygiene finding recorded: `scripts/test.sh` committed mode 100644;
  `make test` cannot exec it; `bash scripts/test.sh` locally.
- Next: independent pre-mortem of the design → first implementation slice
  proposal → owner approval gate before any production code.
- No commits, pushes, PRs, or release-completion claims yet.

## 2026-11-10 — Slice 0 runtime isolation authorized + pre-mortem (Devin)

- Owner authorized Slice 0 (runtime-directory isolation + secure resolution
  only) after three read-only architecture reviews, with one mandatory
  correction: Linux returns `ENOTDIR` (not `ELOOP`) for
  `O_DIRECTORY|O_NOFOLLOW` on a symlink-to-dir; walker must handle both via
  `Lstat`.
- Recorded scope + pre-mortem in `audit_report.md` §1n (PM-A..PM-E).
- No log migration / `settings.log_path` change / state-dir work in this
  slice; finding stays open; beta.8 stays open. No commit/push/PR.

## 2026-11-11 — Slice 0 implemented + verified, awaiting independent audit (Devin)

- Implemented the approved secure runtime-directory resolver
  (`internal/daemon/securepath.go`) and wired it through `lifecycle.go`,
  `daemon.go`, `client.go`, and `doctor.go`; `SocketPath`/`LockPath`/`PIDPath`/
  `noncePath` are now error-returning so no client can dial an unvalidated
  path.
- Implementation surfaced two design corrections, both recorded in
  `audit_report.md` §1o: (1) fallback to the temp runtime dir happens only on
  an invalid XDG *base* (`errInvalidRuntimeBase`), never on an absent/unsafe
  leaf; (2) uid-0 root-owned dirs classify as trusted-system, so XDG/temp
  ownership is checked from the stat directly.
- Verification: race tests, build, vet, scripts/test.sh, golangci-lint (0
  issues), linux+darwin cross-compile all pass; end-to-end CLI checks
  confirmed not-running semantics, unsafe-path errors staying distinct, and
  the `sudo -E` per-UID isolation invariant (root used `/tmp/devtether-0`,
  user XDG untouched).
- macOS runtime behavior remains unverified (cross-compile only). Root-gated
  coverage at that point was the system-alias test only; actual cross-UID
  leaf ownership had synthetic-UID policy tests plus manual `sudo -E` E2E, no
  committed real-ownership test (corrected in §1p).
- Changes are UNCOMMITTED on `feature/devin` @ `71e9dec` (8 modified + 2 new
  files). Stopping for independent read-only audit; no commit/push/PR; finding
  unresolved; beta.8 open.

## 2026-11-11 — Slice 0 independent audit: ACCEPT WITH CONDITIONS + corrections (Devin)

- Independent read-only audit of the Slice 0 working-tree diff: no confirmed
  production defect; verdict ACCEPT WITH CONDITIONS. Conditions: real
  foreign-ownership test, client no-dial test, doc correction, optional ELOOP
  coverage. Recorded in `audit_report.md` §1p.
- Implemented (tests/docs only, no production change):
  - `TestForeignOwnedLeafRejectedReal` — root-gated, `chown`s the leaf to a
    genuinely different UID and asserts the production resolver rejects it
    with no usable path. Executed as real root under `sudo`: PASS; skips
    cleanly unprivileged.
  - `TestSocketClientAbsentLeafNoDial` (`client_test.go`) — absent leaf makes
    `DialContext` return `ErrNoRuntimeDir`/`os.ErrNotExist` with a nil
    connection; the sentinel proves no dial occurred. PASS.
  - `TestSymlinkToFileLeafRejected` — an errno probe showed Linux returns
    ENOTDIR (never ELOOP) for `O_DIRECTORY|O_NOFOLLOW` on any symlink leaf, so
    this covers the symlink/non-directory disambiguation on the Linux path;
    ELOOP is POSIX/BSD-only and remains unverified until macOS runtime
    testing. Not claimed as ELOOP coverage.
  - Corrected the §1o/diary wording that overstated root-gated coverage.
- Verification: gofmt/vet clean; `go test -race -count=1 ./internal/...` all
  ok unprivileged; `go build ./...` clean; `bash scripts/test.sh` 6 passed /
  2 skipped; golangci-lint 0 issues. Root (`sudo -n`, `-race` binary):
  `TestForeignOwnedLeafRejectedReal` and `TestRootOwnedSystemAlias` PASS, all
  other securepath/client tests PASS. Running the whole daemon package as uid
  0 makes the two synthetic-UID policy tests fail (self/foreign UIDs coincide
  for root) — an unsupported test mode, not a defect; they pass unprivileged.
- Changes remain UNCOMMITTED on `feature/devin` @ `71e9dec`. Stopping for a
  further independent read-only audit of the corrections; not self-accepted.
  Finding unresolved; beta.8 open.

## 2026-11-11 — Complete-branch integration audit + record reconciliation (Devin)

- Branch state: `feature/devin` pushed @ `c716f03`
  (`c716f033aab656f9475b22022b58dded0828c835`), 6 ahead / 0 behind `develop`
  @ `f897117`. Commits: `bcb20c3` log safe-open, `d99cfff` docs, `71e9dec`
  ownership UX, `1e5f152` Slice 0, `73a14d6` workspace sync + test.sh exec
  bit, `c716f03` Go 1.27.4 (GO-2026-6859). Working tree clean.
- Independent read-only audit of the COMPLETE pushed branch (all 6 commits),
  executed in detached worktree `/home/ubuntu/devtether-audit` @ `c716f03`:
  verdict **ACCEPT WITH CONDITIONS**. No confirmed defects, no credible
  remaining attack path, no blocking verification gaps. Recorded as new
  `audit_report.md` §1q.
- Verification executed: `make test` 8 passed / 0 skipped; `go test -race
  -count=1 ./...` all ok; golangci-lint 0 issues; govulncheck clean;
  build/vet clean; linux+amd64/arm64, darwin amd64/arm64 cross-builds PASS;
  root-gated tests under `sudo -n` PASS (`TestForeignOwnedLeafRejectedReal`,
  `TestRootOwnedSystemAlias`); built-binary E2E PASS (symlink rejection,
  absent-leaf semantics, `0777` leaf rejection). No CI exists for this branch
  (`ci.yml` triggers only on `main`/`develop`).
- The four audit conditions were documentation-only and were corrected in the
  same working tree (uncommitted): B8-1 marked resolved in §2, §1q added and
  tracker re-attributed, tracker HEAD/counts refreshed to `c716f03` / 6
  commits / 22 logfile tests, this diary entry appended, ponytail skill Go
  baseline corrected to 1.27.4.
- macOS runtime verification remains outstanding (cross-compile only).
  Owner acceptance and owner-signed squash integration pending. Finding
  unresolved; beta.8 open.

## 2026-11-28 — Development resumption: baseline verification + workspace reconciliation (Devin)

- Resumption session scope: establish an accurate baseline, reconcile stale
  workspace records, inventory remaining beta.8 work. Boundaries: no
  production/test code, no commits/pushes/PRs, no release closeout.
- Baseline verified: local checkout on `feature/devin`, clean tree;
  `origin/develop` = `origin/feature/devin` = `be6d5b6` (owner-authored,
  GPG-signed; GitHub reports the signature valid). CI + CodeQL green on
  `be6d5b6` itself (runs of 2026-11-12), including the `macos-latest`
  matrix — the first actual macOS runtime evidence for the security work
  (standard suite only; root-gated tests skip unprivileged). Superseded
  integration commits `0d9b145`/`9e1e86f` and the six unsigned slice commits
  are unreachable in current history — provenance only.
- Security checklist re-confirmed against source: logfile safe-open shared
  by all three call sites, UID-mismatch diagnostics, securepath per-UID
  isolation + root-owned aliases, client absent-leaf no-dial test, portable
  `Stat_t` fixtures, `go 1.27.4`, `x/sys` direct dependency, `test.sh`
  mode 100755, configured DNS bind diagnostics in `doctor`.
- Reconciliation edits (workspace docs only): tracker security-task status
  (was "awaiting owner acceptance" with HEAD `c716f03` + 6 unsigned commits
  — now integrated as `be6d5b6`, task checked), Baseline & Provenance
  rewritten to current facts, test.sh task reference corrected, D-1
  socket-loss issue added to Scope Discoveries; audit_report gained a §1q
  follow-up note and new §1r (§1q verdict preserved unchanged); this entry.
- Remaining-work findings: live-route UNKNOWN-until-traffic confirmed
  intentional under the on-demand health model (probe-on-add remains
  owner-deferred); proxy 404/502 guidance verified accurate for static AND
  live routes; CLI UX consistent except the known config-fallback
  UNKNOWN-footnote polish (§1k observation 3, optional); D-1 confirmed
  still applicable — `Server.Listen` binds once, nothing re-creates the
  socket, `CleanStaleSocket`'s PID guard correctly refuses cleanup while
  the daemon lives, `down` needs IPC — recovery is a manual kill;
  CHANGELOG beta.8 entry + abnormal-case QA still open.
- Verification: `make test` 6 passed / 2 skipped (golangci-lint +
  govulncheck not installed locally — environmental; both green in CI);
  `git diff --check` clean.
- Process note: one file edit (moving §1r ahead of §2 in audit_report.md)
  was executed with a shell heredoc instead of a native file-editing tool,
  deviating from the AGENTS.md Native Tool Priority rule; result verified
  by re-reading the file. All other edits used native tools.
- Beta.8 remains open. Report + diff delivered for owner review; no commit.

## 2026-11-28 — Live-route initial health probe + config-fallback guidance (Devin)

- Owner batch brief received with the session handoff: implement probe-on-add
  (resolving the deferred question) and fix the §1k observation-3 UNKNOWN
  footnote in config-fallback mode. Boundaries: `feature/devin`, no commits/
  pushes/PRs, security remediation and D-1 untouched, beta.8 stays open.
- Session setup: fresh VM had lost the uncommitted reconciliation edits;
  re-applied `beta8-workspace-reconciliation.diff` (the attachment — its
  only surviving copy) byte-exactly with `git apply` after verifying
  HEAD == `be6d5b6` == origin/develop == origin/feature/devin and a clean
  tree. `git apply` is the canonical patch tool, but noting it here for
  transparency since it is not a native file-editing tool. Batch edits
  themselves all used native editing tools.
- Pre-mortem recorded in audit_report §1s before any code edit. Key design:
  synchronous bounded probe inside `handleRouteCreate`, strictly after
  AddRoute+Register; generation allocated at probe start (checkAll
  discipline); conclusive-only recording; response reflects the observation.
  No goroutine/scheduler — the 200 ms probe bound fits the 5 s IPC client
  budget with wide margin.
- Test seam: nil-defaulted `probe` field on `daemon.Server`, mirroring
  checkAll's injectable probe; required for the channel-gated delayed-
  observation regression tests (no sleeps). Production construction
  unaffected.
- Two test-authoring mistakes caught by the suite, both mine: snapshot
  results are domain-sorted (fixed a backwards index assumption in
  TestPostRoutesProbesOnlyNewRoute by keying a map), and a pinned help-text
  phrase must not wrap across lines in `routes` Long.
- Pre-existing gofmt drift in `internal/cli/status.go` and
  `internal/dns/server.go` confirmed present verbatim at `be6d5b6`; left
  untouched — outside batch scope. Worth a hygiene look at some point.
- Verification: installed golangci-lint v2.15.0 (CI pin, via `go install` —
  the install script's tarball failed sha256 verification once) and
  govulncheck, per the standing preference not to skip them locally; lint
  0 issues, vulncheck clean, final `make test` 8 passed / 0 skipped; vet/
  gofmt/diff-check clean; race-enabled package tests green. Full evidence
  in audit_report §1s.
- Workspace artifacts updated: tracker gained the batch task (unchecked,
  awaiting owner review), audit_report §1s, this entry. Reconciliation
  edits (tracker status rewrite, §1q follow-up + §1r, the 2026-11-28 diary
  entry above) remain distinguishable as a group: they are exactly the
  contents of the reconciliation diff attachment.
- Nothing committed. Beta.8 remains open.

## 2026-11-28 — Pre-push review correction + authorized commit/push (Devin)

- Owner pre-push review brief accepted the probe-on-add approach and
  authorized commit/push after a focused review. Working tree verified
  intact and byte-identical to the backup combined diff; HEAD =
  origin/develop = origin/feature/devin = be6d5b6.
- Focused review of the 201 response found three confirmed defects, all in
  response semantics (the tracker ordering itself was sound): an
  inconclusive probe reported `lastChecked` despite nothing being recorded
  (production-reachable: a dialer timeout satisfies
  `errors.Is(err, context.DeadlineExceeded)`, so `health.Probe` classifies
  a blackholed backend as inconclusive — pre-existing semantics, verified
  empirically, left unchanged); a superseded probe result was reported as
  current health; a rejected probe result was reported for a removed or
  replaced incarnation.
- Correction (minimal, no new synchronization): `Tracker` gains the
  incarnation-scoped `ObservationFor` read; the 201 response now reads back
  the tracker's current observation for the created incarnation — the same
  source of truth as `GET /routes` — so rejected, superseded, and
  inconclusive outcomes report `unknown` (or the newer recorded observation)
  with `lastChecked` exactly matching a listing. CLI add output reworded
  "Initial health probe:" → "Initial health:" to match. Probe timing,
  generation/incarnation ordering, locks, IPC schema, and CLI contracts
  unchanged. Tests extended: inconclusive pins empty `lastChecked`;
  replacement pins first 201 `unknown` + replacement 201 `online`; the
  generation test pins the 201 reporting the superseding observation; new
  table-driven `TestObservationFor`.
- Verification re-run after the correction: gofmt clean on all changed
  files (pre-existing drift in status.go/server.go untouched), `go vet
  ./...` clean, `go test -race ./internal/...` all ok, `make test`
  8 passed / 0 skipped (golangci-lint v2.15.0 + govulncheck present),
  `git diff --check` clean.
- Commits (owner-authorized, normal push, no force-push):
  1. `docs(workspace): reconcile beta.8 development baseline` —
     staged diff verified byte-identical to the owner's reconciliation
     attachment before committing.
  2. `fix(routes): initialize live route health on creation` (this commit)
     — probe-on-add, config-fallback UNKNOWN guidance, the pre-push review
     correction, regression tests, README/architecture updates, and the
     workspace records for both.
- Pushed to `origin/feature/devin` under owner authorization; remote state
  verified post-push. Beta.8 remains open; owner local-run verification
  outstanding.

## 2026-11-29 — Owner verification of probe-on-add batch (Devin)

- Owner reported local verification passed: live-route health
  initialization, duplicate rejection, removal and re-addition, health
  transitions, configuration-fallback guidance, and ephemeral route
  behavior all work as expected; local `make test` passed all checks.
  Owner accepts the current implementation.
- Recorded in tracker (batch task Status + new Manual verification line)
  and audit_report §1s Status. Beta.8 remains open; integration decision
  pending (task stays unchecked until the owner-signed merge into
  `develop`, per the acceptance convention). These workspace record
  updates are left uncommitted per owner instruction ("Do not commit,
  push, or merge yet").

## 2026-12-01 — Final beta.8 release preparation (Devin)

- Owner supplied the full release-preparation brief, approved the revised
  plan with safeguards, and authorized one `chore(release): prepare
  v2.0.0-beta.8` commit pushed to `feature/devin` after verification.
  Boundaries remain: no main/develop changes, no PR, no tag, no release,
  no publication, no force-push, and no claims of owner/publication gates.
- Baseline re-verified before edits: `HEAD` = `origin/develop` =
  `origin/feature/devin` = `0e15e5d`; `origin/main` = `ff7d6be`; no
  `v2.0.0-beta.8` tag existed. The published beta.7 tag differs from `main`
  only in docs/templates/script mode/comments, not Go source or modules.
- Prepared `CHANGELOG.md` entry `## [v2.0.0-beta.8] — 2026-12-01` and
  synchronized README, architecture, ADR-001, workspace README, beta.8
  tracker, implementation plan, discussion space, and audit report.
  Historical records were preserved; pending owner gates are explicit.
- Verification: `git diff --check`, `gofmt -l .`, `go mod verify`, and
  `go vet ./...` clean; `PATH=/tmp/devtether-qa-bin:$PATH make test` =
  8 passed / 0 skipped with golangci-lint v2.15.0 and govulncheck v1.7.0.
  Functional QA against a locally built binary passed 24/0 in isolated
  runtime/config/log dirs (routes/health/status/doctor/proxy forwarding/
  invalid DNS and log paths/restart persistence). Details are in
  audit_report "Release-preparation QA and compliance audit (2026-12-01)".
- Confirmed release-readiness blocker for owner disposition: the mandated
  table-driven CLI stderr regression test is absent. It was not waived or
  implemented in this documentation/workspace preparation. Installer and
  release-pipeline review found beta.7 is a non-prerelease `/releases/latest`;
  beta.8 publication/artifact verification remains owner-controlled.
- Session metadata reports selected Devin mode `swe-2-flash-max` (picker
  selection, not runtime confirmation). Independent release-readiness review
  `1895b74ea65e47f3b5c9be438f2b3500` returned BLOCKED for tag/release/publication
  because the mandated CLI stderr regression test remains absent; it confirmed
  this preparation diff is truthful, reproduced functional QA 24 PASS / 0 FAIL,
  and found no fabricated owner/publication/CI/artifact claims. One non-blocking
  workspace wording issue was corrected. This record is part of the single
  release-preparation commit; tag/release/publication remains owner-controlled
  and blocked pending CLI stderr test disposition or formal waiver.
