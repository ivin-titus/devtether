# Discussion Space — v2.0.0-beta.8

Release-wide discussion record. Sections distinguish approved decisions,
historical/superseded decisions, accepted trade-offs, remaining design
questions, and deferred proposals. Decision identifiers are preserved.

## Release-wide index

- Approved decisions: D1–D15 below cover live route management; the
  runtime-listener/daemon-diagnostics scope is recorded in its own section.
- Historical/superseded: D13 is superseded by D14; the earlier optional
  conditional-delete wording is superseded by mandatory `?inc=`.
- Accepted trade-offs: persistent config vs ephemeral runtime state;
  two-snapshot health reads; unbounded incarnation tombstones.
- Remaining design questions: none for objective 7; its pre-mortem/minimal
  design is recorded and implemented. Objective 6 is integrated; objective 7
  awaits owner review/verification. Design records remain in
  `implementation_plan.md` and `audit_report.md` §1z–§1ad.
- Deferred proposals: `tracker.md` Scope Discoveries.

## DNS loopback enforcement and proxy self-target prevention (authorized 2026-11-30; integrated `8cd3a63`)

Owner-authorized objective-6 decisions recorded before implementation:

- DNS `bind` is user configuration, not a resolver feature: accept only the
  literal IPv4 loopback form `127.0.0.1:<port>` with a numeric port 1–65535;
  preserve the `127.0.0.1:5335` default for omitted/empty values and explicit
  privileged ports such as 53. Do not resolve hostnames to classify them.
- Static config rejects a route backend port equal to the configured
  `proxy.port`; startup re-checks static routes against the actual bound proxy
  port because the configured port may fall back to `127.0.0.1:8080`.
- Live route creation is enforced at the daemon IPC boundary against the
  actual bound proxy port from immutable runtime metadata, before router,
  tracker, generation, or health-probe mutation.
- Port 8080 is not globally reserved: it remains valid for backends whenever
  the proxy listener is not actually bound there. TCP backend ports are
  distinct from the UDP DNS port.
- Missing/invalid daemon proxy metadata fails closed for route creation;
  test fixtures carry explicit non-conflicting runtime metadata.
- Owner-requested correction pass: bracketed IPv4/IPv6 bind forms such as
  `[127.0.0.1]:5335` are rejected explicitly; DNS `Serve` tests use already-
  bound ephemeral UDP sockets while `Listen` validation stays directly tested.
- Stopped-daemon doctor must not report a clean preflight when the applicable
  8080 fallback would collide with a configured backend; running-daemon
  doctor continues to trust only reported runtime metadata.
- Integration status (2026-11-30): objective 6 is integrated into `develop`
  at `8cd3a63`; owner acceptance QA 27 PASS / 0 FAIL / 0 SKIP; original
  `2fd0ca2` remains historical provenance. Evidence: `audit_report.md` §1ac.

## Objective 7 decisions (authorized 2026-11-30; implemented pending owner review)

- Validate the HTTP authority before normalization; malformed authorities get a
  branded `400`, while routing keeps using the normalized host key.
- Preserve the validated original authority in `X-Forwarded-Host`; do not
  invent `X-Forwarded-Port` and do not trust client-supplied forwarding
  headers. `SetURL` keeps backend `Host` policy.
- Use `[proxy]` for access summaries; proxy-generated upstream failures are
  throttled `WARN` diagnostics keyed by target URL, while their per-request
  access summaries/raw details are `DEBUG`; backend-generated `5xx` responses
  remain `ERROR`.
- Track final versus informational response status without fabricating `200`
  for cancelled/aborted requests, and report hijacked upgrades as neutral `DEBUG`
  outcomes rather than fabricated `101` statuses.
- Integration status (2026-11-30): implemented on `feature/devin`; local
  verification passed; owner review/verification and signed integration remain
  pending. Evidence: `audit_report.md` §1ad.

## Approved decisions (live route management)

Design decisions approved by the owner across five plan revisions
(rev 5, 2026-11-01). Anything not listed here is out of scope for that batch.

| # | Decision | Ruling |
|---|---|---|
| D1 | Persistence | Ephemeral, runtime-only. No YAML writes, no file watch/reload. |
| D2 | Health identity | Route incarnations — see implementation_plan §3. |
| D3 | Provenance | `RouteLive RouteType = "live"`; `serviceName = "live"`. |
| D4 | Validation | Shared `config.ValidateRoute(domain, port)`. |
| D5 | Create semantics | Strict create → 409; check+insert atomic inside `Engine`. |
| D6 | IPC shape | Flat `/routes` endpoints; no `/api/*` migration. |
| D7 | Bulk replace | Deferred. |
| D8 | Oversized body | HTTP 413. |
| D9 | `routes add` output | Show route + explicit "ephemeral — removed on daemon restart". |
| D10 | Workspace | beta.8 created after owner's beta.7 verification (Option A). |
| D11 | `routes --check` | Keep documented snapshot semantics. |
| D12 | Incarnation exposure | Internal only — **bounded exception per D15**: the sole user-facing surface is the opaque `incarnation` field in `GET /routes` responses, required for incarnation-aware deletion. Never rendered as a meaningful number in CLI text; never exposed elsewhere. |
| ~~D13~~ | DELETE on static routes (pre-mortem PM-3) | **SUPERSEDED by D14.** Original proposal: restrict IPC DELETE to live routes, 409 on static. Owner rejected — removals must work on both kinds. |
| D14 | Remove semantics (owner, 2026-11-01) | `routes remove` is runtime-only and works on BOTH static and live routes; never edits `devtether.yaml`. EVERY removal requires confirmation by default — warning tailored to route type (static: "YAML unchanged, returns after restart"; live: "ephemeral — must be re-added"). `-y`/`--yes` skips confirmation; no `--force`. Non-TTY without `-y` fails safely. Restart restores configured routes and discards live routes. Persistent change = edit `devtether.yaml`. |
| D15 | Stale-confirmation safety | Incarnation-aware deletion is REQUIRED: `DELETE /routes/{domain}?inc=N` removes only if the stored incarnation is still `N`; mismatch → 409 "route changed — re-confirm"; missing `inc` → 400 (no unconditional DELETE path exists). The CLI supplies the incarnation it confirmed (read from `GET /routes`), so confirming removal of incarnation 10 can never delete a replacement incarnation 11 created concurrently. Justified D12 exception: `RouteResponse` gains an opaque `incarnation` field used only for this check. |

## Design evolution (why the model looks this way)

- **rev 1 → 2:** `Tracker.Forget`/generation-baseline rejected — a request that
  resolves before removal but allocates its generation after re-add slips past.
  Fix: incarnation identity carried on the resolved `Target` snapshot.
- **rev 2 → 3:** cross-handler race — tracker ops from different daemon handlers
  interleave, so `Register`/`Unregister` became conditional and monotone
  (high-water mark + incarnation-scoped unregister). No nested locks.
- **rev 3 → 4:** tombstone gap — `Unregister` returning early when `cur` was
  absent never advanced `hi`, letting a delayed `Register` resurrect a removed
  incarnation. Fix: `Unregister` advances `hi` unconditionally (for non-zero
  inc); `hi` = highest incarnation ever inserted **or** removed.
- **rev 4 → 5:** zero-incarnation hole — `cur[d]` reads 0 for absent domains,
  so `Observe(d, 0, gen, o)` would pass the equality check and write to an
  unregistered domain. Explicit `inc == 0` rejects in `Observe` and `Unregister`.

## Consistency contract (owner-approved)

- Per-domain incarnation high-water mark `hi`; live registration `cur`.
- `Register(domain, inc)` admits only `inc > hi[d]` — monotone, never demotes.
- `Unregister(domain, expectedInc)` rejects 0, tombstones `hi` unconditionally,
  clears `cur/gens/obs` only when `cur[d]==expectedInc`.
- `Observe` admits non-zero `inc == cur[d]` with newer `gen` only.
- Per-handler ordering: engine mutation → tracker op carrying its incarnation.
- `RemoveRoute(domain, expectedInc)` is the sole delete path: inc required,
  returns `(inc, ok)` so `Unregister` gets the right incarnation.

## Pre-mortem outcomes (2026-11-01, isolated audit session)

Verdict: sound to implement. Folded into this workspace:
- PM-1: ADR-005 principle 4 + `routes` Long must be amended as part of the
  feature — doc updates are mandatory gates, not follow-ups.
- PM-2: `health.Target.Incarnation` plumbing required at BOTH construction
  sites (`daemon.routeTargets`, `cli/up.go startupTargets`).
- PM-3: static-DELETE gap → resolved by owner ruling D14 (supersedes D13).
- PM-4/5/6: accepted risks — unbounded `hi` tombstones (documented), inherent
  observe-drop window (code comment), `Register`/`Unregister` pairing at every
  call site (compile-enforced + tests).

## Persistent configuration vs ephemeral runtime state

`devtether.yaml` is authoritative for persistent configured routes; the
running daemon's router holds the currently active runtime state. The two
diverge only via runtime mutations — and runtime mutations NEVER write back
to YAML, so divergence always resolves at restart, back to YAML.

| Action | Effect on daemon | Effect on `devtether.yaml` | After `down && up` |
|---|---|---|---|
| `routes add app.localhost 3000` | Inserts `type:"live"` route immediately (DNS+proxy effective next request) | Never written | Route is gone |
| `routes remove app.localhost` (live) | Deletes after confirmation; 404/NXDOMAIN | Never written | N/A (route not in YAML) |
| `routes remove app.localhost` (static) | Deletes immediately after confirmation | Never written — YAML still lists it | **Route returns** unless removed from YAML |
| daemon restart | Re-loads YAML | — | YAML routes restored; live routes discarded |
| Edit `devtether.yaml` | No live reload (out of scope) | The only persistent change | Applied on next `up` |

### Confusing cases, spelled out

1. **Remove a static route, then re-add the same domain live.** Sequence:
   `remove` (confirmed; engine drops static inc10) → `add` same domain (live
   inc11). The domain is now a *live* route. On restart the YAML static entry
   is restored — the live add is discarded. This is intended: removal and
   addition are independent runtime mutations.
2. **Add live on an existing static domain.** Rejected 409 (strict create):
   the domain is occupied; first `remove` it (runtime) or edit YAML.
3. **Remove static, restart before re-adding.** Route silently returns at
   boot — exactly what the confirmation warning says.
4. **Confirmed-then-raced removal.** Prompt shows the route being removed;
   if another client re-adds the domain before the confirmed DELETE lands,
   the incarnation mismatch yields 409 and the replacement survives (D15).
5. **Non-interactive usage.** Scripts must pass `-y`; without a TTY and
   without `-y` the remove fails safe rather than guessing.

### Trade-offs and rationale

- Allowing runtime removal of static routes is a *temporary disablement*
  feature: fast to test a domain offline without editing config. The cost —
  "it comes back after restart" — is paid explicitly via the confirmation
  warning, not hidden. Live-route removal also confirms (a mis-typed domain
  is irreversible within the running daemon), with a lighter warning.
- The unconditional DELETE was dropped entirely (D15 re-evaluation): an
  unconditioned delete is exactly the unsafe path a stale confirmation or
  concurrent client could ride. Requiring `?inc=` costs one extra field
  read in the CLI and removes the whole class of accidental-replacement
  deletes; raw API callers get a clear 400 telling them to pass the
  incarnation.
- Persistence stays config-owned: one file to edit, one restart to apply.
  The daemon never writes user config (D1), so YAML remains reviewable,
  diffable, and immune to daemon-state drift.
- ~~Conditional DELETE reuses the incarnation mechanism — the only API
  surface change is an opaque `incarnation` field in `GET /routes` and an
  optional `?inc=` parameter (unconditional delete remains valid).~~
  **Superseded wording (corrected 2026-11-01):** `?inc=N` is MANDATORY for
  every DELETE caller; a missing incarnation returns 400 and no
  unconditional deletion path exists — including for live routes and raw
  API use. The mechanism is unchanged (one opaque field + one query param),
  only its optionality was dropped.

## Runtime listener visibility and daemon-aware diagnostics (approved 2026-11-30)

Owner-approved scope: make `status`/`doctor` report operational truth from the
running daemon instead of repeating YAML assumptions. Decisions recorded:

- `/status` gains additive listener/runtime fields only; existing fields and
  command behavior stay compatible. Metadata is immutable, captured from
  successful binds, and published before IPC serves.
- `configPath` is reported absolute for identification; config loading and
  relative `settings.log_path` resolution are unchanged.
- `doctor` has two truthful modes: running daemon → report actual listeners,
  live routes, embedded-DNS proof, and config-path mismatch; stopped daemon →
  pre-start environment checks with the existing proxy fallback policy.
- IPC absence is not inferred from one dial error alone: refused/missing
  socket is treated as stopped only when the existing flock probe finds no
  daemon. Permission, unsafe runtime directory, unresponsive endpoint, and
  unexpected transport/response errors remain distinct.
- No D-1 socket-loss recovery, no second process-discovery mechanism, no new
  dependencies, no polling, no proxy fallback behavior change.

## Boundaries (owner-stated)

No YAML persistence/watchers; no Engine 2/3/4 work; no `/api` prefix migration;
no unrelated refactors or new dependencies; preserve DNS, proxy, streaming,
WebSocket, IPC security, daemon lifecycle. Incarnation stays internal,
except the opaque `incarnation` field in `GET /routes` required for
incarnation-aware deletion (D15 boundary).
`feature/devin` → `develop` PR flow; owner squash-merges. No commit/push/merge
or tracker completion without owner approval.

## Release preparation authorization (2026-12-01)

Owner authorized the final beta.8 release-preparation batch: CHANGELOG entry dated 2026-12-01, release-facing version synchronization, workspace/provenance reconciliation, focused release-compliance audit, final QA, independent review, and one `chore(release): prepare v2.0.0-beta.8` commit pushed to `feature/devin`.

Operational records distinguish implemented, agent-verified, owner-verified, signed-integrated, release-prepared, and published/artifact-verified states. Publication, tagging, main promotion, PR creation, and owner acceptance gates remain owner-controlled and are not claimed by this record.
