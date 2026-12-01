# Changelog

All notable changes to DevTether are documented here.
This project adheres to [Semantic Versioning](https://semver.org).
Format follows [Keep a Changelog](https://keepachangelog.com).

## [v2.0.0-beta.8] — 2026-12-01

### Added
- **Live runtime routes:** `devtether routes add <domain> <port>` creates an ephemeral route on the running daemon, and `devtether routes remove <domain>` removes a static or live route without editing `devtether.yaml` or restarting. Live routes are discarded on daemon stop; removed static routes return on restart; removed live routes stay gone until re-added. Removal asks for confirmation unless `-y`/`--yes` is used, and deletion is incarnation-bound so a stale request cannot remove a replacement route.
- **Observational route health and diagnostics:** route listings show health from bounded startup checks, live-route add probes, passive proxy observations, and on-demand `devtether routes --check` (TCP reachability/latency; `UNKNOWN` is inconclusive, not offline; health never affects routing/DNS). `devtether status` reports the loaded config path, actual bound proxy/DNS listeners, and proxy fallback reason; `devtether doctor` distinguishes running, stopped, and unreachable daemon states and checks embedded DNS and system resolver resolution separately.

### Changed
- **Health model:** removed recurring background backend polling in favor of bounded startup verification, add-time probes, passive observations, and explicit checks. Probes measure TCP reachability, not HTTP application readiness, and the shared diagnostic budget may leave some routes inconclusive.
- **DNS and route-target validation:** `dns.bind` is enforced as literal IPv4 loopback `127.0.0.1:<port>` with numeric port 1–65535. Static backends cannot target the proxy listener's configured or actual bound port; live backends cannot target the actual running listener only, so port 8080 is not globally reserved.
- **Proxy request handling:** the proxy validates HTTP authority before routing, preserves the original validated authority in `X-Forwarded-Host`, removes `X-Forwarded-Port`, ignores client-supplied managed forwarding headers, distinguishes backend `5xx` responses from proxy-generated failures, throttles proxy warnings, sanitizes untrusted request metadata, preserves streaming/WebSocket/cancellation behavior, and points unknown-route 404s at the correct static/live route guidance.
- **CLI, docs, and maintenance:** clearer route/health output, doctor/status guidance, confirmation handling, repository documentation/source-comment reconciliation, expanded proxy/CLI regression coverage including CLI stderr visibility, Go toolchain 1.27.4; `x/sync` v0.25.0, `x/term` v0.48.0, `x/sys` v0.50.0; CI golangci-lint v2.15.0 and govulncheck v1.7.0; Dependabot targets `develop`.

### Fixed
- Live-route additions now receive a bounded initial health probe without gating registration; inconclusive probes do not erase existing observations.
- Proxy forwarded-authority preservation, forwarding-header trust, failure classification/logging, response-state tracking, and unknown-route guidance corrected.
- Runtime listener visibility and daemon-aware doctor diagnostics now reflect actual binds and daemon reachability.

### Security
- Per-UID runtime-directory isolation, descriptor-relative path traversal, ownership/permission checks, and fail-closed unsafe runtime paths.
- DNS bind restricted to literal IPv4 loopback; static proxy self-target prevention for configured and actual listener ports, and live self-target prevention for the actual listener.
- Detached log safe-open/reopen validates the final log directory/file components; forwarding-header/control-character hardening.

### Upgrade notes
- Runtime route changes do not modify `devtether.yaml`; edit YAML and restart for permanent static routes.
- Health indicates TCP reachability only; use application-level checks for readiness.
- Previously accepted unsupported `dns.bind` forms may now be rejected.
- Static routes cannot target the proxy listener's configured or actual port; live routes cannot target the actual running proxy listener. Port 8080 remains usable when the proxy is not actually listening there.
- Unsafe runtime/log final components can now fail closed; run with the same execution mode that owns the runtime/log directories.
- Forwarded-header behavior changed: `X-Forwarded-Host` preserves the original validated authority and `X-Forwarded-Port` is removed.

## [v2.0.0-beta.7] — 2026-09-20

### Added
- **Interactive Init Wizard:** Upgraded `devtether init` with a dynamic, OS-aware interactive wizard leveraging `golang.org/x/term` for pure-Go TTY detection.
- **Smart DNS Configuration:** The init wizard now detects and configures system DNS resolvers (`systemd-resolved`, `dnsmasq`, macOS `/etc/resolver`), gracefully skipping unsupported Linux setups.
- **Detached Daemon Mode:** Added the `-d`/`--detach` flag and `settings.daemon` configuration to safely background the DevTether process using a child-process fork with `Setsid: true`.
- **Log Management & Tailing:** Added `devtether logs -f` and `--lines`. Completely rewrote the tailing algorithm to use a fixed buffer (O(1) memory footprint matching GNU `tail`), alongside real-time log truncation polling and a decoupled `fsnotify` event loop.
- **Configuration Scaffolding:** Added a `settings:` top-level block to `devtether.yaml` for customizing the log path, background daemon behavior, and verbosity.
- **Active Diagnostics:** Added `devtether doctor` to actively scan for port 80 conflicts, missing Linux `setcap` capabilities, stale UNIX sockets, and DNS resolution integrity.
- **Lifecycle Commands:** Added `devtether status` to fetch uptime, route count, and heap allocation, alongside `devtether down` for robust IPC daemon termination.
- **Architectural Documentation:** Created `ADR-011` (Init Wizard & System Mutations). The future static-asset/GUI strategy is documented in ADR-001; the ADR index contains only documents present in the repository.

### Changed
- **Strict Fail-Fast DNS Architecture:** Enforced deterministic `127.0.0.1:5335` unprivileged loopback bindings by default. Port bind failures are now immediately fatal to the process, guaranteeing network determinism.
- **Configuration Strictness:** Hardened `.localhost` domain validation via strict regex parsing, explicitly rejecting wildcards and unsupported TLD configurations during startup.
- **UI/UX Consistency:** Cleaned up Cobra CLI help texts by suppressing default `completion` commands, removing duplicated manual lists, and dynamically adjusting `setcap` instructions based on macOS vs. Linux.
- **Documentation Integrity:** Reworked stale comments and claims, removed unsupported production-status wording, and tightened current-vs-future terminology for beta transparency.
- **Daemon Liveness Polling:** Upgraded `devtether down` to wait for lockfile release via `daemon.WaitForExit()`; the current lock probe interval is 500ms and graceful shutdown may wait for active connection draining.

### Removed
- **Silent DNS Fallback:** Removed the `:0` and `5353` fallback logic in the DNS server to enforce the strict fail-fast architecture.
- **Static Root Heuristic:** Purged the flawed, static `/tmp/devtether-0` root-daemon detection logic from the `status` command.

### Fixed
- **Graceful Shutdown Defect (Race Condition):** Fixed a severe concurrency bug where invoking `http.Server.Shutdown()` instantly returned `ErrServerClosed`, prematurely unblocking the parent `errgroup`. Re-engineered the Proxy, DNS, and IPC servers with blocking channels to genuinely honor the 5-second active proxy connection drain.
- **IPC Deadlock:** Eliminated an artificial infinite HTTP block inside the `POST /shutdown` handler that was forcing the graceful shutdown routine to hit a 10-second timeout every single time.
- **Foreground Interrupts:** Wrapped foreground `devtether up` boot sequences in `signal.NotifyContext` (`SIGINT` and `SIGTERM`) to guarantee Unix socket and lockfile cleanup upon `Ctrl+C` or System Monitor termination.
- **Status False Positives:** Implemented dynamic cross-UID detection that strictly surfaces the `sudo` root hint only upon active `EACCES` socket failures.

## [v2.0.0-beta.6] — 2026-09-12

### Added
- **AI Accountability Framework:** Introduced `ADR-010` establishing strict human liability for all AI-generated code.
- **Agent Skill Standardization:** Formally documented workflows in `docs/workspace/agent-skills/` including the "Ponytail" rule to ban over-engineering and AI slop.
- **Dynamic Theming:** Error overlays (404, 502) now adapt gracefully to the user's OS dark/light mode preference via native CSS variables.
- **Branding:** The DevTether logo is now embedded via `//go:embed` and injected safely into HTML at compile-time to maintain the single-binary architecture without DRY violations.
- **Edge Normalization:** Extracted host normalization into `internal/netutil` to centralize IPv6 brackets and trailing dot logic, fulfilling ADR-007.

### Fixed
- **Proxy Loop Protection:** The `devtether init` default configuration now avoids port 8080 to prevent proxy loopbacks on unprivileged systems.
- **Daemon IPC Masking:** Patched `devtether routes` to reliably bubble up fatal configuration errors instead of hiding them behind a false-positive daemon offline state.
- **Zombie Process Handling:** Added `signal.Stop()` to the daemon shutdown routine, ensuring subsequent `SIGINT` signals correctly force-terminate a stalled process.
- **DNS Hot Path:** Replaced string-based `dns.NewRR` resource record generation with native `&dns.A{}` struct instantiation, reducing CPU cycles under heavy load.
- **ANSI Terminal Corruption:** Adopted `golang.org/x/term` across both core logging and CLI startup sequences. Prevents ANSI color codes from bleeding into redirected logs while preserving the interactive UI.
- **Deterministic Output:** `devtether routes` now sorts domains alphabetically for consistent output across invocations.
- **CLI Configuration Override:** IPC daemon lookup is now explicitly bypassed if the `--config` flag is passed to the CLI.

## [v2.0.0-beta.5] — 2026-09-09

### Added
- **Proxy Engine:** Enabled infinite streaming (WebSockets/SSE) by replacing absolute read/write timeouts with `ReadHeaderTimeout` and `IdleTimeout`.
- **DNS Protocol:** Implemented RFC 4074 dual-stack compliance (proper `NODATA` responses for `AAAA` queries to valid routes) to prevent OS DNS cache poisoning.

### Fixed
- **Daemon Lifecycle:** Removed a dangerous IPC socket TOCTOU vulnerability by implementing atomic `Umask(0177)` creation.
- **Daemon Resilience:** Solved the fast-restart socket race condition and ensured correct bubbling of daemon permission errors (`EACCES`).
- **Proxy Security:** Enforced strict loopback network binding (`127.0.0.1`) to prevent unintended LAN exposure on fallback ports.
- **Proxy Robustness:** Added state tracking to cleanly abort proxy streams, preventing double-header mid-stream payload corruption.
- **Router Concurrency:** Sealed a severe router encapsulation data race by returning deep-copied `RouteView` structs by-value.
- **DNS Security:** Fortified the DNS engine against remote UDP DoS by wrapping query handlers in panic recovery middleware.

## [v2.0.0-beta.4] — 2026-09-07

### Added
- **Security Posture:** Hardened proxy edge routing with strict input normalization, TOCTOU safety, and contextual binding isolation.
- **Graceful Error Pages:** Introduced beautiful, informative, and structurally resilient HTML error overlays for 400, 404, and 502 proxy errors.
- **Log Rate Limiting:** Proxy error logs are now cleanly rate-limited using a bounded, O(1) random-eviction hybrid LRU/TTL cache to prevent memory leaks and noise.
- **Infrastructure:** Introduced a universally compatible standard Unix Makefile for building, testing, and installing (`~/.local/bin/devtether`).
- **Engineering Standards:** Injected 10 strict architectural rules covering edge normalization, boundary panic recovery, TOCTOU safety, streaming context, fail-fast resources, global mutation in tests, signal handler disarming, ANSI discipline, loopback isolation, and CLI error visibility.
- **Architectural Decision Records (ADR):** Created `ADR-007` (Defensive Edge Normalization) and `ADR-008` (Production Proxy Streaming). Amended `ADR-002` (DNS Design) and `ADR-003` (Security Model) to strictly enforce dual-stack loopback rules and boundary panic recovery.
- **Docs Generalization:** Replaced personal domain references with generic, universally understood architectural components (`web.localhost`, `api.localhost`, `db.localhost`) in `README.md` and `PRD.md`. Layer 1 core networking architecture finalized.

### Fixed
- **Daemon Lifecycle:** Pre-flight daemon checks now accurately detect permission errors (`EACCES`), protecting active socket lifecycles.
- **Concurrency Defenses:** Upgraded backend health checkers to strictly follow the `errgroup` concurrency standard, generating deterministic output and guaranteeing zero linear lag.
- **Proxy Resilience:** Reverse proxy outbound dials now feature strict 30-second header timeouts to eliminate zombie goroutine connections.
- **Proxy TOCTOU:** Fixed a massive Time-Of-Check to Time-Of-Use race condition in proxy request rewrites by passing strictly-resolved Context targets.
- **IPv6 Normalization:** Handled bare bracketed IPv6 literals safely in the proxy layer to prevent mapping cache misses.
- **Double Write Bugs:** Prevented header corruption during backend panics by implementing stream-aware `wroteHeader` tracking in the proxy middleware.
- **CLI UX:** CLI failures no longer endlessly spam `Usage` blocks to stdout, and tests properly route mock `os.Stdout` without creating catastrophic deadlocks.
- **DNS Trailing Dots:** The proxy now strictly trims trailing dots to mirror the DNS protocol layer format exactly.

## [v2.0.0-beta.3] — 2026-09-06

### Changed
- Refactored reverse proxy to output dynamic, HTML-based error pages instead of generic `http.Error` plain-text strings for unknown routes (404) and invalid host headers (400).
- Fixed structural CSS wrapping issues in the 502 Bad Gateway error template.
- Introduced proper `Context` injection for error templates to render fully qualified target contexts during proxy dial failures.

## [v2.0.0-beta.2] — 2026-09-04

### Added
- **New CLI Commands:** Added `version`, `--config`, and `init` commands for better user onboarding.
- **Install Script:** Added `scripts/install.sh` for one-liner curl installation with OS/architecture detection.
- **Local Dev Tools:** Added `scripts/test.sh` to seamlessly mirror CI checks locally.
- **CI/CD Pipeline:** Fully integrated GoReleaser and GitHub Actions workflows for automated cross-platform binary distribution.

### Fixed
- **DNS Server:** Resolved a critical data race during server shutdown.
- **DNS Server:** Fixed an NXDOMAIN contract violation where unmatched queries returned empty answers instead of standard errors.
- **Code Quality:** Resolved over 40+ strict linter warnings (errcheck, gosec, staticcheck, nilerr) uncovered during a deep codebase audit.
- **DRY Issues:** Consolidated duplicate error detection and version formatting logic.

### Changed
- **Documentation Overhaul:** Formally documented the **Three-Layer Master Architecture** (Networking, Process Orchestrator, Access Controls) conceptually grouping the internal 4 modular engines for a clearer mental model.
- **CI Hardening:** Upgraded to the Go 1.27.1 ecosystem and integrated `golangci-lint` as a strict gatekeeper.

## [v2.0.0-beta.1] — 2026-06-01

### Changed
- **Project renamed** from Portless to DevTether.
- **Complete architectural pivot** from monolithic orchestrator to modular 4-engine design (see [ADR-001](docs/adr/001-modular-engine-architecture.md)).
- **New `devtether.yaml` schema** — `routes:` for static routing (Engine 1). Old `services:` format is no longer supported.
- **DNS binds to `127.0.0.1:53`** by default (was `0.0.0.0:53`). Loopback-only per [ADR-003](docs/adr/003-security-model.md).
- **DNS is route-aware** — only answers for domains with active routes. Unknown `*.localhost` returns NXDOMAIN.
- **IPC socket** moved to `$XDG_RUNTIME_DIR/devtether/` with `0600` permissions (was `/tmp/` with `0777`).
- **Proxy** uses `http.Server` with configurable timeouts and graceful shutdown via `context.Context`.
- **Proxy** strips port from Host header and normalizes to lowercase before route lookup.
- **CLI** primary command is `devtether up` (alias: `start`). `list` renamed to `routes`.
- **Router** exposes `Resolver` interface for clean dependency injection into proxy and DNS.

### Removed
- Process supervisor (`internal/process/`) — Engine 2 concern, deferred to future release.
- Port manager (`internal/portman/`) — Engine 2 concern, deferred to future release.
- `devtether add` / `devtether remove` IPC commands — Engine 2 concern.
- `.local` TLD support — conflicts with mDNS (RFC 6762).

### Security
- IPC socket: `0777` → `0600`.
- Socket path: `/tmp/` → `$XDG_RUNTIME_DIR/devtether/`.
- DNS: `0.0.0.0` → `127.0.0.1` (loopback-only by default).
- Proxy: Added `ReadTimeout`, `WriteTimeout`, `IdleTimeout`.
- Proxy: Host header sanitization (strip port, lowercase, validation).

## [v1.0.0] (Legacy Portless Prototype) — 2026-05-30

### Added
- Initial prototype: monolithic daemon with coupled DNS, proxy, and orchestrator.
- This version was retired and rewritten for v2.0 due to architectural coupling issues.
