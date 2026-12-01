# Release v2.0.0-beta.8
**Status:** Release-prepared — CLI stderr regression blocker resolved; agent QA and independent review complete; owner verification, signed integration, and publication remain
**Target:** 2026-12-01

## Active Tasks
<!-- Valid Categories: [Bug Fix], [Feature], [Chore], [Security], [Docs] -->

> **Attribution note:** owner clarification 2026-11-30: beta.8 Devin work was predominantly SWE-2, with SWE-2 Flash used for some tasks and Fable limited to one task. Session metadata for the 2026-11-30 reconciliation/runtime-diagnostics session reported selected Devin mode `swe-2-flash-max`; it is recorded as `SWE-2 Flash Max` (picker selection, runtime model not independently confirmed). Specific model labels are preserved only where recorded; other entries that show `via Devin` or `model not recorded` lack a reliable per-task model identifier, and no historical model is retroactively invented. Human owner verification and integration approval remain the acceptance gates.

### Primary release objectives

- [x] **[Feature] On-demand and passive route health diagnostics**
  *Assignee:* `@ivin-titus (via Devin: model not recorded)`
  *Priority:* High
  *Status:* **Integrated into `develop` at `6fac500` (`feat(health): add on-demand route diagnostics`).** Evidence: `audit_report.md` §1r baseline reconciliation and current `origin/develop` ancestry.
  *Description:* Route health is observational metadata fed by startup verification, proxy observations, and on-demand `routes --check` / `POST /routes/check`; unchecked routes report `unknown`. No periodic polling.

- [x] **[Feature] Live runtime route management**
  *Assignee:* `@ivin-titus (via Devin: SWE-2)`
  *Priority:* High
  *Status:* **Integrated into `develop` via owner-signed squash commit `f897117`; owner-verified normal flows on Zorin OS 18 (2026-11-11). Abnormal-case QA is part of the release-preparation verification batch; owner final acceptance/publication remains pending.** Slice SHAs are historical provenance, not reachable commits.
  *Delivered:* `f897117` on `develop`.
  *Manual verification:* normal interactive flows passed, including remove-confirmation and `-y`; abnormal-case coverage is recorded in the 2026-12-01 release-preparation QA audit, with owner final acceptance/publication pending.
  *Description:* `POST /routes` and `DELETE /routes/{domain}?inc=N` on the flat IPC surface behind the nonce; `routes add`/`routes remove` are runtime-only, never write `devtether.yaml`, and deletion is incarnation-required. Full design in `implementation_plan.md` §1–§7; decisions in `discussion_space.md` D1–D15; audit evidence in `audit_report.md` §1–§1k.

- [x] **[Chore] Health initialization, CLI UX and regression-test strengthening (improvement)**
  *Assignee:* `@ivin-titus (via Devin: model not recorded)`
  *Priority:* Medium
  *Status:* **Integrated into `develop` at `a063319` (`fix(routes): initialize live route health on creation`).** Owner verification and local `make test` are recorded in `audit_report.md` §1s and the commit message.
  *Manual verification:* **Passed 2026-11-29 (owner, local run)** for live-route health initialization, duplicate rejection, removal/re-addition, health transitions, config-fallback guidance, and ephemeral behavior; local `make test` passed.
  *Description:* Successful live-route additions run one bounded synchronous backend probe so initial health is real immediately; inconclusive probes preserve `unknown`. Config-fallback UNKNOWN guidance and CLI/docs wording were corrected. Evidence: `artifacts/audit_report.md` §1s and `artifacts/agent_diary.md` (2026-11-29 owner verification); this small batch has no separate implementation-plan section.

- [x] **[Chore] Runtime listener visibility and daemon-aware diagnostics (improvement)**
  *Assignee:* `@ivin-titus (via Devin: SWE-2 Flash Max)`
  *Priority:* Medium
  *Status:* **Integrated into `develop` at `225b2d9` (`feat(cli): expose runtime listeners and improve daemon diagnostics`).** Owner verification and local `make test` are recorded in `audit_report.md` §1t–§1x and the commit message.
  *Manual verification:* **Passed 2026-11-30 (owner, local run) for the `fix(cli): clarify doctor diagnostics output` commit:** running/stopped diagnostics, privileged and unprivileged configurations, representative DNS route messaging, configuration mismatch warnings, runtime listener visibility, and diagnostic exit behavior worked as expected; local `make test` passed all 8 checks with zero skips. Evidence: `audit_report.md` §1t–§1x.
  *Description:* `/status` reports immutable bind-derived listener metadata, configured proxy port, fallback reason, and absolute config path; `status` renders them; `doctor` uses running-daemon IPC metadata/routes, proves embedded DNS with a direct bounded `miekg/dns` A-record query, reports system resolver resolution separately, and keeps stopped-daemon checks truthful. No D-1 recovery, no fallback behavior change.

- [x] **[Security] Daemon filesystem and detached log hardening**
  *Assignee:* `@ivin-titus (via Devin: Fable 5.2 + SWE-2 Flash)`
  *Priority:* High
  *Status:* **Integrated into `develop` via owner-signed consolidated commit `be6d5b6` (2026-11-12); CI and CodeQL green on that commit. Per the acceptance convention (`docs/workspace/README.md` §2), the owner-signed integration is the acceptance gate and it has passed.** Unsigned slice SHAs are unreachable historical provenance only.
  *Description:* Detached daemon log safe-open plus runtime-directory isolation and secure resolution; shared by daemon writes, startup-error reads, and `devtether logs`. Evidence: `audit_report.md` §1l–§1r.

- [x] **[Bug Fix] DNS loopback enforcement and invalid proxy-target prevention (security)**
  *Assignee:* `@ivin-titus (via Devin: model not recorded)`
  *Priority:* High
  *Status:* **Integrated into `develop` via owner-signed consolidated commit `8cd3a63` (`fix(security): enforce DNS bindings and prevent proxy self-targets`).** Owner acceptance QA: 27 PASS / 0 FAIL / 0 SKIP; previous agent-side `make test`: 8 passed, 0 skipped; Linux runtime verification completed. Original owner-tested implementation `2fd0ca2` is historical provenance: unsigned, with the same tree and patch as `8cd3a63` against common parent `c5f8a24`; GitHub reports the `8cd3a63` signature valid and CI 5 passed / 0 failed. Evidence: `audit_report.md` §1ac.
  *Description:* Validate DNS listener binding as literal IPv4 loopback `127.0.0.1:<port>` with numeric port 1–65535, reject static/live backends that target the configured or actually bound proxy listener, and keep stopped-daemon doctor preflight truthful. No DNS answer/resolution change.

- [x] **[Bug Fix] Reverse proxy forwarded headers and logging correctness**
  *Assignee:* `@ivin-titus (via Devin: model not recorded)`
  *Priority:* Medium
  *Status:* **Integrated into `develop` at `f05b76e` (`fix(proxy): preserve forwarded authority and correct logging`); supporting UX refinement `7274f70` and documentation/source-comment reconciliation `0e15e5d` are also integrated. Owner-confirmed signed integration and CI are recorded for the beta.8 integration set; release-facing docs now describe beta.8 as the 2026-12-01 release.**
  *Description:* Correct reverse-proxy forwarded-header handling and logging accuracy. Evidence: `audit_report.md` §1ad–§1ae and the 2026-12-01 release-preparation audit.

### Supporting tasks

- [x] **[Docs] Workspace reconciliation, documentation consistency and AI attribution**
  *Assignee:* `@ivin-titus (via Devin: SWE-2 Flash Max)`
  *Priority:* Medium
  *Status:* **Integrated into `develop` at `8afbf75` (`docs(workspace): reconcile beta.8 release workspace`).** Objective 7 and release-preparation reconciliation are integrated; owner publication/closeout gates remain.
  *Description:* Reconciled this tracker and the beta.8 artifacts to the seven-objective release scope, recorded the latest owner verification, corrected AI-attribution gaps without inventing history, organized plan/discussion/audit/diary, and performed a lightweight permanent-docs consistency check.

- [x] **[Chore] Dependency maintenance: Dependabot Go modules and Actions targeting**
  *Assignee:* `@ivin-titus (via Devin: SWE-2 Flash Max)`
  *Priority:* Medium
  *Status:* **Integrated into `develop` at `c5f8a24` (`chore(deps): update Go modules and Dependabot target`).** Automated verification is recorded in `audit_report.md` §1y; Dependabot PRs #17/#18 remain open and untouched.
  *Description:* Applied the compatible Dependabot Go updates together — `golang.org/x/sync` v0.24.0 → v0.25.0, `golang.org/x/term` v0.47.0 → v0.48.0, and required direct `golang.org/x/sys` v0.49.0 → v0.50.0 — and set gomod/github-actions Dependabot updates to target `develop`. Evidence: `artifacts/audit_report.md` §1y.

- [ ] **[Chore] Final pre-release QA**
  *Assignee:* `@ivin-titus (via Devin: SWE-2 Flash Max)`
  *Priority:* High
  *Status:* **Agent-side blocker-resolution QA completed 2026-12-01:** added the mandated table-driven CLI stderr subprocess regression test (`cmd/devtether/main_test.go`) through the real binary entry point; focused tests and sensitivity pass; `make test` 8 passed / 0 skipped with CI-pinned golangci-lint v2.15.0 and govulncheck v1.7.0; functional QA rerun 24 PASS / 0 FAIL. Evidence in `audit_report.md` "CLI stderr blocker resolution verification (2026-12-01)". Independent review `ea0ea58162124aa897ab5aa09f95708c` returned APPROVE after correction; owner local-run verification, signed integration, and publication gates remain pending.
  *Description:* Final QA gate for beta.8. Agent-side automated and functional evidence is recorded; owner acceptance/publication verification remains outstanding.

- [ ] **[Docs] Beta.8 CHANGELOG entry and release closeout**
  *Assignee:* TBD
  *Priority:* Medium
  *Status:* **Prepared in the release-preparation change dated 2026-12-01; release closeout/publication remains owner-controlled.**
  *Description:* Final release-history entry is prepared; workspace closeout and publication remain owner-controlled.

## Scope Discoveries (Deferred / Backlog)
*(If an audit or idea creates new problems mid-sprint, log it here. Do NOT derail the current release.)*
- [ ] **[Feature] IPC REST API Refactor** *(carried from beta.7)* — `/api/*` prefix migration remains deferred; live routes ship on the existing flat endpoints. The live-route endpoints cover the dynamic-routing portion of this idea.
- [ ] **[Feature] Stateless Web GUI** *(carried from beta.7)* — blocked by IPC REST API Refactor.
- [ ] **[Feature] Webhook Traffic Inspection** *(carried from beta.7)*
- [x] **[Chore] Expire the `internal/daemon` Test Exemption** *(carried from beta.7; resolved 2026-12-01)* — no `internal/daemon` test exemption remains in current `docs/engineering-standards.md`; the beta.7 deferral is obsolete.
- [ ] **[Feature] Non-TTY CLI Overrides & Automation Flags** *(carried from beta.7)*
- [ ] **[Bug] Daemon IPC socket-loss recovery (D-1)** *(confirmed still applicable 2026-11-28)* — deleting the IPC socket while the daemon runs leaves it alive but unreachable: the daemon binds the socket once in `Server.Listen` (`internal/daemon/daemon.go`) and never re-creates it; clients resolving `SocketPath()` then find no file and report "not running". `CleanStaleSocket`'s PID guard correctly refuses cleanup while the daemon lives, and `down` itself requires IPC — recovery is a manual process kill. Previously identified as non-blocking for the security integration; deferred pending owner prioritization. No recovery mechanism implemented or approved.

## Baseline & Provenance
- Release-preparation baseline verified 2026-12-01 before edits: `origin/main` = `ff7d6be5239297ef957f4bd7722b4187f33319e9`; `origin/develop` = `origin/feature/devin` = `0e15e5d296c48f4de8b1dfc65d91b497e2ee4cb8`; `main` is an ancestor of `develop`; no `v2.0.0-beta.8` tag existed at audit time. Published beta.7 tag `v2.0.0-beta.7` = `b7b3bf993628393dc49a694192d783741d0a97f9`; its tree differs from `main` only in docs/templates/script mode/comments, not Go source or module files.
- Integrated beta.8 commits now reachable from both `origin/develop` and `origin/feature/devin`: `2b6a75f`, `6fac500`, `f897117`, `be6d5b6`, `a063319`, `225b2d9`, `8afbf75`, `c5f8a24`, `8cd3a63`, `f05b76e` (proxy forwarded authority/logging), `7274f70` (CLI/UX refinement), and `0e15e5d` (docs/source-comment reconciliation). Earlier slice SHAs, including owner-tested `2fd0ca2`, remain historical provenance where superseded or unreferenced.
- Pre-reconciliation baseline: `origin/develop` = `be6d5b68b1704ba56e88643925094b9748c9a89f` (`be6d5b6`, owner-signed security integration). Pre-reconciliation `origin/feature/devin` = `feature/devin` at the `fix(cli): clarify doctor diagnostics output` commit, the verified baseline tip; it is not the current HEAD after the beta.8 workspace reconciliation docs commit. Before that docs commit, `feature/devin` was five commits ahead of `origin/develop`: `docs(workspace): reconcile beta.8 development baseline` (baseline docs), `fix(routes): initialize live route health on creation` (probe-on-add), `docs(workspace): record owner verification of probe-on-add batch` (owner-verification docs), the runtime-diagnostics commit, and `fix(cli): clarify doctor diagnostics output` (doctor UX polish).
- `be6d5b6` consolidates the six unsigned `feature/devin` commits (`bcb20c3`, `d99cfff`, `71e9dec`, `1e5f152`, `73a14d6`, `c716f03`) and supersedes earlier integration commits `0d9b145`/`9e1e86f`; those SHAs are unreachable in current history and retained as provenance only.
- `origin/main` is an ancestor of `origin/develop`; `develop` = `main` + owner-signed commits including `2b6a75f` (proxy tests/deps, PR #14), `6fac500` (on-demand route health, PR #15), `f897117` (live route management squash), `be6d5b6` (filesystem security hardening), and `8cd3a63` (DNS binding/proxy-target prevention).
- Branch flow: `feature/devin` → PR into `develop`; owner squash-merges; never merge. Owner-signed merge into `develop` plus owner local-run verification is the acceptance gate.

## Canonical references
- [Architecture](../../architecture.md) · [ADR index](../../adr/README.md) · [Engineering standards](../../engineering-standards.md) — current technical truth; verify workspace claims against them and the source tree.
