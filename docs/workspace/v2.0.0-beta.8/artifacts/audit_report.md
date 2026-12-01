# Audit Report — v2.0.0-beta.8

Append-only verification record per `devtether-audit` conventions.

> **Current-state summary (2026-12-01):** beta.8 is release-prepared on
> `feature/devin`; all seven primary objectives are integrated into `develop`
> (`2b6a75f`, `6fac500`, `f897117`, `be6d5b6`, `a063319`, `225b2d9`, `8afbf75`,
> `c5f8a24`, `8cd3a63`, `f05b76e`, `7274f70`, `0e15e5d`). The beta.8 CHANGELOG
> entry and release-facing docs are prepared in the release-preparation
> change; agent-side QA is recorded in the 2026-12-01 release-preparation
> audit (`make test` 8 passed / 0 skipped; functional QA 24 PASS / 0 FAIL).
> Confirmed owner-disposition blocker: the mandated table-driven CLI stderr
> regression test is absent. Owner verification/signing/integration,
> tag/release publication, and artifact/installer verification remain
> pending. This summary supersedes earlier section-level "current" or
> "outstanding" wording where the two conflict; historical section text is
> preserved as evidence.

## Navigation index

- Live route management: §1 pre-mortem; §1b–§1k slice audits/reviews; §1r
  baseline reconciliation.
- Filesystem/log hardening: §1l–§1q audits; §1r integration/baseline.
- Probe-on-add + config-fallback guidance: §1s.
- Runtime listener visibility + daemon-aware diagnostics: §1t pre-mortem,
  §1u implementation, §1v correction, §1w polish, §1x final owner verification.
- Dependency maintenance: §1y.
- Objective 6 DNS bind/proxy-target prevention: §1z baseline/pre-mortem;
  §1aa implementation, verification, and independent review; §1ab correction
  pass; §1ac integration reconciliation.
- Objective 7 proxy forwarded headers/logging: §1ad pre-mortem, minimal design, implementation/verification, and post-review; §1ae focused corrections.
- Cross-release baseline/provenance: §1r.

## §1 Pre-mortem — Live Route Management design (rev 5)

Independent review by an isolated Devin session
(`devin-642d54ff3e2b40a18d84e21aa6fcb2bb`, 2026-11-01) per devtether-change §2
and devtether-audit §1–§5. Reviewer traced every claimed interleaving against
actual `router.Engine`, `health.Tracker`, proxy ctx plumbing, and daemon
handlers on `develop`.

### Verdict: **Sound to implement**

The incarnation/tombstone mechanism is correct under every interleaving the
reviewer constructed and is not overengineered — the naive simpler versions
(forget-on-mutate, per-domain gen-floor) demonstrably fail.

### Confirmed defects / mandatory gaps

- **PM-1 (medium):** ADR-005 design principle 4 ("route changes require a
  restart") and the `routes` command `Long` text ("live reload via IPC is not
  available in this release") directly contradict this feature. Doc/ADR updates
  are MANDATORY, not optional — plan §1 step 7 amended accordingly.
- **PM-2 (high if missed, trivial fix):** `health.Target.Incarnation` must be
  plumbed at BOTH `health.Target` construction sites — `daemon.routeTargets()`
  AND `cli/up.go startupTargets()` — or every startup-check/`CheckAll`
  `Observe` is rejected by `inc==0` and all routes silently stay `unknown`.
  Made an explicit requirement in plan §3.
- **PM-3 (medium) → RESOLVED by owner ruling D14 (supersedes D13):** DELETE
  applies to static AND live routes, runtime-only, never writes YAML.
  Confirmation required for EVERY remove (warning tailored to type);
  `-y/--yes` bypasses; non-TTY without `-y` fails safe. Residual
  race found inside the confirmation window itself (confirm inc10 →
  concurrent re-add inc11 → unconditional DELETE would kill the replacement):
  closed by D15 — incarnation-aware delete is REQUIRED (`?inc=` mandatory,
  missing → 400; no unconditional path), backed by an opaque `incarnation`
  field in `GET /routes`.

### Credible risks (accepted, documented)

- **PM-4 (low):** `hi` is an unbounded tombstone map (never evicted). Accepted:
  bounded by user-driven route churn over a daemon's lifetime; documented in
  plan §3 rather than adding eviction machinery (Ponytail).
- **PM-5 (low, inherent):** observation-drop window between engine mutation
  and tracker op — a request resolving a new route before `Register` gets its
  `Observe` rejected; status heals on next traffic. Inherent to two-call-site
  ordering; a code comment, not a fix.
- **PM-6 (low):** call-site coupling — `AddRoute`/`RemoveRoute` must be paired
  with `Register`/`Unregister` everywhere (incl. ~15 test call sites and
  `up.go`) or that route's health goes permanently silent. Mechanical; covered
  by signature-change compilation + tests.

### Verified clean (insufficient-evidence items resolved)

- Interleavings: add→delete→re-add, delete-racing-register, unregister-racing-
  register both ways, concurrent same-domain POSTs/DELETEs — all clean. The
  `hi` tombstone is load-bearing: add→remove-before-register→late-Register is
  exactly what it blocks.
- `inc==0` unreachable in production once callers pair `Register`.
- Proxy plumbing confirmed: `ModifyResponse`/`ErrorHandler` already read
  `targetCtxKey`; `target.Incarnation` is available at both call sites.
- Boot race unfounded: IPC `Serve` starts after static registration.
- DNS picks up live routes automatically (per-query resolve → correct
  NXDOMAIN→A transition). Nonce/strict-JSON/`ValidateRoute` reuse consistent
  with ADR-003 parity.

### Post-design consistency audit (2026-11-01, final pass)

Re-audit after owner rulings D14–D15 (final form). Checks run: semantics
tables identical in meaning across tracker/plan/discussion; confirmation
required for every remove in all three (plan file list, test matrix,
tracker description); `incarnation` exposure justified only by D15 (no
other user-facing surface); D15 leaves no unconditional DELETE path —
missing `inc` → 400, and the engine exposes a single
`RemoveRoute(domain, expectedInc)` signature; D13 marked superseded, not
deleted (history preserved); conditional delete composes with the
tombstone model (`Unregister(domain, removedInc)` runs regardless, so a
delayed `Register` cannot resurrect a removed incarnation). No
contradictions found. **Workspace declared ready for Slice 1; awaiting
owner approval.**

## §1b Slice 1 independent verification (2026-11-01)

Isolated session `96ff0c8c1999428a9c8d56df58a760a0` audited the Slice-1 diff
(config + router) against `implementation_plan.md` §4/§6 and the skills.
Verdict: **sound — no confirmed defects**; ready for owner review. Build and
focused `-race` tests re-run green in the audit checkout.

## §1c Slice 1 corrective review (2026-11-01)

Owner-commissioned focused review of Slice 1 at `6540532`. Method: full
upstream/downstream trace (`LoadConfig` callers `up`/`routes`/`doctor`/
`logs`; consumers DNS/proxy/daemon IPC), ADR-007 reconciliation, skills per
`devtether-audit`. Three findings: two fixed in the working tree
(uncommitted), one resolved as no-change.

### Findings

- **S1-C1 (medium, confirmed defect):** case-variant duplicate route domains
  (e.g. `App.localhost` + `app.localhost`, any ports) passed `LoadConfig` —
  `ValidateRoute` matches its regex on the lowercased form and yaml.v3 map
  keys are case-sensitive — but `up.go`'s `AddRoute` loop then failed on the
  second entry with `ErrRouteExists`, killing startup after config validation
  had passed. Pre-Slice-1 this was a silent overwrite; Slice 1 made it a loud
  but late failure.
  **Fix:** `validateRoutes` rejects duplicate normalized identities using
  `netutil.NormalizeHost(domain)` (ADR-007 centralized normalizer, no
  hand-rolled logic); the error names both raw forms and the normalized
  identity. Applies through `LoadConfig`, covering all callers. Strict
  semantics unchanged: `ValidateRoute` still validates literally (trailing
  dot, whitespace, wrong TLD, wildcards still rejected, error text
  byte-identical), and validated domains normalize to lowercase only, so the
  acceptance set is unchanged.
- **S1-C2 (low, test gap):** no direct test for create → remove → recreate →
  stale-incarnation removal. **Fix:**
  `TestEngine_StaleIncarnationCannotRemoveReplacement` proves the inc2
  replacement survives a stale inc1 removal via both `Resolve` and
  `GetAllRoutes`.
- **S1-C3 (resolved, no change):** ADR-007 question — `ValidateRoute` does
  not (and must not) call `NormalizeHost`: it validates literal config
  input, and normalizing first would accept trailing-dot domains that
  `TestRouteDomainPolicy` pins as rejected. ADR-007's producer/consumer
  boundary rule is satisfied by `AddRoute`/`RemoveRoute`/DNS/proxy; the
  config boundary now uses the centralized normalizer for duplicate identity.
  No ADR amendment needed; options "normalize keys at load" (changes strict
  semantics) and "ADR exemption" rejected.

### Verification evidence

- `go build ./...` clean; focused config/router tests pass.
- `go test -race -count=1` green: config, router, cli, daemon, dns, proxy.
- `bash scripts/test.sh`: all checks passed (govulncheck skipped — not
  installed locally, pre-existing).
- Independent verification session `a91220db08bb48d3848d975b3bd92fe8` (diff
  applied to a clean `6540532` checkout): verdict **sound — no confirmed
  defects**; all three scope items met; explicit checks (a)–(i) pass;
  `-count=20` reruns of the new tests pass.

### Remaining risks / observations (from independent verification)

- Duplicate diagnostics with 3+ normalized-equivalent domains name only the
  first colliding pair (Go map iteration order); the config is still
  rejected and the error always carries the normalized identity plus both
  raw forms. Low impact; no fix planned (deterministic ordering would add
  sorting machinery for a cosmetic gain — Ponytail).
- `devtether logs` ignores `LoadConfig` errors and falls back to the default
  log path (`resolveLogFile`), so a config newly rejected for duplicates can
  make `logs` ignore `settings.log_path`. Pre-existing invalid-config
  fallback pattern; such a config cannot run the daemon anyway. Not a
  defect.

## §1d Slice 2 review and closure pass (2026-11-07)

Slice 2 (health incarnation integration) implemented and pushed at `babaaf4`.

### Independent reviews

- **Devin read-only audit** of `babaaf4` vs `20ef459` (fresh review, not
  relying on the implementation-time audit): verdict **READY WITH CONDITIONS**
  — no confirmed code defects; the condition was workspace status
  reconciliation. Verification independently re-run in a clean checkout:
  `go build ./...`, `go vet`, `go test -race -count=1` across
  health/proxy/daemon/cli/dns/router/config, and `bash scripts/test.sh`
  (6 passed, 2 skipped — linters not installed locally, pre-existing); new
  tests additionally rerun repeatedly (`-count=5`/`-count=10`, `-race`).
- **Owner-commissioned external review** of `babaaf42`: production
  implementation sound, no confirmed code defects. Closure items raised:
  concurrent-`Register` test coverage, offline `ErrorHandler` stale-
  incarnation end-to-end test, boot-registration integration-test
  assessment, and workspace status reconciliation — all addressed below.

### Closure items (this change, uncommitted)

- `TestConcurrentRegisterUnregisterObserve` renamed to
  `TestConcurrentUnregisterObserve` — it raced observations against an
  unregister but never exercised concurrent `Register` calls. New
  `TestConcurrentRegisterHighestIncarnationWins` releases concurrent
  `Register` calls for incarnations 1–8 plus a duplicate together and proves
  the highest incarnation wins regardless of arrival order, confirmed at the
  observation level (incarnation 7 rejected, 8 recorded).
- New `TestHealthStaleIncarnationOfflineObservationRejected` (proxy): a
  channel-gated transport blocks mid-dial; the route is swapped inc1→inc2
  while the request is in flight; the old incarnation's dial failure is
  rejected by the tracker (status stays `unknown`, 502 returned), and
  a post-swap request records `online` against inc2. Closes the offline
  `ErrorHandler` stale-incarnation coverage gap.
- **Boot-registration integration test: not added (accepted).** Rationale:
  `runUp` has no existing test harness and a test would need to bind ports,
  the daemon socket, and the readiness pipe — fragile and a new abstraction
  for marginal gain. The `Register` loop is a four-line block immediately
  after `daemon.NewServer` and before binds/workers (verified by inspection);
  incarnation propagation is pinned by
  `TestStartupTargetsCarryIncarnation`/`TestRouteTargetsCarryIncarnation`;
  `Register`/`Observe` semantics are fully unit-tested. Sufficient for this
  slice; revisit if `up.go` startup ordering grows more complex.

### Verification evidence (closure pass, 2026-11-07)

- `go test -race -count=10 ./internal/health/ -run 'TestConcurrentRegisterHighestIncarnationWins|TestConcurrentUnregisterObserve'` — ok.
- `go test -race -count=5 ./internal/proxy/ -run 'TestHealthStaleIncarnation'` — ok (both online and offline stale-incarnation tests).
- `go test -race -count=1` across health/proxy/daemon/cli/dns/router/config — all ok.
- `bash scripts/test.sh` — all checks passed (6 passed, 2 skipped: golangci-lint/govulncheck not installed locally, pre-existing).
- No production-code changes in this pass; beta.7 assertions untouched.

### Remaining test gaps / risks (accepted, not defects)

- Interleaving tests A/B are tracker-level scripted incarnations; handler-level
  remove→re-add convergence tests are Slice 3 scope (plan §7).
- `hi` tombstone map is unbounded (PM-4, accepted in §1).
- Observation-drop window between engine mutation and tracker op (PM-5,
  accepted in §1).

## §1e Slice 3 pre-implementation audit (2026-11-10)

Slice 3 (IPC + CLI) audited read-only against `feature/devin` @ `7c25ff5`
before any code was written. No Slice 3 code exists; the verdict covers
the approved design only.

### Verdict: READY WITH CONDITIONS — no confirmed defects

All proposed mechanics compose with existing primitives: the nonce pattern
(`handleShutdown`), `http.MaxBytesReader` bounding, strict JSON decoding,
`config.ValidateRoute`, atomic `router.AddRoute`/`RemoveRoute`, and
incarnation-scoped `tracker.Register`/`Unregister`. `cli/tty.go isTTY` has
no production consumer until Slice 3 — expected, not a defect.

### Conditions C1–C7 (owner-accepted) + clarifications

- C1: POST port range 1–65535 enforced server-side via `ValidateRoute` →
  400 (`router.AddRoute` does not range-check).
- C2: DELETE order pinned — `RemoveRoute(domain, inc)` first; only on
  `ok=false` does `Resolve` split 409 (exists, wrong inc) from 404
  (absent).
- C3: GET /routes two-snapshot contract documented as accepted limitation;
  `incarnation` is engine-snapshot-authoritative for conditional DELETE;
  tracker API not expanded.
- C4: handler tests must set a non-empty `s.nonce` explicitly.
- C5: `/routes/check` ServeMux precedence over `/routes/{domain}`
  documented and tested.
- C6: CLI remove is daemon-only — `ListRoutes` supplies type +
  incarnation, conditional DELETE, no config fallback; 409 → "route
  changed — re-confirm", never silent re-fetch + retry.
- C7: confirmation reads `cmd.InOrStdin()`; decline/EOF abort; non-TTY
  without `-y` fails safe; `-y` skips confirmation only; TTY accept/
  decline/EOF recorded as human verification.
- Owner clarifications folded in: strict `inc` grammar `[1-9][0-9]*`
  (canonical positive decimal; zero/negative/empty/malformed/overflow/
  duplicate/leading-zero → 400); strict POST JSON — exactly one object,
  exactly `domain`+`port` keys, exact casing, duplicates/case-variants/
  unknown/null/non-object/trailing → 400, stdlib-only
  `json.Decoder.Token()` stream parse (no new dependency); CLI
  subcommands in `internal/cli/routes.go` (no `routes_mutate.go`).

### Probe-verified platform facts (Go 1.27.3, scratch module, deleted after use)

- `?inc=1&inc=2` yields two values; `Query().Get` would silently take the
  first — the handler must require exactly one value.
- `strconv.ParseUint(v,10,64)` rejects empty/negative/`+1`/whitespace/hex/
  float/exponent/overflow but accepts `0` and leading zeros — hence the
  explicit `[1-9][0-9]*` grammar check before parsing.
- ServeMux: `DELETE /routes/check` routes to the check handler (→405);
  `/routes/`, `/routes/check/`, and deeper paths → 404; `{domain}` arrives
  percent-decoded and un-normalized → `ValidateRoute` before engine calls.
- Struct-based `encoding/json` decoding cannot express the approved
  strictness (case-insensitive keys, duplicate last-wins, `null` → zero
  struct), so the Token()-stream approach in plan §5 is required, not
  optional.

### File scope (approved)

Production: `internal/daemon/daemon.go`, `internal/daemon/client.go`,
`internal/cli/routes.go`. Tests: `internal/daemon/daemon_test.go`,
`internal/daemon/stress_test.go`, `internal/cli/routes_test.go`.
(Superseded by §1f F1: `internal/config/config.go` +
`internal/config/config_test.go` added.)

### Remaining implementation questions

None blocking. TTY prompt accept/decline/EOF is human verification, not a
unit test. The two-snapshot GET /routes contract is documented, not fixed.

## §1f Slice 3 documentation correction pass (2026-11-10)

Owner review of the published docs commit `7ff7e67` (against its parent,
the discussion record, and the actual source) accepted the Slice 3
design — no architecture reopened — and raised three documentation
findings, all resolved in `implementation_plan.md`. File lists reconciled
across tracker, plan, and this report.

### Findings and resolutions

- **F1 (contract error in plan text):** the DELETE handler step cited
  `config.ValidateRoute` for the path domain, but the actual signature is
  `ValidateRoute(domain string, port int) error` and DELETE has no port.
  Resolution (owner-approved): Slice 3 adds exported
  `config.ValidateRouteDomain(domain string) error`; `ValidateRoute` is
  refactored to reuse it and then apply its existing port check; POST
  keeps `ValidateRoute(domain, port)`; DELETE uses
  `ValidateRouteDomain(domain)`. Domain policy and error behavior are
  exactly preserved; no `ValidateRoute(domain, 1)` workaround. Slice 3
  file list gains `internal/config/config.go` and
  `internal/config/config_test.go`, with focused shared-helper and
  invalid-DELETE-domain tests.
- **F2 (underspecified conversion):** POST `json.Number` → integer
  conversion is now pinned: digits-only form enforced by the strict
  decode; overflow-checked parse (`strconv.Atoi`); conversion failure or
  port outside 1–65535 → 400; malformed/overflowing client input is never
  500. Test matrix extended with overflow/float/exponent cases.
- **F3 (incomplete status map):** POST step 6 specified 500 for
  unexpected `AddRoute` errors but the consolidated status map omitted
  it. The map now lists 500 as an internal-error response, distinct from
  validation (400), authentication (403), and duplicate-route (409)
  errors.

### Verification

- Revised plan re-checked against actual signatures:
  `config.ValidateRoute(domain string, port int) error`,
  `router.AddRoute(domain, serviceName string, port int, routeType RouteType) (uint64, error)`,
  `router.RemoveRoute(domain string, expectedInc uint64) (uint64, bool)`.
- Only the four beta.8 artifacts touched; `git diff --check` clean.

## §1g Slice 3 implementation and closure pass (2026-11-10)

Slice 3 (IPC + CLI) implemented per the owner-approved design
(`implementation_plan.md` §5–§7) and published at `1dd37bb`
("feat(daemon): live route management over IPC with CLI subcommands",
8 files, +1550/−12). A focused closure pass followed; its corrections
are uncommitted on `feature/devin`.

### Confirmed findings and fixes (closure pass)

- **CLI literal-domain validation missing:** `runRoutesRemove`
  normalized the argument before validation, so `NormalizeHost` silently
  repaired `app.localhost:80` (port stripped) and `app.localhost.`
  (trailing dot stripped) into valid lookups. Fixed:
  `config.ValidateRouteDomain(args[0])` runs before normalization and
  before any IPC; regression tests prove both forms are rejected and the
  engine is untouched. `NormalizeHost` itself unchanged; uppercase domains
  still work.
- **Incarnation leaked into CLI output:** the `routes add` success
  message printed the incarnation number. Removed; the API field and
  conditional-delete behavior are unchanged, and a CLI test asserts the
  token stays opaque.
- **Stale `routes` help:** the Long text still claimed route changes
  require a daemon restart and live reload is unavailable. Replaced with
  the ephemeral-live vs runtime-only-static distinction. Wider Slice 4
  doc updates (ADR-005, architecture.md, CHANGELOG, `noRoutesHint`)
  remain out of scope.

### Implementation deviations from plan §5 (accepted)

- POST reads the bounded body fully before Token()-stream decoding, so
  any >8KB body is 413 regardless of where a strictness violation
  appears (plan described stream decoding; same status contract, stricter
  ordering guarantee).
- DELETE validates the literal path domain, then keys engine/tracker by
  `netutil.NormalizeHost(pathDomain)` — `Engine.Resolve` is
  case-sensitive, so without this a mixed-case path domain returned a
  spurious 404.
- `newStack` test harness waits for `Serve` cleanup before test exit
  (test-only; prevents cross-test nonce-file deletion).

### Accepted limitations

- Two-snapshot GET /routes contract unchanged (C3): `incarnation` is
  authoritative for conditional DELETE; health fields observational.
- HTTP 500 from `AddRoute` is unreachable from validated client input;
  no dedicated test.
- `routes --check` with zero routes exits 0 (pre-existing behavior).
- Full list-then-delete stale-confirmation race is covered at handler
  and client level; the CLI-level interleaving needs a TTY or a seam and
  is covered by the 409-mapping unit test instead.

### Verification evidence (actual, 2026-11-10)

- `go build ./...`, `go vet ./...`: pass.
- `go test -race -count=1 ./internal/...`: all 8 packages pass; new
  daemon stress tests re-run `-race -count=5`.
- `bash scripts/test.sh`: 6 passed, 2 skipped (golangci-lint and
  govulncheck not installed locally — pre-existing).
- Real-socket smoke test: add → success + ephemeral notice; duplicate →
  409; non-integer port → local error; non-TTY remove → refused exit 1;
  `-y` remove works for live AND static; `devtether.yaml` byte-identical;
  live route gone after restart, static route returns; `down`/`status`
  exit codes unchanged.
- Beta.7 assertions untouched (only removed test line is the replaced
  `newStack` Serve launch).

### Outstanding human verification (TTY prompt)

- Interactive `y` accepts and removes.
- `n` or empty input aborts without mutation.
- EOF aborts without mutation.
- Non-TTY without `-y` fails safely (unit-covered; confirm interactively).
- `-y` skips the prompt but still performs the normal lookup and
  conditional DELETE.

## §1h Slice 4 Batch 1 documentation consistency (2026-11-10)

Owner reviewed the Slice 4 read-only audit (READY WITH CONDITIONS) and
authorized Batch 1 only: documentation corrections. No Go source, tests,
CLI messages, proxy pages, CHANGELOG entry, or release-status changes.
ADR-005 was clarified (Reconciled 2026-11-10) rather than superseded,
following the repository's accepted-ADR reconciliation convention.

### Corrections applied

- `README.md`: stale restart claim replaced; Core Commands extended with
  `routes add`/`remove`/`--check`; new "Live routes" subsection covering
  ephemeral vs static-removal semantics and the `UNKNOWN` health note.
- `docs/PRD.md`: restart claim corrected; §5 runtime-route clarification;
  current-commands list extended.
- `docs/architecture.md`: §5 (static vs runtime mutation, incarnation),
  §6 (POST `/routes` and DELETE `/routes/{domain}?inc=N` with status
  codes; configuration-file writes and YAML hot reload explicitly
  unsupported), §7 (live-route CLI operations), §9 (incarnation-scoped
  observations, no periodic polling, startup check covers static routes
  only, live routes start `unknown`, `unknown` ≠ `offline`, not every
  proxied request is conclusive).
- `docs/adr/005-yaml-config-schema.md`: principle 4 amended to separate
  unsupported YAML live-reload/persistence from supported runtime-only
  route mutation; consequences note added; historical decision preserved.

### Verification

- Every edited section re-checked against the implementation at
  `a0c257f`: endpoint methods/paths/status codes, nonce requirements,
  strict JSON shape, incarnation semantics, health observation sources,
  and startup-check scope.
- Repo-wide search for remaining "route changes require a restart" style
  claims: only YAML-scoped statements remain (accurate).
- `git diff --check` clean; Markdown tables and links verified.

### Outstanding

- Batch 2 (CLI/HTTP messaging: proxy 404 hint, `noRoutesHint`, `routes`
  health legend) — not started, awaiting owner approval.
- Probe-on-add behavior — deferred by owner.
- CHANGELOG beta.8 entry — deferred to release gate.
- TTY human verification from §1g — still pending.

## §1i Slice 4 Batch 2 CLI/proxy UX (2026-11-10)

Owner approved Batch 2 scope only: proxy 404 guidance, `routes` health
clarity, `routes add` feedback, add-side validation and duplicate error,
help/exit-code accuracy. Health-probe behavior, IPC contracts and status
codes unchanged. No GUI work.

### Corrections applied

- `internal/proxy/handler.go` (404 page): guidance now distinguishes static
  routes (devtether.yaml; runtime-removed static routes return on restart)
  from live routes (`devtether routes add`); no longer YAML-only.
- `internal/cli/routes.go`:
  - `printRoutes`: one-line UNKNOWN footnote, only when a route lacks a
    conclusive observation; no per-row noise.
  - `routes` Long help: observational health semantics (UNKNOWN = "not yet
    checked", not OFFLINE; registration/DNS separate from backend health;
    live routes skip the startup check; observations from proxied traffic
    or `--check`); exit codes scoped to `--check`.
  - `routes add` Long help: initial UNKNOWN health; adding a route does not
    verify the backend.
  - `runRoutesAdd`: literal domain validation via `config.ValidateRouteDomain`
    before normalization/IPC (parity with `routes remove`); duplicate 409
    mapped to a clear domain-identifying error; success output states
    daemon-only scope, ephemerality, no YAML persistence, initial UNKNOWN.
- Tests added/updated: `TestRouteNotFoundPage`,
  `TestPrintRoutesUnknownFootnote`, `TestRoutesAddRejectsNonCanonicalDomain`,
  `TestRoutesAddAcceptsUppercaseHostname`; `TestRoutesAddCreatesLiveRoute`
  extended.

### Verification

- `go test -race -count=1 ./internal/...` — pass.
- `go build ./...`, `go vet ./...` — pass.
- `bash scripts/test.sh` — all checks passed (6 passed, 2 skipped).
- `git diff --check` — clean. gofmt clean on touched files.
- Self-audit: footnote wording tightened to "Further observations" so the
  startup check is not contradicted; uppercase hostname behavior pinned by
  test; incarnation identifiers remain opaque in CLI output.

### Outstanding / out of scope

- `up`'s `noRoutesHint` (audit C7) still recommends editing YAML + restart
  only — flagged as outside the approved Batch 2 scope; awaits owner
  decision.
- Probe-on-add, CHANGELOG beta.8 entry, release status — deferred.
- TTY human verification from §1g — still pending.

## §1j Slice 4 Batch 2.1 UX accuracy corrections (2026-11-10)

Owner reviewed pushed Batch 2 (`71c2160`) and authorized two narrow
corrections: health-observation wording precision and the `up` no-routes
hint. No other UX, IPC, health, or startup-behavior changes.

### Corrections applied

- Health wording (internal/cli/routes.go): `routes add` success output,
  `routes add` help, `routes` help, and the `printRoutes` UNKNOWN footnote
  now state that a conclusive observation may come from proxied traffic or
  `devtether routes --check`, and that not every proxied request produces a
  conclusive observation. UNKNOWN still means "not yet checked" and is not
  OFFLINE; adding a route still does not verify the backend.
- `noRoutesHint()` (internal/cli/up.go): now presents both workflows —
  static routes in `devtether.yaml` (requires a daemon restart) and
  ephemeral live routes via `devtether routes add <domain> <port>` on the
  running daemon. Empty configuration remains non-fatal; daemon startup
  behavior unchanged.

### Tests

- Updated: `TestRoutesAddCreatesLiveRoute` (conclusive-observation wording,
  rejects "first proxied request" implication),
  `TestPrintRoutesUnknownFootnote` (pins "not every proxied request is
  conclusive"), `TestNoRoutesHint` (both workflows, obsolete YAML-only
  restart instruction absent).
- Added: `TestRoutesHelpHealthWording` (help text precision).

### Verification

- Focused CLI tests pass; `go test -race -count=1 ./internal/...` pass;
  `go build ./...` and `go vet ./...` pass; `bash scripts/test.sh` all
  checks passed (6 passed, 2 skipped); `git diff --check` clean; gofmt
  clean on touched files.
- Self-audit: complete diff reviewed against the two approved corrections —
  no unrelated changes; no health implementation, IPC, HTTP, GUI, or
  dependency changes.

### Outstanding

- Probe-on-add, CHANGELOG beta.8 entry, release status, pending security
  finding — all deferred/awaiting owner. Slice 4 and beta.8 remain open.
- TTY human verification from §1g — still pending.

## §1k Independent audit of Slice 4 Batch 2 + Batch 2.1 (2026-11-10)

Read-only audit of the combined Batch 2 (`71c2160`) and Batch 2.1
(`1bedca7`) changes on `feature/devin`, against actual source and tests.

### Baseline

- HEAD `1bedca71be828953c482d64f126462b1ef1eccfb`, clean tree.
- Combined diff vs `c84acbd`: 9 files, +359/−18; only CLI/proxy message,
  validation, help, and test changes plus workspace records. No daemon,
  health, config, router, DNS, or IPC changes.

### Verdict: ACCEPT WITH CONDITIONS

No confirmed code defects. Proxy 404 guidance, health-observation wording,
live-route creation feedback, add-side validation and duplicate error,
startup no-routes guidance, and tests all verified against source.
Regression surfaces (removal confirmation, non-TTY fail-safe,
stale-incarnation protection, static-config immutability, health tracker
semantics, CLI fallback) untouched.

### Verification (executed during the audit, not reported by the
implementation session)

- `go test -race -count=1 ./internal/...` — pass.
- `bash scripts/test.sh` — all checks passed (6 passed, 2 skipped).
- `go build ./...`, `go vet ./...`, `git diff --check` — pass/clean.

### Conditions and observations

1. Tracker status reconciliation (this update): Batch 2.1 was recorded as
   uncommitted/pending review before the push; now recorded as pushed at
   `1bedca7` and reviewed.
2. Owner-side TTY verification (from §1g) remains pending. *(Superseded 2026-11-11: owner confirmed all normal interactive TTY flows pass on Zorin OS 18; abnormal-case QA deferred to final pre-release QA.)*
3. The `printRoutes` UNKNOWN footnote also appears in config-fallback mode
   (daemon unavailable), where proxied traffic and `--check` cannot
   currently produce observations. The wording ("may come from") is not
   false; recorded as optional future UX polish, not a defect and not a
   requirement for this batch.

Slice 4 and beta.8 remain open; no CHANGELOG entry; the separately pending
security finding is untouched.

## §1l Detached daemon log safe-open remediation (2026-11-10)

### Pre-mortem (design review before implementation)

Finding (Devin Security, medium): `daemonize()` in `internal/cli/up.go`
opened `<logDir>/devtether.log` with `os.OpenFile(..., O_CREATE|O_WRONLY|
O_APPEND, 0644)` after `os.MkdirAll(logDir, 0700)`. Both calls follow
symlinks, so a malicious repository could pre-place `.logs/devtether.log`
as a symlink (or `.logs` itself as a symlink) and redirect detached daemon
stdout/stderr — including access-log lines carrying request host/path/query
— into an attacker-chosen file such as a shell startup file. The same
unsafe path was reopened by `lastStartupError()` and `devtether logs`.

Confirmed against `develop` @ `f897117`: the write path, the read paths,
and the CR/LF-only access-log sanitizer (`internal/proxy/middleware.go`)
with raw `log.Println` output (`internal/logger/logger.go`) are all present
as described. The command-execution chain remains conditional (target must
be writable, daemon must emit logs, a client request must arrive, and the
target must later be interpreted by a shell); the arbitrary-file-write
primitive itself is confirmed.

Approved design (owner, this session): one CLI-local safe-open helper
using `golang.org/x/sys/unix` (promoted from indirect to direct), shared
by `daemonize()` writes, `lastStartupError()` reads, and `devtether logs`
reads. Directory and file are opened relative to an already-open directory
fd with `O_NOFOLLOW`; both fds are validated with `Fstat` after open.
Default `<config-dir>/.logs` and custom `settings.log_path` semantics
(including CWD-relative resolution) are preserved; append mode and modes
0700/0644 are preserved; FD 3 readiness and startup-error reporting are
preserved. No default-path migration, no proxy-log sanitization change, no
commit/PR.

Pre-mortem review of the design against ADR-003, ADR-006, and
`docs/engineering-standards.md`:

- **PM-1 (final-component-only boundary).** `O_NOFOLLOW` protects only the
  final directory component and the fixed `devtether.log` name; intermediate
  ancestors may still be symlinks (required for macOS `/var` →
  `/private/var` and absolute custom paths). This is deliberate and must
  not be described as stronger protection. Mitigation: document the
  boundary explicitly in code comments and the final report.
- **PM-2 (TOCTOU).** A path-based `Lstat`-then-open leaves a swap race.
  The design opens the directory with `O_DIRECTORY|O_NOFOLLOW`, then
  `Openat(dirFD, "devtether.log", ...)` with `O_NOFOLLOW`, then `Fstat`s
  both fds. No path-based check is the security boundary. Residual race:
  an attacker who can rename/replace the final directory inode between
  `MkdirAll` and `open` still cannot redirect the open, because the open
  is anchored to the fd and `O_NOFOLLOW` rejects symlink swaps of the final
  components.
- **PM-3 (hard links bypass `O_NOFOLLOW`).** Covered by requiring
  `st.Nlink == 1` on the opened file inode (post-open `Fstat`, not a
  pre-open path check).
- **PM-4 (FIFO/device hang or redirect).** Opening a FIFO `O_WRONLY`
  without `O_NONBLOCK` blocks forever. The helper opens with
  `O_NONBLOCK`, validates `S_ISREG` via `Fstat`, and rejects non-regular
  files; regular-file I/O ignores `O_NONBLOCK`, and the fd is wrapped with
  `os.NewFile` (kindNewFile → not added to the runtime poller).
- **PM-5 (umask).** `MkdirAll(dir, 0700)` and `OpenFile(..., 0644)` already
  produce owner-only dir and non-group/world-writable file modes under any
  umask that does not strip owner bits; the post-open permission check
  rejects pre-existing loose files/dirs rather than chmod'ing them
  (fail closed, no silent permission changes).
- **PM-6 (ownership strictness).** Directory and file must be owned by the
  process real UID (`os.Getuid()`), matching ADR-003's runtime-dir
  ownership check (`internal/daemon/lifecycle.go` uses the same
  `os.Getuid()`). In every supported execution mode the real and effective
  UIDs are equal (verified: `sudo` sets both to root), so this is
  behaviourally identical to an effective-UID check. Running the daemon as
  root (sudo) against a non-root-owned `.logs` will now fail closed; this
  is consistent with ADR-003 and is recorded as a known behavior change,
  not a defect. See the follow-up UID review below.
- **PM-7 (portability).** `unix.Openat`/`Fstat` exist on linux/amd64,
  linux/arm64, darwin/amd64, darwin/arm64 (verified in `x/sys@v0.49.0`
  sources and by cross-compilation). `Stat_t.Mode/Nlink/Uid` types differ
  across platforms; the helper relies on untyped `x/sys/unix` mode
  constants so `st.Mode` (uint32 on linux, uint16 on darwin) needs no
  conversion. Windows is unsupported per ADR-006.
- **PM-8 (scope creep).** Proxy log sanitization, default-path migration,
  and `daemon.RuntimeDir()` reuse are explicitly out of scope. The helper
  is CLI-local (`internal/cli`) because all three call sites live there;
  no new shared package.

### Verification evidence

Implemented on `feature/devin` (uncommitted, per owner stop condition). New
CLI-local helper `internal/cli/logfile.go`; `daemonize()` writes,
`lastStartupError()` reads, and `devtether logs` reads all route through it.
`golang.org/x/sys` promoted to a direct dependency (`go.mod`, no `go.sum`
change). 18 regression tests in `internal/cli/logfile_test.go`.

Checks run (Linux amd64, go1.27.3):

- `gofmt -l` on changed Go files — clean (no output).
- `go test -race -count=1 ./internal/...` — all packages `ok`.
- `go build ./...` — pass.
- `go vet ./...` — pass.
- `golangci-lint run` (v2.15.0, repo CI config) `./...` — `0 issues`.
- Cross-compile `GOOS/GOARCH` = linux/amd64, linux/arm64, darwin/amd64,
  darwin/arm64 `go build ./...` — all pass (confirms `unix.Openat`/`Fstat`
  and untyped mode constants compile on both supported platforms).
- `git diff --check` — clean.
- `govulncheck` — not installed on this machine; `scripts/test.sh` skips it
  when absent, so it did not run.

`bash scripts/test.sh` — module integrity (`go mod verify`) passed; the
module-hygiene step FAILED with "go.mod or go.sum has uncommitted changes
after 'go mod tidy'". This is expected and not a code defect: the slice is
intentionally uncommitted (owner stop condition), and the `go mod tidy`
promotion of `x/sys` to a direct dependency is itself an uncommitted
`go.mod` change. The script exits before its lint/vet/test steps; those were
run manually above with equivalent or stricter commands (race-enabled tests,
full lint, vet). Re-run `bash scripts/test.sh` after the owner commits.

Behavior notes discovered during implementation and locked in by tests:

- Linux returns `ENOTDIR` (not `ELOOP`) for `O_DIRECTORY|O_NOFOLLOW` on a
  symlink-to-directory; the helper maps this (and `ELOOP`) to a clear
  "is a symlink (unsafe)" error via a post-failure `Lstat` used only for the
  message, never as the security boundary.
- A trailing slash on the directory path would bypass `O_NOFOLLOW`;
  `filepath.Clean` strips it. Regression test added
  (`...RejectsDirSymlinkTrailingSlash`).
- FIFO log files are rejected without blocking via `O_NONBLOCK` + post-open
  `S_ISREG` `Fstat` check.

### Follow-up: ownership UID review + commit (2026-11-10)

Owner requested a focused read-only review of the ownership-UID wording
after the slice was committed. Findings:

- `internal/cli/logfile.go` validates ownership with `os.Getuid()`, which
  returns the **real** UID, not the effective UID. The implementation
  report's "effective uid" wording was inaccurate; corrected in PM-6 above.
- Go semantics: `os.Getuid()` = real UID (`getuid(2)`), `os.Geteuid()` =
  effective UID (`geteuid(2)`). Confirmed by a probe program (both 1000 in
  normal execution).
- Sudo behavior: `sudo id -u` and `sudo id -ru` both return `0`, so under
  `sudo devtether up -d` the real and effective UIDs are both root. In
  every supported execution mode (normal user, `sudo`, `setcap` for port
  80) real UID == effective UID, so the real-vs-effective choice has **no
  behavioral effect** on any supported flow.
- Consistency: the only other production ownership check,
  `internal/daemon/lifecycle.go` `validateDirInfo`, uses the same
  `os.Getuid()`. No production code uses `os.Geteuid()`. `logfile.go` is
  therefore consistent with the established ADR-003 interpretation of
  "current user."
- Code comments, user docs, and the tracker all say "current user" /
  "current-user ownership," which matches `os.Getuid()`; only the
  pre-mortem PM-6 said "effective uid" (now corrected).
- Root-daemon behavior: `sudo` sets both UIDs to root, so a root daemon
  requires root-owned `.logs`; a non-root-owned `.logs` fails closed. This
  matches PM-6's behavioral claim (verified) and ADR-003's root-owned
  runtime-location posture.

Recommendation (pending owner decision; no production code changed): keep
`os.Getuid()` (real UID) for consistency with `lifecycle.go` and the
fail-closed direction in theoretical real≠effective edge cases. The
alternative `os.Geteuid()` would match file-creation ownership semantics
but would diverge from the existing runtime-dir check and is not
behaviourally different in any supported mode; switching would warrant a
separate slice that also aligns `lifecycle.go`.

Commit: the security slice is committed as `bcb20c3`
(`fix(cli): reject unsafe symlinked daemon log paths`) and pushed to
`origin/feature/devin`, one commit ahead of `origin/develop` @ `f897117`.
The `scripts/test.sh` module-hygiene failure recorded above was pre-commit
only (uncommitted `go.mod`) and is resolved by the commit.

## §1m Detached daemon log UID ownership UX refinement (2026-11-10)

### Trigger

Owner-side test: after deleting the default `.logs` directory,
`sudo ./devtether up` failed with `log directory ... is owned by uid 1000,
not 0 (unsafe)` even though a fresh root-owned directory should have been
created.

### Investigation findings

- Creation order is correct: `openLogFileForWrite` calls `os.MkdirAll(logDir,
  0700)` before `openLogDir` validation (`internal/cli/logfile.go`).
- Reproduced on this host (ext4): as root, `MkdirAll`+`OpenFile` create a
  uid-0 directory/file (`getuid=0 geteuid=0`, `owner_uid=0`, mode 700/644), so
  the safe-open validation passes for a freshly created root-owned `.logs`.
  No code defect in creation or validation.
- The observed uid 1000 means `.logs` was not freshly created as root. The
  project path `/media/ivintitus/Data/...` is a secondary/mounted drive; the
  most plausible cause is a filesystem that does not honor Unix ownership
  (NTFS/exFAT/FUSE mounted with `uid=1000`), which reports every file as the
  mounting user regardless of creator. The alternative (a pre-existing
  uid-1000 `.logs`) cannot be excluded from here but was not assumed.
- The executed binary is not stale in any meaningful way: the error string
  matches the reviewed code exactly.

### Pre-mortem

- PM-1: Appending guidance to non-ownership errors would leak irrelevant
  advice. Mitigation: guidance is appended only by `logOwnershipError`, used
  solely for UID mismatches.
- PM-2: Synthetic `unix.Stat_t` tests are platform-fragile (`Mode` type
  differs linux uint32 / darwin uint16). Mitigation: tests obtain a real
  `unix.Stat_t` via `unix.Fstat` and only increment `Uid` (uint32 on both
  platforms); no root/sudo required.
- PM-3: Changing the UID error text could break existing assertions.
  Mitigation: no existing test asserts the UID message; the new message
  retains the `owned by uid`/`unsafe` prefix.
- PM-4: Recommending automatic ownership repair would weaken the safe-open.
  Mitigation: guidance names only the two supported paths (same execution
  mode, or a separate `settings.log_path`) and performs no chown/chmod/delete.

### Changes (uncommitted)

- `internal/cli/logfile.go`: added `logOwnershipGuidance` + `logOwnershipError`;
  the two UID-mismatch errors now include the path, actual owner UID, expected
  UID, and recovery guidance. No check weakened; no behavior change.
- `internal/cli/logfile_test.go`: added `statPath`/`ownerUID` helpers and four
  regression tests (first-run creation ownership/modes, foreign-owner dir/file
  rejection, concurrent creation race safety).
- `docs/architecture.md`, `docs/advanced-port-configuration.md`: documented
  the real-UID ownership model, per-mode recovery, and the non-POSIX
  filesystem limitation.

### Verification evidence

- `gofmt -l` clean; `go vet ./...` pass; `go build ./...` pass.
- `go test -race -count=1 ./internal/...` all `ok` (22 cli tests incl. 4 new).
- `golangci-lint run ./...` (v2.15.0) 0 issues.
- Cross-compile linux/darwin amd64/arm64 pass.
- `git diff --check` clean.
- `bash scripts/test.sh`: module integrity + hygiene + vet + race tests +
  cross-compile + build all pass (golangci-lint/govulncheck skipped by the
  script because they are not on its PATH; golangci-lint run manually = 0
  issues; govulncheck not installed).

### Remaining limitations

- Filesystems that do not honor Unix ownership cannot satisfy a different-UID
  ownership check; the error now points the user at a native filesystem via
  `settings.log_path`. This is environmental, not a code defect.
- Intermediate ancestors may still be symlinks (unchanged, documented).

## §1n Slice 0 pre-mortem — runtime-directory isolation (2026-11-10, Devin)

### Scope

Runtime-directory isolation + secure resolution ONLY (owner-authorized). No
log migration, no `settings.log_path` change, no state-dir work, no finding
closure, beta.8 stays open.

### Approved design (three owner read-only reviews)

- `resolveRuntimeDir(create bool)`; `create=true` secure-creates+validates the
  leaf; `create=false` requires an existing validated leaf; absent →
  `ErrNoRuntimeDir` wrapping `os.ErrNotExist`; never return an uncreated
  candidate as a connectable path.
- Canonicalize ONLY the UID-correct home; reject arbitrary symlinks in
  env-provided paths; follow only root-owned absolute system aliases into
  trusted targets.
- Descriptor-relative traversal, FD pinning, post-open `Fstat`; sticky-temp
  exception; `XDG_RUNTIME_DIR` exact-`0700`; production UID fixed to
  `os.Getuid()`; injected UID only in unexported helpers/tests.
- `RootDaemonMayBeRunning` best-effort, Lstat-only, documented heuristic.
- Owner correction: Linux returns `ENOTDIR` (not `ELOOP`) for
  `O_DIRECTORY|O_NOFOLLOW` on a symlink-to-dir; the walker must handle BOTH,
  using `Lstat` to confirm a symlink before applying the alias policy; use
  `O_NOFOLLOW` (not `O_NOFILE`).

### Pre-mortem risks

- PM-A: `ENOTDIR`/`ELOOP` mishandling → symlink-to-dir treated as a plain
  non-dir error or wrongly followed. Mitigation: `Lstat` on both, alias only
  when root-owned + absolute symlink; regression tests for `ENOTDIR`.
- PM-B: absent-leaf race → client dials an attacker-created predictable path.
  Mitigation: `create=false` never returns a candidate for an absent leaf.
- PM-C: existing `0777` runtime dir accepted (`validateDirInfo` lacked a perm
  check). Mitigation: `classifyDir` enforces not-group/world-writable.
- PM-D: API ripple (`SocketPath`/`LockPath`/`PIDPath` → error returns).
  Mitigation: update every caller; preserve not-running semantics via
  `os.ErrNotExist` wrapping; do not broadly convert unsafe-path errors into
  "not running".
- PM-E: macOS `/var` alias. Mitigation: root-owned absolute alias exception;
  on-Mac runtime verification still pending (cross-compile only).

## §1o Slice 0 implementation + verification (2026-11-11, Devin)

### Changed files

- `internal/daemon/securepath.go` (new) — `ErrNoRuntimeDir`, `classifyStat`,
  `secureOpenDir`/`secureOpenDirDepth` (descriptor-relative walk from `/` with
  `O_NOFOLLOW`, FD pinning, depth cap 40), `rootAliasTarget` (root-owned
  absolute alias only in trusted-system territory), `secureEnsureLeaf`
  (openat/`mkdirat` leaf, `ELOOP`+`ENOTDIR` handling with `Fstatat
  AT_SYMLINK_NOFOLLOW` to keep the explicit ADR-003 symlink message),
  `secureTempBase` (sticky-temp/user-owned, trusted-system for uid 0),
  `xdgRuntimeDir` (exact `0700`, ownership from stat), `tempRuntimeDir`,
  `resolveRuntimeDirUID`/`resolveRuntimeDir` (production UID fixed to
  `os.Getuid()`), `runtimeFilePath`.
- `internal/daemon/securepath_test.go` (new) — policy + resolver matrix.
- `internal/daemon/lifecycle.go` — `RuntimeDir()` delegates to
  `resolveRuntimeDir(true)`; `LockPath`/`PIDPath`/`noncePath` now return
  `(string, error)`; all lifecycle helpers propagate resolution errors;
  `DaemonRunning`/`WaitForExit` map `ErrNoRuntimeDir` to no-daemon;
  `RootDaemonMayBeRunning` rewritten as documented best-effort multi-candidate
  Lstat heuristic (never connects).
- `internal/daemon/daemon.go` — `SocketPath()` returns `(string, error)`;
  `CheckRunning` treats `ErrNoRuntimeDir` as not-running and surfaces other
  resolution errors; `NewServer` no longer resolves the socket eagerly —
  `Listen` resolves it after `RuntimeDir()` creation.
- `internal/daemon/client.go` — `socketClient` resolves `SocketPath()` on
  every dial, before any connection attempt.
- `internal/cli/doctor.go` — socket check never dials an unvalidated path;
  not-exist resolution passes, other resolution errors warn.
- `internal/daemon/lifecycle_test.go`, `internal/daemon/stress_test.go` —
  signature updates; test fixtures chmod XDG bases to exact `0700`.

### Design decisions realized during implementation

- `errInvalidRuntimeBase` sentinel: fallback to the temporary runtime
  directory happens ONLY when the XDG base itself is invalid. An absent or
  unsafe XDG leaf is authoritative and never bypassed by fallback (this
  preserves the explicit symlink/`0777` refusals instead of silently using
  `/tmp`).
- `xdgRuntimeDir` checks ownership from the stat directly rather than the
  walk class, because for uid 0 a root-owned directory classifies as
  trusted-system, not user-owned; without this, root's own `/run/user/0`
  would have been rejected.
- `secureTempBase` accepts trusted-system directories for uid 0 for the same
  reason.
- `secureEnsureLeaf` distinguishes symlink from ordinary non-directory via
  `Fstatat(AT_SYMLINK_NOFOLLOW)` so the ADR-003 "is a symlink (possible
  attack)" message is preserved on both `ELOOP` and Linux `ENOTDIR`.

### Verification evidence

- `gofmt` clean on all changed files (pre-existing gofmt drift in
  `internal/cli/status.go` and `internal/dns/server.go` left untouched —
  unrelated to this slice).
- `go test -race -count=1 ./internal/...` — all packages ok.
- `go build ./...`, `go vet ./...` — clean.
- `golangci-lint run ./internal/...` (v2.15.0) — 0 issues.
- `bash scripts/test.sh` — all checks passed (6 passed, 2 skipped:
  govulncheck/golangci-lint not on PATH; golangci-lint run manually above).
- Cross-compilation: linux/arm64, darwin/amd64, darwin/arm64 all build.
  This is cross-compilation only, NOT macOS runtime verification.
- New regression coverage: `0777` existing leaf rejected; acceptable leaf
  perms accepted; XDG non-`0700` rejected; absent leaf → `ErrNoRuntimeDir`
  wrapping `os.ErrNotExist` with no usable path from `SocketPath()`;
  foreign-owned leaf (synthetic uid) rejected; symlinked leaf rejected (both
  `ELOOP`/`ENOTDIR`); user-controlled symlinks in XDG/TMPDIR rejected;
  sticky-temp child cases (symlink/foreign/`0777`/`0700`); temp fallback
  creates isolated per-UID `0700` leaf; `RootDaemonMayBeRunning` side-effect
  free. Test coverage at that point: synthetic-UID foreign-ownership policy
  tests plus ONE root-gated test (`TestRootOwnedSystemAlias`); actual
  cross-UID leaf ownership had no committed test (manual `sudo -E` E2E only).
  Corrected in §1p after the independent audit.
- End-to-end (built binary, isolated `XDG_RUNTIME_DIR`):
  - Absent leaf: `status` → "daemon is not running" (exit 1); `down` →
    "not running"; `logs` unchanged.
  - Existing leaf, no daemon: `status` → "not running".
  - `0777` leaf: `status` → explicit unsafe-permissions error, NOT
    "not running" (unsafe-path errors are not converted to not-running).
  - `doctor`: reports the resolution problem as a warning, never dials.
  - `up -d` / `status` / `down` cycle works; socket/PID/nonce removed on
    shutdown while the leaf dir + lock persist.
  - `sudo -E` with the user's `XDG_RUNTIME_DIR` preserved: root did NOT use
    the user's XDG leaf (it stayed empty); root created
    `/tmp/devtether-0` with root-owned socket/lock/PID/nonce — the per-UID
    isolation invariant holds.

### Remaining limitations

- macOS filesystem behaviors (`O_NOFOLLOW` `ELOOP`/`ENOTDIR`, `mkdirat`,
  `os/user` home resolution, `/var` alias, `$TMPDIR` perms) are verified by
  source inspection and cross-compilation only; they require on-Mac runtime
  testing before any macOS verification claim.
- Root-gated tests (root-owned alias, actual foreign ownership) skip when
  unprivileged; synthetic-UID policy tests cover the logic.
- `RootDaemonMayBeRunning` remains a best-effort heuristic (custom root
  `XDG_RUNTIME_DIR` may be missed); it never connects.
- Slice 0 is uncommitted; independent read-only audit pending. The security
  finding remains unresolved; beta.8 stays open.

## §1p Independent audit of Slice 0 + condition corrections (2026-11-11, Devin)

### Independent read-only audit (verdict: ACCEPT WITH CONDITIONS)

Audited the working-tree diff against HEAD `71e9dec` line by line
(`securepath.go`, all integration points, tests). **No confirmed production
code defect.** Verification re-executed by the auditor: `go build`, `go vet`,
`go test -race -count=1 ./internal/...` (all ok), `bash scripts/test.sh`
(6 passed, 2 skipped), `golangci-lint run ./internal/...` (0 issues).
Conditions:

1. Add a root-gated test exercising REAL filesystem ownership (chown to a
   different UID) through the production resolver.
2. Add a client-level absent-leaf no-dial regression test.
3. Correct the §1o wording that overstated root-gated ownership coverage.
4. (Optional) Explicit ELOOP coverage if meaningful without artificial
   abstractions.

### Corrections implemented (tests/docs only; no production change)

- `TestForeignOwnedLeafRejectedReal` (root-gated, `securepath_test.go`):
  creates an isolated XDG base (0700, owned by the test process), creates the
  leaf and `chown`s it to a genuinely different UID (1000, or `nobody` when run
  as uid 1000), then asserts `resolveRuntimeDir(false)` and `SocketPath()`
  reject and return an empty path. Skips cleanly when not root; no production
  UID override. **Executed as real root** via a `-race` test binary under
  `sudo`: PASS. Fixture cleanup verified (no leftovers under `/tmp` or `/`).
- `TestSocketClientAbsentLeafNoDial` (new `internal/daemon/client_test.go`):
  with the XDG leaf absent, `socketClient`'s `DialContext` returns
  `ErrNoRuntimeDir` wrapping `os.ErrNotExist` and a nil connection. Because a
  unix dial error can never carry the `ErrNoRuntimeDir` sentinel, this proves
  the resolution error — not a dial failure — is returned, i.e. no connection
  attempt occurred. No new abstraction or seam introduced.
- `TestSymlinkToFileLeafRejected` (ELOOP condition): added, but an errno probe
  on Linux 6.8 showed `O_DIRECTORY|O_NOFOLLOW` returns **ENOTDIR** for
  symlink-to-dir, symlink-to-file, and dangling symlinks alike — the ELOOP
  branch is POSIX/BSD behavior and is NOT reachable on Linux. The test
  therefore covers the symlink/non-directory disambiguation (`Fstatat
  AT_SYMLINK_NOFOLLOW`) on the ENOTDIR path, which is the Linux-reachable
  behavior; ELOOP remains covered only by code inspection and is exercised on
  macOS runtime verification (still pending). The test comment states this
  explicitly. Not claimed as ELOOP coverage.
- Docs: §1o limitation corrected; this section added; `agent_diary.md` entry
  added; `tracker.md` security task status updated.

### Verification of corrections (2026-11-11, current working tree)

Unprivileged (`ubuntu`, uid 1000):

- `gofmt -l internal/`: only the pre-existing `internal/cli/status.go` and
  `internal/dns/server.go` drift; no file touched by Slice 0 is listed.
- `go build ./...`, `go vet ./...`: clean.
- `go test -race -count=1 ./internal/...`: all packages ok (daemon 25.8s;
  root-gated tests SKIP).
- `bash scripts/test.sh`: all checks passed (6 passed, 2 skipped).
- `golangci-lint run ./internal/...` (v2.15.0): 0 issues.
- Focused unprivileged run: `TestSocketClientAbsentLeafNoDial` PASS,
  `TestSymlinkToFileLeafRejected` PASS, `TestForeignOwnedLeafRejectedReal` SKIP
  ("requires root"), `TestRootOwnedSystemAlias` SKIP.

Root (`sudo -n`, compiled `-race` daemon test binary, scoped `-test.run`):

- `TestForeignOwnedLeafRejectedReal` PASS (real chown to uid 1000 rejected,
  empty path).
- `TestRootOwnedSystemAlias` PASS.
- All other securepath/client tests PASS.
- `TestClassifyStatPolicy` and `TestUserControlledSymlinksRejected` FAIL when
  the WHOLE package is run as uid 0. This is an artifact, not a defect: those
  tests are synthetic-UID policy tests written for a non-root process (as uid
  0, "self" and "foreign" UIDs coincide, and the uid-0 temp-base exception in
  `secureTempBase` changes the expectation). They pass unprivileged (see the
  race run above) and are not part of the root-gated set. Running the package
  as root is not a supported test mode.
- Fixture cleanup verified: no `/devtether-alias-test` or
  `/tmp/devtether-foreign-owner*` left behind.

## §1q Independent full-branch integration audit (2026-11-11, Devin)

Read-only audit of the complete pushed `feature/devin` branch reviewed as one
integrated change set against `develop` — all commits after the merge base,
not only the latest. Executed on a detached worktree at the audited HEAD; no
repository modification. (§1n–§1p above cover the Slice 0 runtime-directory
slice specifically; this section is the complete-branch integration review.)

### Scope and state

- Audited branch: `feature/devin` @ `c716f033aab656f9475b22022b58dded0828c835`
  (`c716f03`).
- Base: `develop` @ `f8971178fd96abde26a2ab24a7ab3ebf00ededab`; merge base =
  `develop` HEAD. Ahead/behind: **6 ahead, 0 behind**.
- Commits reviewed: `bcb20c3` (log safe-open), `d99cfff` (UID-review docs),
  `71e9dec` (log ownership UX), `1e5f152` (Slice 0 runtime-dir isolation),
  `73a14d6` (workspace sync + `scripts/test.sh` exec bit), `c716f03` (Go
  1.27.4 bump for GO-2026-6859).
- Scope: detached log safe-open (`internal/cli/logfile.go`, `up.go`,
  `logs.go`, `logfile_test.go`), runtime-directory isolation
  (`internal/daemon/securepath.go`, `lifecycle.go`, `daemon.go`, `client.go`,
  `cli/doctor.go` + tests), combined security boundary and all callers of
  changed signatures, non-security changes (doctor help text, `go.mod`/`go.sum`,
  `x/sys` promotion, `scripts/test.sh` mode, workspace records), and
  consistency with ADR-003 / ADR-006 / architecture / engineering standards.

### Verification executed

- `gofmt -l` on changed files — clean. Pre-existing repo-wide drift
  (`internal/cli/status.go`, `internal/dns/server.go`) unchanged by this branch.
- `git diff --check` — clean.
- `go build ./...`, `go vet ./...` — clean.
- `make test` (runs `./scripts/test.sh`; tracked mode 100755 verified) —
  **8 passed, 0 skipped**: `go mod verify`, `go mod tidy`, `golangci-lint`
  v2.15.0 (0 issues), `go vet`, `govulncheck` (0 affecting code; 7
  required-module vulnerabilities not called), `go test -race -count=1 ./...`
  (all packages ok), darwin/arm64 cross-build, linux build.
- Cross-compile: linux/arm64, darwin/amd64, darwin/arm64 — all pass
  (cross-compilation only; NOT macOS runtime verification).
- Root-gated tests under `sudo -n` (compiled `-race` daemon test binary,
  scoped `-test.run`): `TestForeignOwnedLeafRejectedReal` PASS (real `chown`
  to uid 1000 rejected), `TestRootOwnedSystemAlias` PASS, all other
  securepath/client tests PASS. `TestClassifyStatPolicy` and
  `TestUserControlledSymlinksRejected` FAIL under a whole-package uid-0 run —
  the §1p documented artifact (synthetic-UID policy tests; unsupported test
  mode), not a defect.
- Built-binary E2E: `up -d` with symlinked `.logs` → explicit
  `log directory ... is a symlink (unsafe)` rejection, exit 1, no detached
  spawn, nothing written through the link; absent leaf → `status` "not
  running" exit 1, `down` idempotent exit 0, `doctor` socket check
  pass/warn correctly; `0777` leaf → explicit unsafe-permissions error
  (not "not running"); `logs` with absent file → friendly message.
- CI status: no CI runs exist for `c716f03` — `ci.yml` triggers only on
  push/PR to `main`/`develop`. The `macos-latest` test matrix exists but has
  not exercised this branch.

### Security conclusion

- Original detached-daemon log symlink/arbitrary-file-write vulnerability:
  **remediated**. Final directory and file components are descriptor-anchored
  (`openat`/`O_NOFOLLOW`) and post-open `Fstat`-validated; the same safe-open
  boundary serves `daemonize()` writes, `lastStartupError()` reads, and
  `devtether logs` reads; the log is opened before child spawn. No realistic
  path to the original arbitrary-file-write impact remains within the
  malicious-repository threat model.
- Runtime-directory isolation: **acceptable**. Per-UID leaf isolation,
  validated bases, absent leaf never returned as a connectable candidate
  (`ErrNoRuntimeDir` → not-running), unsafe-path errors propagate rather than
  degrade to "not running", client dials resolve the validated path per dial.
- Combined boundary: consistent real-UID ownership model, compatible error
  semantics, no divergent validation of the same path, no weakened fail-closed
  fallback, no stale callers, no unnecessary abstraction.

### Findings

No confirmed defects; no security finding with a credible remaining attack
path; no blocking verification gaps. Accepted limitations: intermediate
ancestors above the final log directory may be symlinks (documented boundary);
log file mode `0644` (pre-existing choice); macOS runtime filesystem behavior
verified by source review and cross-compilation only. Documentation
inconsistencies found (stale B8-1 status, Slice-0 sections misattributed as
the full-branch review, stale HEAD/commit/test counts in the tracker, missing
diary entry) were corrected in this reconciliation pass.

### Verdict

**ACCEPT WITH CONDITIONS** — all four conditions were documentation-only and
are resolved alongside this record. Outstanding separately: macOS runtime
verification (PR-time CI will exercise the `macos-latest` matrix), owner
local-run verification, owner acceptance, owner-signed squash integration.
The security finding is NOT marked owner-accepted; beta.8 remains open.

**Follow-up (2026-11-28, supersedes the outstanding-items list above, not the
verdict):** owner acceptance and integration have since occurred — the branch
was consolidated into the owner-signed commit `be6d5b6` on `develop`, and CI
(including the `macos-latest` matrix) is green on that exact commit. Owner
local-run verification of the integrated tree is not separately recorded.
See §1r.

## §1r Owner integration and baseline reconciliation (2026-11-28, Devin)

Post-integration reconciliation pass on the resumed development cycle. No
production or test code changed; this is not a new audit of implementation
correctness — it records verified repository state and supersedes the
pre-integration status in §1q without rewriting that record.

### Verified repository state

- `origin/develop` = `origin/feature/devin` =
  `be6d5b68b1704ba56e88643925094b9748c9a89f` (`be6d5b6`,
  `fix(security): harden daemon filesystem paths`), authored and GPG-signed
  by the owner 2026-11-12; GitHub reports the signature valid
  (`verified: true`).
- `be6d5b6` consolidates the six unsigned `feature/devin` commits audited in
  §1q (`bcb20c3`, `d99cfff`, `71e9dec`, `1e5f152`, `73a14d6`, `c716f03`).
  Those SHAs — and the earlier integration commits `0d9b145` and `9e1e86f` —
  are unreachable in current history: historical provenance only.
- The security remediation is therefore no longer awaiting branch
  integration. Per the acceptance convention (`docs/workspace/README.md` §2)
  the owner-signed merge into `develop` is the acceptance gate, and it has
  passed.
- CI evidence applies to the exact consolidated commit, not a superseded
  predecessor: GitHub Actions `CI` (Test ubuntu-latest, Test macos-latest,
  Lint & Module Hygiene, Security & Vulnerability) and `CodeQL` all
  `success` on `be6d5b6` (runs of 2026-11-12). For contrast, CI on the
  superseded `0d9b145` failed and on `9e1e86f` passed — neither is current.
- The `macos-latest` matrix execution is the first actual macOS runtime
  evidence for this work, closing the §1o/§1q "cross-compilation only" gap
  at CI level. Scope precision: CI runs the standard test suite; root-gated
  tests (`TestForeignOwnedLeafRejectedReal`, `TestRootOwnedSystemAlias`)
  skip without privilege, so their behavior on macOS remains unexecuted.
- Owner local-run verification of the integrated tree is not separately
  recorded.

### Re-confirmation against source at `be6d5b6` (this pass)

- `internal/cli/logfile.go`: descriptor-relative safe-open (`Openat` +
  `O_NOFOLLOW` + post-open `Fstat`; ownership, regular-file type, hard-link
  count, and permission validation) shared by `daemonize()` writes,
  `lastStartupError()` reads, and `devtether logs` reads; actionable UID
  ownership-mismatch diagnostics present.
- `internal/daemon/securepath.go`: per-UID runtime-directory isolation and
  secure resolution; clients never create missing runtime directories
  (`ErrNoRuntimeDir`); trusted root-owned system symlink aliases supported;
  `internal/daemon/client_test.go` carries the absent-leaf no-dial
  regression test.
- Portable `unix.Stat_t` test fixtures and filesystem security regression
  tests present (`logfile_test.go` 23 tests, `securepath_test.go` 16 tests).
- `go.mod`: `go 1.27.4`; `golang.org/x/sys v0.49.0` is a direct dependency.
- `scripts/test.sh` tracked mode 100755.
- `doctor` checks availability of the configured DNS bind address.

### Verification executed (this pass, Linux amd64, unprivileged)

- `make test` on `feature/devin` @ `be6d5b6`: **6 passed, 2 skipped**
  (golangci-lint and govulncheck not installed locally — environmental;
  both run in CI and pass on this commit). Root-gated tests skip.
- `git diff --check`: clean.

### Status

Integrated and CI-verified. Outstanding for beta.8 (unchanged in nature):
abnormal-case QA in final pre-release QA, the CHANGELOG beta.8 entry at the
release gate, and the remaining-work inventory in the tracker (including
the deferred D-1 IPC socket-loss recovery, recorded there 2026-11-28).
Beta.8 remains open.

## §1s Live-route initial health probe + config-fallback guidance (2026-11-28, Devin)

Owner-directed batch after the baseline reconciliation report: one bounded
initial health probe per successful live-route addition, plus correction of
the UNKNOWN footnote in config-fallback mode (§1k observation 3). Scope and
boundaries per the owner's batch brief; D-1 and the security remediation are
explicitly untouched.

### Pre-mortem (before editing)

Chosen shape: inside `handleRouteCreate`, strictly after `engine.AddRoute`
succeeds and `tracker.Register(domain, inc)` completes — allocate the
generation when the probe operation begins (`tracker.Next()`, the same
discipline as `checkAll`), run one synchronous `health.Probe` against
`127.0.0.1:<port>` under the request context, record via `Observe` only when
conclusive (non-unknown), and reflect the observation in the 201 response's
existing `status`/`lastChecked` fields instead of the hardcoded `unknown`.
No goroutine, no scheduler, no new state.

Examined failure modes:

- **Concurrent removal mid-probe:** `Unregister` tombstones the incarnation;
  the delayed `Observe` carries the retired incarnation and is rejected
  (`cur[domain] != inc`). No write against a dead route.
- **Remove→re-add mid-probe:** the replacement registers a fresh incarnation
  whose own probe allocates a later generation; the stale probe is rejected
  by incarnation (and would lose on generation regardless). Mirrors
  `TestCheckAllProbeAfterReplacementRejected`.
- **Proxy-traffic interleaving:** proxy observations allocate their
  generation at request start, so a later-started operation always wins over
  an earlier-started slower one regardless of completion order. Mirrors
  `TestCheckAllStaleProbeCannotClobber`. No incorrect supersession possible.
- **Client cancellation mid-probe:** `r.Context()` dies, `Probe` reports
  unknown, nothing is recorded — UNKNOWN semantics preserved. Registration
  is already committed and never rolled back; the client may miss the 201,
  a pre-existing property of any post-commit IPC failure, bounded here to a
  ≤200 ms window. The route remains discoverable via `routes`/`--check`.
- **Unreachable backend:** dial refusal records `offline` with the existing
  reason classification; the add still returns 201. Backend availability
  never gates registration.
- **Duplicate/invalid additions:** every rejection path (400 strict JSON /
  route validation, 409 conflict, 413 oversized) returns before `AddRoute`
  succeeds; the probe sits strictly after the success path, so no probe is
  ever initiated for a rejected addition.
- **Latency budget:** the probe is bounded by health's 200 ms probe timeout;
  the AddRoute IPC client timeout is 5 s and the daemon write timeout 15 s.
  Loopback-only dialing; no network egress. No router or tracker lock is
  held during network I/O — `Probe` writes no shared state, and `Observe`
  takes the tracker mutex only after the dial completes.
- **Ordering-discipline regression risk:** if the generation were allocated
  at probe completion instead of probe start, a slow probe could clobber a
  newer proxy observation. The implementation allocates at start; a
  channel-gated probe seam (mirroring `checkAll`'s injectable probe, nil-
  defaulted to `health.Probe` so struct-literal `Server` construction in
  existing tests is unaffected) pins this deterministically without sleeps.
- **Response contract:** `RouteResponse` gains no fields; `status` simply
  carries real data. CLI success contract (exit 0, confirmation lines)
  preserved; only the health guidance line changes, as the brief directs.
- **Non-goals respected:** no polling, no background monitoring, no retry
  scheduler, no persistence, no dependencies, no tracker refactor, no
  static-route mutation-semantics change, no IPC migration.
- **Standards/ADR check:** no new endpoint or auth surface (runs inside the
  existing nonce-gated handler; ADR-003 unaffected); fresh dialer per probe,
  no cross-request state (ADR-009); loopback-only, explicit timeouts,
  context propagated; stdlib only; SoC preserved (daemon orchestrates,
  health probes, cli renders).

**Conclusion:** fits the existing architecture without changing security or
concurrency contracts — proceed with the minimal implementation per the
brief. No material design decision requires owner review; the one judgment
call (201 response now reports the probe-derived status instead of a
hardcoded `unknown`) is recorded here for owner attention.

### Implementation + verification

Changed files (production/docs):

- `internal/daemon/daemon.go` — `Server` gains a nil-defaulted `probe` test
  seam (mirrors `checkAll`'s injectable probe); `handleRouteCreate` runs one
  bounded synchronous probe strictly after `AddRoute`+`Register` succeed,
  generation allocated at probe start, conclusive results recorded via
  `Observe` under the returned incarnation. The normalize-once cleanup
  inside the same hunk removes a duplicated `NormalizeHost` call. (The 201
  response construction was corrected during pre-push review — see below.)
- `internal/health/health.go` — adds `Tracker.ObservationFor(domain, inc)`,
  an incarnation-scoped read used by the corrected 201 response (added
  during pre-push review).
- `internal/cli/routes.go` — `printRoutes` gains a `daemonLive` parameter;
  the config-fallback footnote now states the listing is devtether.yaml-only
  and that observations require the running daemon (`devtether up`), instead
  of pointing at daemon-dependent sources unconditionally. `runRoutesAdd`
  reports the probe result (ONLINE/OFFLINE/inconclusive-UNKNOWN); `routes`
  and `routes add` help text describe the add-time probe.
- `README.md`, `docs/architecture.md` §9 — health-source documentation
  updated (four tracker sources; add-time probe).

Regression tests added:

- `internal/daemon/daemon_test.go`: `TestPostRoutesInitialProbe` (reachable
  → online in response+tracker; unreachable → offline with reason, route
  still registered), `TestPostRoutesProbesOnlyNewRoute` (pre-existing route
  stays pristine-unknown), `TestPostRoutesRejectedAddsDoNotProbe`
  (duplicate/invalid additions write nothing; a duplicate carrying a
  reachable port does not flip the original offline observation),
  `TestPostRoutesInconclusiveProbePreservesUnknown` (unknown never written),
  `TestPostRoutesDelayedProbeCannotOverwriteReplacement` (channel-gated
  remove→re-add mid-probe; stale observation rejected, replacement's online
  survives), `TestPostRoutesProbeGenerationAllocatedAtStart` (same-
  incarnation stale-generation rejection — pins the allocate-at-start
  discipline). Real loopback listeners and channel gating only; no sleeps.
  Pre-push review extended three of these to pin 201-response semantics
  (rejected/superseded/inconclusive outcomes).
- `internal/cli/routes_test.go`: `TestPrintRoutesFallbackFootnote` (fallback
  guidance accuracy; daemon-mode footnote unchanged);
  `TestRoutesAddCreatesLiveRoute` now uses a real reachable backend and pins
  the ONLINE output; new `TestRoutesAddOfflineBackend` pins OFFLINE output,
  registration survival, and immediate listing accuracy. Existing print
  tests updated for the `daemonLive` parameter.
- `internal/health/health_test.go`: `TestObservationFor` (table-driven:
  live/stale/unknown incarnation, no-observation, replaced-incarnation
  isolation).

Verification executed (Linux amd64, unprivileged, `feature/devin` @
`be6d5b6` + this batch, all uncommitted):

- Baseline before edits: `make test` 6 passed / 2 skipped (identical to the
  reconciliation-pass baseline).
- After edits: `gofmt` clean on all changed files (`gofmt -l` flags only
  pre-existing drift in `internal/cli/status.go` and `internal/dns/
  server.go`, present verbatim at `be6d5b6` and intentionally untouched as
  out of scope); `go vet ./...` clean; `go test -race` on daemon/cli/health
  green; golangci-lint v2.15.0 (CI pin) run locally — 0 issues;
  govulncheck — no vulnerabilities in reachable code; `make test`
  8 passed / 0 skipped with both tools present; `git diff --check` clean.
  (The golangci-lint binary was installed via `go install` after the
  official install script's tarball failed sha256 verification on first
  download — noted, not security-relevant: module checksum DB verified.)
- Independent re-read of the changed hunks confirmed: probe strictly after
  registration success; no router/tracker lock held during the dial; proxy
  and daemon share one tracker instance in `up.go`, so generation and
  incarnation ordering span both observation sources; all production
  `daemon.NewServer` construction leaves the seam nil (real `health.Probe`).
- Platform note: probe logic is plain loopback TCP — no platform-specific
  surface; the macOS matrix runs in CI only on push, and nothing is pushed
  per the batch boundaries, so macOS runtime evidence for this batch is
  outstanding (same state as the integrated tree per §1r). Root-gated
  security tests unaffected (no overlap with this batch).

### Pre-push review correction (2026-11-28, Devin)

Owner pre-push review asked for a focused re-examination of the 201
response when the probe observation is rejected, superseded, or
inconclusive. Three confirmed defects were found in the initial
implementation and corrected before commit:

1. **Inconclusive probe reported `lastChecked`.** `health.Probe` returns
   `StatusUnknown` with `CheckedAt` set (e.g. dial timeout — verified
   empirically that a dialer timeout satisfies
   `errors.Is(err, context.DeadlineExceeded)`, so a blackholed backend is
   inconclusive, not offline). The handler copied `CheckedAt` into the 201
   even though the observation was deliberately not recorded, so the
   response showed `status: unknown` with a `lastChecked` that a
   subsequent `GET /routes` (which reads the tracker) would not have.
2. **Superseded probe reported as current health.** When a newer
   observation (proxy traffic or `--check`) completed during the probe
   window, generation ordering rejected the probe result, but the 201 still
   reported the probe's status — contradicting the tracker's latest
   observation for the same incarnation.
3. **Rejected probe reported for a dead incarnation.** When the route was
   removed or replaced mid-probe, the 201 of the first creation still
   reported the probe's conclusive status for an incarnation that no
   longer existed.

Correction (minimal, no new synchronization): the 201 response now reads
back the tracker's current observation for the created incarnation via the
new incarnation-scoped `Tracker.ObservationFor` — the same source of truth
as `GET /routes`. Rejected, superseded, and inconclusive outcomes therefore
report `unknown` (or the newer recorded observation) with `lastChecked`
exactly matching what a listing would show. The CLI's add output was
reworded from "Initial health probe:" to "Initial health:" because the
response is the recorded health at creation time, not necessarily the raw
probe outcome. Regression coverage extended: the inconclusive test now
pins empty `lastChecked`; the replacement test pins the first 201 as
`unknown` and the replacement's 201 as `online`; the generation test pins
the 201 reporting the superseding `online` observation; new
`TestObservationFor` covers the tracker read.

Scope discipline: no change to probe timing, generation/incarnation
ordering, locks, IPC schema, or CLI exit contracts; `health.Probe`
semantics untouched (the dial-timeout → inconclusive classification is
pre-existing behavior, noted here for owner awareness only).

### Status

Implemented, pre-push-reviewed (one confirmed-defect correction applied,
see above), and locally verified; committed to `feature/devin` under
owner authorization (2026-11-28) and pushed to `origin/feature/devin`
(the `docs(workspace): reconcile beta.8 development baseline` and `fix(routes): initialize live route health on creation` commits). **Owner local-run verification PASSED
2026-11-29:** live-route health initialization, duplicate rejection,
removal and re-addition, health transitions, configuration-fallback
guidance, and ephemeral route behavior all work as expected; local
`make test` passed all checks; the implementation is accepted by the
owner. Awaiting integration decision only. The §1k observation-3 polish
item is resolved by this batch. Beta.8 remains open.

| ID | Severity | Location | Finding | Status |
|---|---|---|---|---|
| B8-1 | Low | `scripts/test.sh` | Committed mode 100644; `make test` cannot exec it. Local runs use `bash scripts/test.sh`; CI unaffected (calls `go test` directly). One-line `chmod +x` fix — tracked in tracker as separate hygiene item. | Resolved — tracked mode is now 100755 (commit `73a14d6`); `make test` executes the script directly; independent full-branch audit recorded 8 passed / 0 skipped (see §1q) |
| B8-2 | Medium | `internal/config/config.go` `validateRoutes` | Case-variant duplicate route domains passed `LoadConfig` but failed daemon startup with `ErrRouteExists` | Fixed and pushed at `20ef459` — normalized-duplicate guard via `netutil.NormalizeHost` + regression tests; see §1c |
| B8-3 | Low | `internal/router/router_test.go` | Missing direct test for create→remove→recreate→stale-incarnation removal survival | Fixed and pushed at `20ef459` — `TestEngine_StaleIncarnationCannotRemoveReplacement`; see §1c |

## §1t Pre-mortem — Runtime Listener Visibility and Daemon-Aware Diagnostics (2026-11-30, Devin)

Focused design review for the owner-approved batch, against ADR-003/ADR-007,
`docs/architecture.md`, engineering standards, and the current source tree
(`internal/daemon`, `internal/cli/{up,status,doctor}.go`, `internal/proxy`,
`internal/dns`, `internal/daemon/{lifecycle,securepath}.go`). No isolated
review subagent was spawned for this batch; this is the recorded focused
pre-mortem required before implementation.

### Verdict: **Sound to implement with the conditions below**

The batch is additive diagnostics/observability work: it reuses the existing
bind results, fallback classifier, IPC status endpoint, flock lifecycle probe,
and secure runtime-directory resolution. It does not change DNS semantics,
proxy fallback behavior, IPC authentication, lifecycle ownership, or config
schema.

### Findings and required handling

- **PM-1 (medium): listener metadata timing.** `/status` must not report YAML
  assumptions or empty fields for a successfully started daemon. The daemon
  server must receive immutable runtime info captured from the successful DNS
  and proxy binds, and it must be constructed before `ipcDaemon.Listen` so the
  data is present before IPC serves. Condition: pass `RuntimeInfo` through
  `NewServer`; do not add mutable post-start setters.
- **PM-2 (medium): config-path absolutization.** `status.ConfigPath` becomes
  absolute for identification only. Normalize once in `daemon.NewServer` with
  `filepath.Abs`; do not change `config.LoadConfig`, `resolveLogDir`, or any
  relative-path semantics. Verified `daemonize()` re-execs `up --config
  <same path>` without `chdir`, so the child resolves the same file.
- **PM-3 (high if missed): doctor must not probe ports held by the running
  daemon.** A raw bind probe against the daemon's proxy/DNS ports would
  report EADDRINUSE as if another process held them. Condition: when `/status`
  succeeds, skip bind probes and report the daemon's actual listener metadata.
- **PM-4 (medium): IPC failure classification.** `ECONNREFUSED`/`ENOENT` can
  mean stopped daemon, stale socket, unsafe runtime directory, or D-1
  socket-loss with a live flock. Condition: treat refused/missing socket as
  stopped only when `daemon.DaemonRunning()` finds no lock; keep permission,
  unsafe-directory, unresponsive-endpoint, and unexpected response/transport
  errors distinct; add no second process-discovery mechanism and no D-1
  recovery.
- **PM-5 (medium): project/config mismatch.** `doctor --config other.yaml`
  must not mix the selected project's routes/config with another daemon's
  listeners. Condition: compare absolute selected config path to
  `status.ConfigPath`; on mismatch, warn explicitly and use the daemon's live
  route table (`GET /routes`) for runtime DNS diagnostics.
- **PM-6 (low): DNS proof semantics.** Modern OSes may resolve `*.localhost`
  natively, so system resolution is not proof the embedded DNS answered. When
  the daemon runs, query the bound DNS address through a `net.Resolver` dialer
  for a registered route. When stopped, report DNS resolution as a warning
  limitation rather than a fatal check.
- **PM-7 (low): stopped-daemon proxy availability must mirror fallback policy.**
  Proxy fallback is only for permission/address-in-use and only to the fixed
  fallback port. Doctor must not call every bind error "will fall back"; it
  should check the configured port, then the fallback port when the failure is
  recoverable, and treat non-recoverable configured-bind errors as fatal.

### Verified clean / out of scope

- IPC change is additive (`omitempty` fields); existing `/status` consumers
  keep working. No nonce/auth, socket permission, or route mutation changes.
- No new dependencies, no polling/background monitoring, no IPC API refactor.
- DNS/proxy lifecycle ownership and fail-fast bind behavior are unchanged.
- All network checks remain bounded (existing IPC client timeouts plus explicit
  DNS/proxy probe timeouts).

## §1u Implementation + verification — Runtime Listener Visibility and Daemon-Aware Diagnostics (2026-11-30, Devin)

Implemented the owner-approved batch on `feature/devin` as uncommitted working-tree
changes. No commit/push/PR/branch-pointer change was made.

### What changed

- `internal/daemon/daemon.go`: added immutable `RuntimeInfo` and `NewServer`
  parameter; `configPath` is normalized once with `filepath.Abs`; `StatusResponse`
  gained additive `omitempty` fields `proxy_addr`, `dns_addr`,
  `configured_proxy_port`, `proxy_fallback_reason`.
- `internal/cli/up.go`: the IPC daemon is constructed only after DNS and proxy
  binds succeed and before `ipcDaemon.Listen`, carrying the actual `proxyAddr`,
  `dnsAddr`, `cfg.Proxy.Port`, and `classifyBindFailure(proxyServer.BindError())`.
- `internal/cli/status.go`: renders `Proxy`, `DNS`, and conditional `Fallback`
  rows; absent listener metadata renders `unknown`; no-fallback output is
  unchanged.
- `internal/cli/doctor.go`: probes `/status` once. Running daemon → reports
  actual listeners, compares absolute selected config path to `status.ConfigPath`,
  uses `GET /routes` for the live route table, and proves embedded DNS by
  querying `status.DNSAddr` through a `net.Resolver` UDP dialer. Stopped daemon →
  keeps config validation, checks configured proxy port then the fixed fallback
  only for recoverable bind failures, checks DNS bind availability, and warns
  that embedded DNS cannot be verified without a running daemon. IPC
  refused/missing socket is treated as stopped only after `daemon.DaemonRunning()`
  finds no lock; permission/unsafe/unexpected IPC failures stay distinct.
- `internal/proxy/server.go`: exported `FallbackPort = 8080` so doctor mirrors
  the existing fallback target without changing fallback behavior.
- Tests: `internal/daemon/daemon_test.go` (runtime fields, omitted metadata,
  absolute config path), `internal/cli/status_test.go` (rendering),
  `internal/cli/doctor_test.go` (stopped/unexpected IPC, permission warning,
  config mismatch, listener fallback/missing metadata, running-daemon embedded
  DNS proof, running DNS failure, stopped-daemon custom ports), and updated
  existing call sites in `internal/cli/cli_test.go`, `routes_test.go`,
  `internal/daemon/stress_test.go`.
- Docs: README "Runtime visibility", `docs/architecture.md` `/status`/CLI
  descriptions, beta.8 workspace records.

### Verification evidence

- `gofmt` on changed Go files: clean (`gofmt -d` empty).
- `go test -race ./internal/cli ./internal/daemon ./internal/proxy`: ok.
- `go vet ./...`: ok.
- `make test`: all checks passed — 6 passed, 2 skipped
  (`golangci-lint` and `govulncheck` are not installed locally; CI remains the
  lint/vulnerability gate). Unit tests inside `make test` run with `-race`.
- `git diff --check`: clean.
- Platform limitation: runtime verification was Linux only. `make test`
  cross-compiled darwin/arm64, but that is not macOS runtime verification.

### Remaining limitations / owner checks

- A daemon started before this change reports no listener metadata; `status`
  shows `unknown` and `doctor` warns rather than claiming listeners are present.
- `doctor` cannot prove embedded DNS while the daemon is stopped; it reports
  that as a warning by design.
- Owner-side manual verification should cover: `devtether up`, `devtether
  status` showing actual listeners/config path, fallback case if reproducible,
  `devtether doctor` against the running daemon, `devtether down` + `doctor`
  stopped-daemon checks, and a second config path to confirm the mismatch
  warning.

## §1v Focused correction + verification — Runtime Listener Visibility and Daemon-Aware Diagnostics (2026-11-30, Devin)

Owner review accepted the runtime metadata architecture but required one focused
correction before integration. Historical §1t/§1u are preserved; this section
supersedes only the DNS-proof mechanism and records the classification
correction.

### Corrections

- Embedded DNS proof: replaced the `net.Resolver.LookupHost` custom-dialer proof
  with a direct bounded `github.com/miekg/dns` A-record `ExchangeContext` query
  to `status.DNSAddr`. `validateEmbeddedDNSResponse` requires `RcodeSuccess`, at
  least one A answer, and every A answer to be IPv4 loopback `127.0.0.1`;
  NXDOMAIN/NODATA/wrong-IP/no-A/nil responses fail. No new dependency or
  resolver abstraction was added (`miekg/dns` was already direct).
- System DNS diagnostics: running-daemon doctor now reports `Embedded DNS` and
  `System DNS` separately. Embedded DNS failure is fatal; system resolver
  failure or non-loopback resolution is a warning because it does not block
  daemon startup. Stopped-daemon DNS verification remains warning-only.
- Failure classification: `GET /routes` failure while the daemon is running is
  now a failed `Routes` check (was warning); unsafe runtime paths and unexpected
  IPC remain failed, permission remains warning with sudo guidance, and
  held-lock/missing-socket remains unknown/failure via `daemon.DaemonRunning()`
  with no D-1 recovery.
- Workspace classification: the tracker now records the batch as a `[Chore]`
  improvement under the release's valid categories instead of `[Feature]`;
  §1t/§1u history is unchanged.

### Regression coverage

- `TestQueryEmbeddedDNS`, `TestValidateEmbeddedDNSResponse` (loopback,
  NXDOMAIN, wrong IP, no A, nil), `TestDoctorRunningDNSFailure`,
  `TestDoctorRunningListRoutesFailure`,
  `TestProbeDoctorDaemonHeldLockMissingSocket`, and
  `TestProbeDoctorDaemonUnsafeRuntimeDir`, plus the existing running/stopped/
  permission/config-mismatch/listener tests.

### Verification evidence

- `gofmt` clean; `./bin/golangci-lint run --timeout=5m ./...` reported 0 issues
  (CI-pinned v2.15.0 installed under ignored `bin/`); `make test` passed all
  checks — 8 passed, 0 skipped — including `govulncheck` v1.7.0 (0
  vulnerabilities affecting code; 7 module vulnerabilities not called),
  `go vet ./...`, `go test -race -count=1 ./...`, darwin/arm64 cross-compile,
  and linux build; `git diff --check` clean.
- Platform limitation: runtime verification was Linux only. `make test`
  cross-compiled darwin/arm64, but that is not macOS runtime verification.

### Integration state

- Owner authorized one commit `feat(cli): expose runtime listeners and improve
  daemon diagnostics` and a normal push to `origin/feature/devin` after these
  corrections. No merge to `develop`, no PR, and no beta.8 closeout.

## §1w Owner functional verification + CLI UX polish — Runtime Listener Visibility and Daemon-Aware Diagnostics (2026-11-30, Devin)

Owner-side functional verification passed for runtime listener visibility,
running/stopped daemon diagnostics, embedded and system DNS checks,
configuration mismatch detection, and fallback reporting. Owner-reported local
`make test` also passed all 8 checks with zero skips. The implementation was
accepted as functionally correct; this section records the approved focused CLI
UX polish pass that followed.

### Polish changes

- DNS diagnostics now identify the selected `.localhost` domain as a
  `representative test route` in `Embedded DNS`, `System DNS`, and stopped-mode
  DNS output, while retaining the existing single-route verification mechanism.
- Embedded DNS and system resolver messages were shortened and made parallel:
  embedded proof still queries the daemon-reported DNS listener directly, and
  system resolution remains a separate diagnostic.
- Linux setcap guidance is now optional and context-aware: it runs only for a
  stopped daemon when a configured proxy or DNS bind is privileged, says
  `not needed for unprivileged binds` otherwise, and describes setcap as
  optional remediation rather than a required fix. Privilege fallback wording no
  longer repeats the capability name when the Setcap check already carries the
  actionable command.
- Config-mismatch warnings put the selected and daemon-loaded paths on separate
  indented lines for readability with long paths.
- Doctor check/warning labels now align to a 12-column name field so
  `Embedded DNS` no longer shifts detail text relative to the other labels.
- Stopped-mode DNS output uses `System DNS` terminology consistently and states
  that embedded DNS requires a running daemon.

### Regression coverage

- Updated `TestDoctorRunningDaemon`, `TestDoctorRunningDNSFailure`,
  `TestDoctorStoppedDaemon`, and `TestPrintDoctorDaemonCheckConfigMismatch` for
  the new wording.
- Added `TestDoctorStoppedDNSCheck` for stopped-mode representative-route/system
  resolver wording and `TestPrivilegedBindsConfigured` for proxy/DNS privileged
  port detection.

### Verification evidence

- `gofmt` clean on changed Go files; `go test ./internal/cli` ok.
- Manual stopped `doctor --config` checks on Linux covered an unprivileged
  proxy/DNS config (`Setcap not needed for unprivileged binds`) and a privileged
  proxy config (optional setcap guidance plus fallback warning without duplicated
  capability wording).
- `make test` after the polish: 8 passed, 0 skipped — module verify/tidy, lint
  0 issues, vet, govulncheck no affecting vulnerabilities, `go test -race`,
  darwin/arm64 cross-compile, and linux build all passed.
- Platform limitation: runtime verification was Linux only; darwin/arm64 remains
  cross-compile evidence, not macOS runtime verification.

### Scope guard

Presentation-only: no diagnostic mechanism, security boundary, meaningful exit
semantics, runtime metadata architecture, dependency, config field, or fallback
behavior changed. Owner authorized one follow-up commit and normal push to
`origin/feature/devin`; no merge to `develop`, no PR, and no beta.8 closeout.

## §1x Final owner verification — Runtime Listener Visibility and Daemon-Aware Diagnostics (2026-11-30, Devin)

Owner-side verification of the `fix(cli): clarify doctor diagnostics output`
commit passed. At verification time, `feature/devin` and
`origin/feature/devin` were both at that commit.

The owner confirmed all running/stopped diagnostics, privileged and
unprivileged configurations, representative DNS route messaging, configuration
mismatch warnings, runtime listener visibility, and diagnostic exit behavior
work as expected. Owner-reported local `make test` passed all 8 checks with
zero skips.

The owner accepted the runtime listener visibility and daemon-aware diagnostics
improvement, including the latest UX polish. No further implementation,
polishing, or auditing is required for this batch. Beta.8 remains open; no
merge to `develop`, no PR, and no beta.8 closeout.

## §1y Dependency maintenance — Dependabot Go modules and Actions targeting (2026-11-30, Devin: SWE-2 Flash Max)

Supporting `[Chore]` batch, not an eighth primary objective.

### Dependabot PR investigation

- PR #17 (`golang.org/x/sync` 0.23.0 → 0.25.0) and PR #18 (`golang.org/x/term`
  0.46.0 → 0.48.0 with `golang.org/x/sys` 0.48.0 → 0.50.0) both target `main`.
  Each had 5 passed checks and 1 failed check: `Security & Vulnerability`.
- The failed job ran `govulncheck ./...` under Go 1.27.1 from `main`'s
  `go.mod`. It reported 13 affecting Go standard-library vulnerabilities fixed
  in Go 1.27.2/1.27.3/1.27.4, plus module findings not called by DevTether code.
  This was a stale-base/toolchain vulnerability result, not evidence that the
  proposed dependency updates were incompatible.

### Compatibility findings and changes

- Applied the compatible updates together on `feature/devin` baseline
  `52c35ff`: `golang.org/x/sync` v0.24.0 → v0.25.0,
  `golang.org/x/term` v0.47.0 → v0.48.0, and required direct
  `golang.org/x/sys` v0.49.0 → v0.50.0. `x/term v0.48.0` requires `x/sys
  v0.50.0`; all three modules declare `go 1.26.0`, compatible with the repo's
  `go 1.27.4` and local `go1.27.4`.
- Usage review: `x/sync/errgroup` is used by `internal/health`,
  `internal/cli/logs.go`, and `internal/cli/up.go`; `x/term.IsTerminal` is
  used by `internal/logger`, `internal/cli/tty.go`, and `internal/cli/up.go`;
  `x/sys/unix` is used by daemon secure-path and CLI logfile code/tests.
  Upstream diffs showed the used `errgroup` and `term.IsTerminal` APIs
  unchanged; `x/sys` changes were outside the secure-path APIs used here.
- `.github/dependabot.yml`: added `target-branch: "develop"` to both gomod and
  github-actions updates. No labels, schedules, CI checks, or security scanning
  were weakened. Dependabot's missing-label warnings on #17/#18 are repository
  label configuration warnings, not the CI failure.

### Verification evidence

- `go get golang.org/x/sync@v0.25.0 golang.org/x/term@v0.48.0
  golang.org/x/sys@v0.50.0` then `go mod tidy`; `go mod verify` passed.
- `make test`: 8 passed, 0 skipped — module verify/tidy hygiene,
  `golangci-lint` 0 issues, `go vet ./...`, `govulncheck` 0 vulnerabilities
  affecting code (7 module vulnerabilities not called), `go test -race
  -count=1 ./...`, darwin/arm64 cross-compile, and linux build.
- `git diff --check` clean. Dependency/config diff: `.github/dependabot.yml`,
  `go.mod`, `go.sum`; beta.8 workspace records were updated separately.
- Platform limitation: runtime verification was Linux only; darwin/arm64 is
  cross-compile evidence, not macOS runtime or macOS CI evidence.

### State and disposition input

- Working tree only on `feature/devin`; no commit, push, merge, PR, tag, or
  beta.8 closeout. PRs #17/#18 were not modified, closed, or merged.
- Owner disposition options after review: supersede/close #17/#18 once this
  batch is committed and pushed, or handle them separately; future Dependabot
  PRs should target `develop` under the updated config.
- Repository default branch is `main`; Dependabot's documented default-branch
  behavior means the new `target-branch: "develop"` takes effect once this
  config reaches `main` through the normal flow.

## §1z Objective 6 baseline reconciliation and pre-mortem (2026-11-30, Devin)

Objective: DNS loopback enforcement and invalid proxy-target prevention.
Baseline verified before implementation: `feature/devin` tracks
`origin/feature/devin` at `c5f8a24ba6f4fa9b47cc7ec22455f5966022dd86`, equal to
`origin/develop`. `origin/main` remains an ancestor of `origin/develop`.

### Workspace reconciliation

- `a063319`, `225b2d9`, `8afbf75`, and `c5f8a24` are reachable from both
  `origin/develop` and `origin/feature/devin`; tracker/plan states were stale
  and are corrected to the integrated state. Slice SHAs superseded by those
  commits remain historical provenance only.
- No CI/signature claim is invented: the records cite commit messages and the
  owner-verification sections already present in this report.

### Confirmed defects from source inspection

- `config.validateDNS()` is a no-op, so `dns.bind` accepts wildcard, blank-host,
  hostname, IPv6, non-loopback, malformed, service-name, and port-zero forms.
- `dns.Server.Listen` passes `cfg.Bind` directly to `net.ListenConfig.
  ListenPacket`; there is no second production validation boundary.
- Static route validation checks domain/port/duplicates only; it does not
  reject a backend port equal to `proxy.port` (default 80).
- `proxy.Server.bind` can fall back from the configured port to fixed
  `127.0.0.1:8080`; startup does not re-check static routes against the actual
  bound port before IPC/readiness/serving/health probes.
- `daemon.handleRouteCreate` validates domain/port and then mutates engine,
  tracker, and health probe without comparing the requested backend port to
  the actual proxy listener port in `RuntimeInfo.ProxyAddr`.
- Stopped-daemon doctor checks bind availability but does not fail when the
  recoverable configured-port failure would make the fixed 8080 fallback
  collide with a configured backend port.

### Credible risks / edge cases

- Configured-vs-actual port distinction is load-bearing: rejecting every
  backend port 8080 would be wrong when the proxy is not listening on 8080.
- Detached startup must fail before the readiness pipe is written so the
  parent reports the child's fatal error instead of a successful daemon.
- Missing/invalid daemon runtime proxy metadata must not silently disable
  live-route self-target protection; production `up` always supplies bind-
  derived metadata, and tests must supply explicit non-conflicting metadata.
- DNS tests currently use `127.0.0.1:0`; enforcing production bind rules
  requires replacing those fixtures with reserved explicit ports rather than
  adding a production port-zero bypass.

### Rejected hypotheses

- No DNS answer/resolution behavior change is needed or approved.
- TCP backend port equal to the UDP DNS port is not a conflict.
- No generalized proxy-loop detection, global port reservation, hostname
  resolution, IPv6 expansion, LAN exposure, or new dependency is warranted.
- Infinite proxy recursion is not claimed as demonstrated; the requirement is
  prevention of self-target registration at the validated boundaries.

### Minimal implementation plan

See `implementation_plan.md` "Objective 6 minimal design". Ownership stays at
existing boundaries: config validation for YAML/static rules, DNS listener
creation for bind policy, `up` startup sequencing for actual-bound static
rules, daemon IPC creation for live-route rules, and stopped-doctor preflight
for fallback conflict truthfulness.

Independent isolated pre-mortem session `dadcc4f95f144c5f8222201231a89110`
returned **sound to implement with conditions** against `c5f8a24`. The two
semantic conditions were resolved by the explicit owner prompt rather than a
new owner question: omitted/empty `dns.bind` preserves the
`127.0.0.1:5335` default, and config-time rejection of a backend port equal to
the configured `proxy.port` is unconditional (the actual-bound re-check still
covers fallback). The review also recommended not re-parsing `ProxyAddr` for
live-route enforcement; implementation carries an explicit immutable
`RuntimeInfo.ProxyPort` captured from the successful bind. Its doctor note —
an invalid config leaves `cfg` nil and stopped checks fall back to the default
port — is accepted because the Config check already fails doctor and the port
checks remain best-effort environment diagnostics, not config validation.

## §1aa Objective 6 implementation, verification, and independent review (2026-11-30, Devin)

Implemented on `feature/devin` baseline `c5f8a24` as one handover change:

- `internal/config`: `ValidateDNSBind` enforces literal IPv4 loopback
  `127.0.0.1:<port>` with numeric port 1–65535; `validateDNS` uses it after
  defaults. `ValidateProxyTarget` rejects backend port == proxy port;
  `validateProxyTargets` applies it to static `routes:` against configured
  `proxy.port` with deterministic sorted-domain errors.
- `internal/dns`: `Server.Listen` validates the bind before `ListenPacket`;
  non-`Listen` tests use already-bound ephemeral UDP sockets, and `Listen`
  validation is exercised directly.
- `internal/cli/up.go`: after DNS/proxy bind and before tracker registration,
  IPC listen, readiness, serving workers, or health probes, `validateBound
  ProxyTargets` rejects static routes whose backend port equals the actual
  bound proxy port parsed by `netutil.PortFromAddr`; failure closes the DNS
  packet conn and proxy listener. `RuntimeInfo.ProxyPort` carries that actual
  port.
- `internal/daemon`: `RuntimeInfo.ProxyPort` is immutable runtime metadata;
  `POST /routes` rejects `port == ProxyPort` with HTTP 400 before
  `engine.AddRoute`, tracker registration, generation allocation, or the
  initial probe, and fails closed with HTTP 500 when the port is missing or
  outside 1–65535.
- `internal/cli/doctor.go`: stopped-daemon preflight keeps bind availability
  checks and fails when the recoverable configured-port failure would make the
  fixed 8080 fallback collide with a configured backend route; running-daemon
  diagnostics still use reported runtime metadata only.
- Docs/workspace: README, PRD, architecture, advanced-port configuration,
  generated `devtether init` comments, tracker, plan, discussion, audit, and
  agent diary synchronized. Port 8080 remains valid whenever the proxy is not
  actually bound there; TCP backend ports may equal the UDP DNS port.

### Verification

- `gofmt` on changed Go files; `go test ./...`; `go test -race -count=1
  ./...`; `go vet ./...`; `go mod verify`; `git diff --check`.
- `make test`: 8 passed, 0 skipped — module verify/tidy, `golangci-lint`
  v2.15.0 0 issues, `govulncheck` v1.7.0 no affecting vulnerabilities,
  race tests, darwin/arm64 cross-compile, linux build.
- Platform limitation: runtime verification was Linux only; darwin/arm64 is
  cross-compile evidence, not macOS runtime evidence.

### Independent review

- Pre-mortem `dadcc4f95f144c5f8222201231a89110`: sound with conditions; the
  two semantic conditions were resolved by the explicit owner prompt (§1z).
- Post-implementation review `dbd956675b1648849b8bfb484705471b`: **sound with
  conditions; no confirmed code defects**. Verified DNS validation, static
  configured-port rejection, actual-bound startup sequencing/cleanup before
  tracker/IPC/readiness/serving/health, live IPC rejection before mutation,
  doctor stopped/running behavior, and absence of global 8080 reservation.
- Low findings resolved before commit: PRD wording was qualified to separate
  static configured-port checks from live actual-bound checks; this section and
  the agent-diary entry were added; `TestRunUpRejectsFallbackProxyTargetBefore
  Serving` now exercises the foreground fallback actual-bound conflict path and
  proves the fallback listener is closed on rejection. Detached startup uses
  the same `runUp` path after fork and cannot reach the readiness write because
  this failure precedes IPC/serving; a detached child-failure regression was
  added in the owner-requested correction pass (§1ab).

Owner verification and signed integration remain pending; beta.8 stays open.

## §1ab Objective 6 owner-requested correction pass (2026-11-30, Devin)

Owner preliminary source review passed subject to focused corrections. The
implementation and architecture were preserved; no dependencies, redesign,
objective-7 scope, PR, merge, or release closeout was added.

- DNS fixtures: removed reserve-close-rebind UDP port allocation. DNS `Serve`
  tests now bind `127.0.0.1:0` once and pass the already-bound `net.PacketConn`
  to `Serve`; `Listen` validation remains directly tested. Production DNS
  validation is unchanged.
- `ValidateDNSBind` rejects bracketed input such as `[127.0.0.1]:5335` before
  `net.SplitHostPort`; regression cases were added in config and DNS listener
  tests, and user docs now state bracketed forms are rejected.
- `TestRunUpRejectsFallbackProxyTargetBeforeServing` now records the DNS UDP
  port, runs `runUp` under a 5-second guard, and after the expected fallback
  conflict verifies the TCP fallback port and UDP DNS port are rebindable and
  no IPC socket path exists.
- Added `TestPostRoutesRejectsFallbackProxyTarget`: live route creation against
  the actual proxy port 8080 returns HTTP 400 before router/tracker mutation or
  health probing; the router stays empty, the tracker reports unknown, and the
  probe is not invoked.
- Added `TestDaemonizePropagatesChildStartupFailure`: the fake detached child
  writes an `Error:` startup line and exits before readiness; `daemonize`
  returns `daemon crashed during startup` with the propagated cause.

Verification: focused regression command `go test ./internal/config
./internal/dns ./internal/daemon ./internal/cli -run 'TestValidateDNSBind|
TestListenRejectsInvalidBind|TestPostRoutesRejectsFallbackProxyTarget|
TestRunUpRejectsFallbackProxyTargetBeforeServing|
TestDaemonizePropagatesChildStartupFailure' -count=1` passed; `go test -race
-count=1 ./...` passed; `go vet ./...` passed; `go mod verify` reported all
modules verified; `make test` reported 8 passed, 0 skipped (27s) with CI-pinned
`golangci-lint` v2.15.0 and `govulncheck` v1.7.0; `git diff --check` clean.
Linux runtime only; darwin/arm64 remains cross-compile evidence, not macOS
runtime evidence.

Owner verification and signed integration remain pending; beta.8 stays open.

## §1ac Objective 6 integration reconciliation (2026-11-30, Devin)

Verified repository state before objective-7 work: `origin/develop` =
`origin/feature/devin` = `8cd3a6330bfbe615ce81b12fefd3468874ac346f`; local
`feature/devin` tracks that commit with a clean tree. `origin/main` remains an
ancestor of `origin/develop`.

### Confirmed integration evidence

- Owner-tested implementation `2fd0ca2eac72b9adc959f496a2145f567238558c`
  and consolidated owner integration
  `8cd3a6330bfbe615ce81b12fefd3468874ac346f` share parent
  `c5f8a24ba6f4fa9b47cc7ec22455f5966022dd86` and have the identical tree
  `0897b8bb4896bac09d1bbd55753eeec584efecc8`; their diffs against the common
  parent are byte-identical across all 24 changed files.
- `2fd0ca2` is unsigned and is historical provenance, not the integrated
  branch commit. `8cd3a63` carries a PGP signature; GitHub commit
  verification reports `verified: true` / `reason: valid`.
- GitHub checks on `8cd3a63`: 5 passed, 0 failed, 0 pending — Lint & Module
  Hygiene, Security & Vulnerability, Analyze (go), Test (ubuntu-latest), and
  Test (macos-latest). This is CI evidence only; it is not a claim of owner
  macOS runtime verification.
- Owner acceptance QA recorded for the consolidated integration: 27 PASS /
  0 FAIL / 0 SKIP. Previous agent-side automated verification recorded in the
  commit/workspace: `make test` 8 passed, 0 skipped. Linux runtime
  verification completed; no macOS runtime verification is inferred from
  cross-compilation.

Objective 6 is therefore marked integrated. Earlier SHAs remain provenance;
historical §1z–§1ab records are unchanged. Beta.8 remains open for objective
7 and the final release gates.

## §1ad Objective 7 pre-mortem and minimal design (2026-11-30, Devin)

Baseline: `feature/devin` at `8cd3a6330bfbe615ce81b12fefd3468874ac346f` with
only objective-6 workspace reconciliation edits present. Go 1.27.4 standard
library source was inspected for `httputil.ReverseProxy`, `ProxyRequest`,
`net/http` `ResponseWriter` 1xx/101 behavior, and `http.ResponseController`.
An isolated read-only pre-mortem reviewer was commissioned; its findings are
folded into the implementation/verification record when returned.

### Confirmed findings

- `internal/proxy/handler.go` `Rewrite` calls `SetURL` + `SetXForwarded`, then
  overwrites `X-Forwarded-Host` with `netutil.NormalizeHost(r.Host)`, so the
  validated original authority's explicit port/case/trailing-dot form is lost.
- `netutil.NormalizeHost` is intentionally only a routing-key normalizer. It
  strips ports via `net.SplitHostPort` and can turn malformed authorities such
  as `app.localhost:abc` into the registered route key `app.localhost`.
- Go 1.27.4 `ReverseProxy` strips `Forwarded`, `X-Forwarded-For`,
  `X-Forwarded-Host`, and `X-Forwarded-Proto` before `Rewrite`, but not
  `X-Forwarded-Port`; an untrusted incoming value can survive today.
- `internal/proxy/middleware.go` emits access summaries as `[access]`, while
  engineering standards §6 reserve `[access]` for the future access-control
  engine and assign proxy traffic to `[proxy]`.
- Handler backend-error diagnostics are DEBUG-only, so default mode can show a
  branded 502 without the throttled route/backend/failure-category diagnostic.
- Middleware independently classifies every status >=500 as ERROR, so repeated
  proxy-generated 502s can emit an unbounded ERROR stream even when the handler
  diagnostic is throttled.
- `loggingResponseWriter.WriteHeader` treats the first call as final. Go's
  server contract allows multiple 1xx informational responses before one final
  2xx–5xx response; the wrapper would suppress the later final status.
- Upgrade/cancellation paths can complete without a final status through the
  wrapper, so the default `statusCode = 200` can fabricate a successful response
  in access logs. A hijacked 101 is not currently observed by the wrapper.
- `sanitize` removes only CR/LF and leaves other terminal control characters.

### Pre-mortem verdict and minimal design

Verdict: sound to implement with the smallest boundary-local changes below; no
ADR/architecture conflict found. Conditions: do not duplicate `NormalizeHost`,
do not trust client forwarding metadata, do not suppress backend-generated
errors, and do not change health classification.

1. `internal/netutil`: add `ValidateAuthority` for HTTP authority syntax only —
   bracketed IPv6 literal validation via `net/netip`, optional numeric port
   1–65535, no empty host/port, no bare multi-colon IPv6, and no URI/userinfo
   separators. It validates but does not normalize; routing still uses
   `NormalizeHost` once.
2. `internal/proxy/handler.go`: validate `r.Host` before normalization; store
   the normalized route key and the validated original authority in request
   context. In `Rewrite`, keep `SetURL` backend Host policy, call
   `SetXForwarded`, then set `X-Forwarded-Host` to the validated original
   authority and delete `X-Forwarded-Port`. Classify ErrorHandler failures into
   sanitized categories, emit one throttled WARN diagnostic per target/cooldown
   with raw details only at DEBUG, mark the request as proxy-generated, and
   preserve existing health observation rules.
3. `internal/proxy/middleware.go`: use `[proxy]`; track final versus
   informational status correctly; preserve implicit 200 only for real writes;
   avoid fabricated 200 when no final response exists; observe successful
   hijacked upgrades as 101 without treating failed pre-hijack 101 as success;
   downgrade only proxy-generated 5xx access summaries from ERROR to WARN;
   strip terminal control characters in `sanitize`.
4. Tests: extend `handler_test.go`/netutil tests for the authority matrix,
   spoofed/duplicate forwarding headers, backend-observed Host/method/path/
   query/body, malformed-authority 400s, default/verbose diagnostics,
   throttling/cooldown/bounded cache, backend-generated 502 observability,
   1xx/final status, upgrade success/failure, cancellation, and existing
   streaming/health regressions.
5. Docs/workspace: sync README/architecture/PRD/standards only where the
   proxy contract/logging behavior is described; record design, verification,
   and owner QA gate in the beta.8 workspace without closing objective 7.

### Implementation, verification, and post-review (2026-11-30)

Implemented on `feature/devin` from baseline `8cd3a6330bfbe615ce81b12fefd3468874ac346f`:

- `internal/netutil`: added `ValidateAuthority` for HTTP authority syntax only,
  with focused unit coverage; `NormalizeHost` remains the single routing-key
  normalizer.
- `internal/proxy/handler.go`: validates `r.Host` before normalization; carries
  normalized route key, validated original authority, target, and observation
  generation in request context. `Rewrite` keeps `SetURL`/`SetXForwarded`,
  preserves the original authority in `X-Forwarded-Host`, and deletes
  untrusted `X-Forwarded-Port`. `ErrorHandler` preserves ADR-008 abort behavior
  and health rules, classifies dial/post-connect/stream/request failures,
  emits throttled WARN diagnostics keyed by target URL with raw error details
  only at DEBUG, and marks proxy-generated 502 responses.
- `internal/proxy/middleware.go`: access summaries use `[proxy]`; final versus
  informational status is tracked without fabricating `200` for cancelled or
  aborted requests; hijacked upgrades log a neutral `DEBUG` outcome instead of
  a fabricated `101`; proxy-generated failure summaries are `DEBUG` while
  backend-generated `5xx` remain `ERROR`; `sanitize` strips terminal control
  characters from untrusted request metadata.
- Tests: new `internal/proxy/objective7_test.go` plus netutil authority tests
  cover the authority/forwarding matrix, spoofed/duplicate forwarding headers,
  malformed-authority 400s and valid-unregistered 404s, default/verbose
  diagnostics, throttling/cooldown/bounded cache/independent targets/
  concurrency, backend-generated 502 observability, informational 1xx, failed
  upgrade handling, and cancellation/streaming/health regressions remain in
  `handler_test.go`.
- Docs/workspace: README, architecture, PRD, tracker, implementation plan,
  discussion space, and agent diary synced; engineering standards already
  assign `[proxy]` and reserve `[access]`, and no ADR rewrite was needed.

Verification executed on Linux (`go1.27.4 linux/amd64`, `git 2.56.0`): `gofmt`;
`go test -race -count=1 ./...`; `go vet ./...`; `go mod verify`; `git diff
--check`; and `PATH=$HOME/go/bin:$PATH make test` with CI-pinned
`golangci-lint` v2.15.0 and `govulncheck` v1.7.0 → 8 passed / 0 skipped.
Darwin/arm64 is cross-compile evidence from `make test`, not macOS runtime
verification.

Independent post-implementation review `7f6fc038667a4e6cac58b3b8fe0c753c`
verdict: **sound**; confirmed defects: none; credible risks: none material. It
noted `ValidateAuthority` is intentionally narrower than full RFC authority
grammar (no IPvFuture/percent-encoding/non-ASCII reg-name validation), which is
acceptable for DevTether's `.localhost` routing scope and does not create a
route bypass. The reviewer independently reran verification in a temp worktree
with the same clean results.

### Focused corrections after owner preliminary review (2026-11-30)

Owner preliminary review of `e71bcaef138a9fc7063cf02ad8eb803e1acdbf77` found the
core forwarded-header implementation sound subject to focused corrections.
Applied on `feature/devin` before amendment:

- Default-mode throttling: proxy-generated failure access summaries are `DEBUG`;
  the single throttled `WARN` diagnostic remains per target URL/cooldown;
  backend-generated `5xx` remain `ERROR`; the throttle key was restored to the
  original per-target URL semantics.
- Upgrade reporting: successful hijack marks headers sent/hijacked without
  fabricating final status `101`; middleware logs a neutral `DEBUG` `→ hijacked`
  outcome; failed pre-hijack upgrades still render normal errors; ADR-008 abort
  behavior is preserved.
- Authority/log sanitization: `ValidateAuthority` rejects percent-encoded and
  non-ASCII host forms while preserving valid registered domains, case,
  trailing dots, explicit numeric ports, and well-formed unregistered hosts;
  `sanitize` now covers method/host/path/query metadata.
- Regression coverage: added bounded default-mode output counts, deterministic
  shared-target throttle coverage, backend `5xx` `ERROR`, verbose visibility,
  sanitization, implicit final `200`, no-final-response no-summary, neutral
  hijack, and retained failed-upgrade/streaming/health contracts.

Independent post-correction review `db27403243d5477697a76215de8ca979` verdict:
**sound-with-conditions**; no product-code defects. Its conditions were
test-coverage gaps (implicit final status, no-final-response logging, and a
deterministic shared-target test), addressed by the added tests. Credible risks
noted: `Hijack` uses the direct `http.Hijacker` assertion, which is safe while
`LoggingMiddleware` remains outermost over `http.Server`; and the bounded
throttle cache uses random eviction, so it is not a strict per-target guarantee
above 1024 active target URLs. Verification after corrections: `gofmt`; focused
`go test`; `PATH=$HOME/go/bin:$PATH make test` → 8 passed / 0 skipped;
`git diff --check` clean. Linux runtime only; darwin/arm64 remains
cross-compile evidence.

## UX refinement audit and approved plan (supporting task, via Devin)

Differential audit of `origin/main` (`ff7d6be`) against `origin/develop`
(`f05b76e`, == `feature/devin`) using freshly built binaries of each revision in
isolated configs/runtime dirs with controlled loopback backends. Evidence:
312 captured stdout/stderr/exit-code files under `/tmp/qa/evidence` (session
artifact, not committed).

Classified findings (A = beta.8-introduced, in scope; C = pre-existing minor,
deferred):

- **A1 (low):** `routes remove` of a static route prints the
  restart/file-not-modified fact twice (Warning + success line).
  `internal/cli/routes.go`.
- **A2 (low):** config-only `routes` UNKNOWN footnote is a ~290-character
  single paragraph shown on every daemon-less listing; it also lacked the
  "not every proxied request is conclusive" precision. `internal/cli/routes.go`.
- **A3 (low):** proxy 404 error-page hint is ~330 characters with a nested
  parenthetical and an ambiguous removed-route sentence. `internal/proxy/handler.go`.
- **C (deferred, byte-identical in main and develop):** `up` emits `\r` +
  trailing spaces after "Started"; `dnsUnavailableNotice` is dead code because
  `dnsServer.Listen` is fail-fast before `printStartupSummary`; doctor
  stopped-mode DNS warning is long but test-pinned and severity-preserving;
  `routes --check` exit 2 prints `Error: …` via generic `main.go` plumbing
  (`ExitError` is used only there) — deferred to preserve the exit-code contract.

Independent pre-mortem reviewer `devin-f5540be22a8944929bcef0011c5f03ed`
verdict: **approve-with-changes**; no missed HIGH/MEDIUM in-scope regression.
It caught two test-pin corrections (fallback footnote must keep `With the
daemon running`; 404 hint must keep the removed-route-returns-on-restart fact).
Owner approved the plan with two wording corrections: the fallback UNKNOWN
guidance must not imply every proxied request is conclusive, and the 404
guidance must state removed static routes return on restart while removed live
routes do not. Owner also directed concise readable wording over rigid test
phrasing, updating assertions where needed without weakening coverage.

Approved minimal plan (presentation strings only; no behavior, exit-code,
health, probe, doctor-severity, or proxy-transport change):

1. `internal/cli/routes.go` — shorten both UNKNOWN footnotes; drop the
   duplicated clause from the static-remove Warning (success line keeps the
   restart/file fact once).
2. `internal/proxy/handler.go` — tighten the 404 hint while retaining the
   required tokens and the static-vs-live removal semantics.

QA evidence, independent final review, owner QA script, and the single
`refactor(ux): refine CLI output and proxy error pages` commit are recorded
below as they complete.

## UX refinement QA and review record (supporting task, via Devin)

Implementation (6 files, presentation strings only; no logic, exit-code,
health, probe, doctor-severity, or proxy-transport change):
`internal/cli/routes.go`, `internal/cli/routes_test.go`,
`internal/cli/doctor.go`, `internal/proxy/handler.go`,
`internal/proxy/handler_test.go`, plus this append-only record.

Owner-directed scope addition during QA: beta.8-introduced long unbroken
prose lines were wrapped with explicit line breaks (both `routes` UNKNOWN
footnotes, `routes add` OFFLINE/UNKNOWN health lines, doctor System DNS
warning). Every test-pinned substring remains contiguous on one line. The
pre-existing `up` "Started" `\r` spinner is byte-identical in `main` and was
documented as a deferral for a future release, not changed.

Verification: `gofmt` clean; `go test -race -count=1 ./...` PASS; `go vet`
clean; `go mod verify` clean; `git diff --check` clean; `make test` 8 passed /
0 skipped using CI-pinned golangci-lint v2.15.0 and govulncheck v1.7.0.
Browser error pages verified with real HTTP + headless-Chrome CDP screenshots
(light/dark, desktop/narrow) for 404 and 502; HTML escaping via `html/template`.
Candidate E2E harness: 75 evidence files; `routes --check` exit contract
(0/1/2), TTY confirmation, and NO_COLOR/no-ANSI confirmed unchanged.

Independent final review `devin-133e557bc12e4dd9b8d00739b9861481`: APPROVE on
the initial diff and APPROVE on the line-break delta; three cosmetic
non-blocking nits (Warning pre-confirmation explicitness; two wording nits).

Owner QA harness `/tmp/qa/owner_qa.sh` executed against the candidate binary:
8 PASS / 0 FAIL / 0 SKIP (footnote wraps, add-health wrap, static-remove
dedupe, `--check` exit 2/1, 404 static-vs-live hint, doctor wrap).

Post-implementation correction (2026-12-01): the integrated UX change touched
seven files, including `internal/cli/tty.go`, and also corrected redirected
confirmation-output formatting; integration commit `7274f70` builds on original
implementation `f60dad1`. The earlier six-file count above is historical and
superseded by this note.

## Repository-wide documentation reconciliation audit (supporting task, via Devin)

Scope covered all tracked Markdown, Go comments/help, GitHub templates, script/config documentation, ADRs, architecture/engineering docs, and beta.8 workspace records. Corrections were limited to documentation, comments, CLI help/error text, and one behavior-oriented test-file rename (`objective7_test.go` → `proxy_edge_behavior_test.go`).

Confirmed corrections include README Quick Start/live-route/checksum/forwarded-header wording; SECURITY latest-release support alignment and single-contact disclosure wording; issue-template architecture pointer; PRD explicit `v2.0.0-beta.8` scope, dependency list, forwarding headers, and YAML-hot-reload clarification; engineering package/dependency/logging inventories and CGo release-vs-local wording; architecture startup order/health/throttle/future-section wording; ADR-005/006/007/009/011 objective reconciliations; config/daemon/DNS/logger comments; init DNS pointer/success wording; routes `--config`, down/logs/root help accuracy.

Deferred findings remain recorded for owner prioritization: missing CLI stderr table coverage and other functional coverage gaps, installer fail-closed checksum behavior, ADR index-date ambiguities, and full beta.8 release-workspace/tracker/CHANGELOG reconciliation. No functional logic, CLI flags/exit codes, IPC schema, routing/DNS/proxy/health/daemon behavior, dependencies, CI, or release metadata changed. Verification: `gofmt`, `git diff --check`, `PATH=$HOME/go/bin:$PATH make test` 6 passed / 2 skipped locally (golangci-lint/govulncheck unavailable), including `go mod verify`, `go mod tidy` drift check, `go vet`, `go test -race -count=1 ./...`, darwin/arm64 cross-compile, and linux build. Linux runtime only.

## Final documentation correction verification record

Owner-directed final narrow pass on the amended documentation commit: corrected add-time inconclusive-probe wording (no observation recorded, no evidence erased; the 201 reports the current incarnation observation, which may already be conclusive), middleware 1xx/101/final/hijack comment precision, the uid-0 trusted-system runtime-directory exception in ADR-003/daemon comments/`secureTempBase`, ADR-011/README non-TTY `--setcap` versus interactive-only resolver guidance, ADR-006 Linux-only capability wording, unambiguous port-8080 static-versus-live restrictions across README/PRD/architecture/ADR-005/advanced port guide, Quick Start foreground-terminal guidance, and OS-specific privileged-port guidance.

Verification for this amended tree: `gofmt`; `git diff --check`; `PATH=$HOME/.local/bin:$HOME/go/bin:$PATH make test` = 8 passed / 0 skipped, including `go mod verify`, `go mod tidy` drift check, `golangci-lint` v2.15.0 (0 issues), `govulncheck` v1.7.0 (no affecting vulnerabilities), `go vet`, `go test -race -count=1 ./...`, darwin/arm64 cross-compile, and linux build. Documentation-specific QA: inventory remained 119 tracked files / 51 Markdown / 44 Go; changed help/config-comment surfaces were checked against source; beta.8 wording remained candidate/unreleased-only; `go.mod`/`go.sum` and `CHANGELOG.md` were unchanged; the proxy test rename remained byte-identical (`R100`). Focused independent post-edit review of the 210-line correction diff returned APPROVE with no blocking findings; this record was appended after that verdict. Limitations: Linux runtime only; darwin runtime not exercised locally; owner acceptance/signed integration and owner-synchronized release-version wording remain pending.

## Governance and release-compliance audit record

Scope: `AGENTS.md`, `CONTRIBUTING.md`, accepted ADRs (especially ADR-010), `docs/engineering-standards.md`, workspace README/agent-skills, GitHub templates, CI/release workflows, `.goreleaser.yaml`, and `scripts/install.sh`/`scripts/test.sh`.

Corrections applied in this amendment: CONTRIBUTING now says CI enforces the automated checks while the full standards still require human review and architectural judgment; the PR template makes `make test` mandatory for all PRs and leaves lint/security authority with CI; the bug-report template Go example was updated to 1.27.4.

Compliance findings for owner disposition (not fixed in this documentation amendment): `docs/engineering-standards.md` requires a table-driven CLI stderr regression test for known-failing commands; no such test was found under `internal/cli` (only help/version `Execute` uses), so this is a confirmed mandatory-standard deviation requiring test implementation. Current `engineering-standards.md` contains no `internal/daemon` test exemption; the beta.7 deferred daemon-test-exemption item appears obsolete, but beta.7 tracker reconciliation remains reserved. No CLI stderr exemption exists.

Attribution/accountability: this session `devin-9c6e7e6ee45d4eb99e239bf49d111288` metadata reports selected Devin mode `swe-2-flash-max` (picker selection; runtime model not independently confirmed). Previous UX session `5cb29510a4df4d8db7964056e9fff13c` and its independent review child `133e557bc12e4dd9b8d00739b9861481` report the same selected mode. Recent commits carry `Co-Authored-By: Devin AI`; no `Signed-off-by` trailer was observed in the checked log. The owner remains the responsible human contributor; agent verification is not owner verification, and owner signed integration/DCO acceptance remains pending.

Licensing/provenance: this amendment changed no dependencies (`go.mod`/`go.sum` unchanged), added no vendored third-party code/assets, and added no license/attribution files. `go list -m all` shows the existing Go module set; beta.8 dependency maintenance `c5f8a24` updated `golang.org/x/sync` v0.25.0, `golang.org/x/term` v0.48.0, and `golang.org/x/sys` v0.50.0. License texts are not vendored; no new attribution obligation was introduced by this documentation amendment, but a full license audit remains a release-gate uncertainty if the owner requires one.

Release pipeline: CI (`ci.yml`) runs lint/security/test on Ubuntu and macOS; release (`release.yml`) requires CI and then runs GoReleaser with Syft SPDX SBOM generation and Cosign checksum signing; `.goreleaser.yaml` builds linux/darwin amd64/arm64 with `CGO_ENABLED=0`, tar.gz archives, `checksums.txt`, and signs the checksum artifact. `scripts/install.sh` verifies SHA-256 only when `sha256sum`/`shasum` exists and otherwise warns/skips, matching README's documented limitation.

Verification for this amendment: `git diff --check` clean; `PATH=$HOME/.local/bin:$HOME/go/bin:$PATH make test` = 8 passed / 0 skipped (golangci-lint v2.15.0 0 issues, govulncheck v1.7.0 no affecting vulnerabilities, `go vet`, `go test -race -count=1 ./...`, darwin/arm64 cross-compile, linux build). Changes are documentation/templates/workspace records only; no functional logic, dependencies, CI, CHANGELOG, or release metadata changed. Focused independent post-edit review of the 97-line governance delta returned APPROVE with no blocking findings.

Remaining release gates for the next session: owner verification and signed integration; CHANGELOG beta.8 entry; owner-synchronized release-version wording; final pre-release abnormal-case QA; disposition/implementation of the mandated CLI stderr regression test; artifact verification (download/checksum/SBOM/signature) and installation discovery; full tracker reconciliation remains reserved for release closeout.

## Release-preparation QA and compliance audit (2026-12-01)

Scope: final beta.8 release preparation on `feature/devin` — CHANGELOG entry dated 2026-12-01, release-facing documentation synchronization, workspace/provenance reconciliation, focused release-compliance audit, final QA, and independent release-readiness review. This preparation diff changes documentation, workspace records, and `CHANGELOG.md` only; it does not change production code, dependencies, CI, release workflow, GoReleaser config, installer behavior, or release metadata.

Baseline re-verified before edits: `HEAD` = `origin/develop` = `origin/feature/devin` = `0e15e5d296c48f4de8b1dfc65d91b497e2ee4cb8`; `origin/main` = `ff7d6be5239297ef957f4bd7722b4187f33319e9` and is an ancestor of `develop`; no `v2.0.0-beta.8` tag existed at audit time. Published `v2.0.0-beta.7` = `b7b3bf993628393dc49a694192d783741d0a97f9`; checked Go/module paths showed no beta.7-tag-to-main runtime difference.

Release-facing documentation: `CHANGELOG.md` gained `## [v2.0.0-beta.8] — 2026-12-01` covering the seven beta.8 objectives plus proportional supporting improvements, compatibility notes, and upgrade caveats. README, `docs/architecture.md`, and ADR-001 were synchronized to beta.8 as the current release; candidate/unreleased install guidance was removed. Historical workspace, `.ideas`, and portfolio-audit records were preserved.

Automated QA executed on this tree: `git diff --check` clean; `gofmt -l .` clean; `go mod verify` = all modules verified; `go vet ./...` clean; `PATH=/tmp/devtether-qa-bin:$PATH make test` = **8 passed / 0 skipped** with CI-pinned `golangci-lint` v2.15.0 (0 issues) and `govulncheck` v1.7.0 (0 affecting vulnerabilities; 7 required-module vulnerabilities reported as not called by this code). `make test` included `go mod tidy` drift check, `go test -race -count=1 ./...`, darwin/arm64 cross-compile, and linux build. Tool binaries were installed to `/tmp/devtether-qa-bin` for this run; CI remains authoritative, including macOS runtime.

Functional QA executed against a locally built beta.8 binary in isolated `XDG_RUNTIME_DIR`/`TMPDIR`/log directories with loopback backends: **24 PASS / 0 FAIL**. Covered daemon detached start/status, bound proxy/DNS listener and config-path reporting, static route listing and health, `routes --check` bounded exit contract, live route add/list/duplicate/invalid rejection, proxy forwarded-authority preservation and `X-Forwarded-Port` removal, non-TTY removal refusal, `-y` static removal, runtime-only mutation, live proxy self-target rejection, restart persistence (static route returns, live route stays gone), running/stopped `doctor` diagnostics, unsupported DNS bind rejection, static proxy self-target rejection, and unsafe log-path rejection. Streaming/WebSocket/proxy edge behavior remains covered by the race-enabled `internal/proxy`/`internal/daemon` suites; this preparation changed no production code. The QA script was transient (`/tmp/devtether_beta8_qa.sh`) and is attached to the handover rather than committed.

Release-compliance findings:

- **Confirmed mandatory-standard deviation — owner disposition required:** `docs/engineering-standards.md` requires a table-driven test that runs each command in a known-failing scenario and asserts stderr is non-empty plus the expected substring. Repo-wide search found `SilenceErrors`/`SilenceUsage` only in `internal/cli/root.go`, explicit stderr printing in `cmd/devtether/main.go`, and only help/version `Execute()` uses in `internal/cli/cli_test.go`; no mandated table-driven stderr regression test exists. The smallest suitable correction is test-only, but this release-preparation scope does not silently waive or implement it; owner disposition is required.
- The carried beta.7 `internal/daemon` test exemption is obsolete: current `docs/engineering-standards.md` contains no such exemption.
- Deferred findings remain deferred, not fixed: daemon IPC socket-loss recovery, installer fail-closed checksum behavior, additional CLI/lifecycle/platform coverage, deferred IPC API migration, GUI/traffic inspection, and future engines/Docker distribution.
- Release pipeline: `release.yml` triggers on `v*` tags, runs the CI QA workflow before the release job, and invokes GoReleaser `release --clean`; `.goreleaser.yaml` uses `CGO_ENABLED=0`, linux/darwin amd64/arm64, tar.gz archives matching `scripts/install.sh`, `checksums.txt`, SPDX SBOM via Syft, and Cosign checksum signing. `scripts/install.sh` uses GitHub `/releases/latest` and verifies SHA-256 only when `sha256sum`/`shasum` exists; it does not verify Cosign signatures. GitHub API evidence shows `v2.0.0-beta.7` is published as a non-prerelease and is the current `/releases/latest`, so the unchanged pipeline gives beta.8 the same release-selection behavior; actual tag, release, artifact, checksum, SBOM, signature, and installer verification remain owner-controlled publication gates.
- Attribution: this session's metadata reports selected Devin mode `swe-2-flash-max` (picker selection, not runtime confirmation). Prior beta.8 sessions likewise record selected mode without independent runtime-model confirmation where noted. All 12 integrated beta.8 commits were reported by the owner-side/remote inspection as validly GitHub-signature-verified; local `%G?` output is not treated as signature proof. The human owner remains responsible for correctness, security, licensing, architectural compliance, testing, and final acceptance.

Independent release-readiness review is the next gate; its verdict and any confirmed corrections are appended below before the single release-preparation commit.

### Independent release-readiness review (2026-12-01)

Independent reviewer session `1895b74ea65e47f3b5c9be438f2b3500` reviewed the final release-preparation diff and corrected functional QA script in a temporary worktree. Verdict: **BLOCKED for `v2.0.0-beta.8` tag/release/publication** because the mandated table-driven CLI stderr regression test remains absent. The reviewer confirmed the preparation diff is truthful, found no fabricated owner approval, publication, CI, or artifact-verification claims, reproduced the functional QA at 24 PASS / 0 FAIL, and verified the release pipeline/installer compatibility notes. One non-blocking workspace wording issue (`implementation_plan.md` still said live-route abnormal-case QA pending) was corrected in this record set. Publication remains blocked until the owner implements the test or formally waives/amends the standard through the proper governance path; owner verification, signed integration, promotion, tag creation, and artifact/installer verification remain pending.

## CLI stderr blocker resolution verification (2026-12-01)

Owner-authorized test-only correction: added `cmd/devtether/main_test.go`. TestMain builds the real `./cmd/devtether` binary once; table-driven subprocess cases run the actual executable entry point with isolated `XDG_RUNTIME_DIR`/`TMPDIR`/log directories and bounded deadlines, capturing stdout/stderr separately. Covered known-failing paths: `up` missing config; `status`, `routes`, `routes add`, `routes remove`, and `routes --check` daemon-absent; `routes` invalid config; `routes add` invalid port; `logs` missing log file; `init` existing config; `doctor` occupied DNS bind; `down` IPC refusal with no PID fallback; plus `TestRoutesCheckOfflineExitCode` for the `routes --check` exit-2 contract against an isolated daemon. No host daemon, DNS, sudo, or installed binary is touched; no production code or dependencies changed.

Verification: focused `go test ./cmd/devtether` PASS; sensitivity proven in a disposable worktree by removing `cmd/devtether/main.go`'s centralized stderr print — `TestCLIErrorVisibility` failed for every case with empty stderr; `gofmt`/`git diff --check` clean; `PATH=/tmp/devtether-qa-bin:$PATH make test` = **8 passed / 0 skipped** (golangci-lint v2.15.0 0 issues; govulncheck v1.7.0 no affecting vulnerabilities); functional QA rerun = **24 PASS / 0 FAIL**.

Installer/latest-release compatibility: `.goreleaser.yaml` has no `release.prerelease`/`make_latest` overrides and `.github/workflows/release.yml` runs GoReleaser v2 `release --clean`. GoReleaser v2 defaults `release.prerelease` to false; `auto` is opt-in and would mark semver-prerelease tags as GitHub prereleases, but it is not set. Published `v2.0.0-beta.7` under the same pipeline is `prerelease:false` and `/releases/latest` (verified via `gh api`), so unchanged beta.8 publication is expected to become `/releases/latest` and `scripts/install.sh` will install beta.8; owner must verify tag/release/artifact/checksum/SBOM/Cosign/installer behavior before relying on it.

Independent focused review `ea0ea58162124aa897ab5aa09f95708c` initially returned BLOCKED on a false GoReleaser prerelease claim; after the paragraph above was corrected and the TestMain temp-dir cleanup was fixed, re-review returned **APPROVE**. Non-blocking nits were the diary model qualifier (corrected) and CI/macOS runtime authority, which remains with CI/owner. Owner verification, signed integration, promotion/tag/release, and artifact/installer verification remain owner-controlled.
