# DevTether Engineering Standards

This document defines the code quality standards that **all contributions** must
follow. These are mandatory project standards. Some are enforced automatically by CI/local tooling; others require human review and architectural judgment.

Read this before writing your first line of code.

---

## Core Principles

### 1. Match High-Quality Go Infrastructure Practices

The codebase follows patterns found in resilient Go infrastructure (Kubernetes,
etcd, CoreDNS): clean interfaces, explicit error handling, `errgroup`-based
lifecycle management, and documented ADRs. New code must match this bar.

### 2. No AI Slop & Mandatory Auditing

No boilerplate-heavy, over-abstracted, or "just in case" code. Every function,
type, and file must earn its existence. If it doesn't solve a concrete problem,
it doesn't ship.

**AI Liability:** We welcome AI-assisted contributions, but per [ADR-010](adr/010-ai-contribution-liability.md), the human developer bears 100% liability for the code. You must rigorously audit all AI outputs against these standards before pushing. "The AI generated it" is an unacceptable excuse for failing CI or breaking architectural boundaries.

### 3. No Patchwork

Don't bolt on quick fixes that create technical debt. If a fix requires touching
3 files with band-aids, step back and find the proper abstraction.

### 4. No Overengineering

Don't build abstractions for problems that don't exist yet. Don't add config
options nobody asked for. Don't create interfaces with one implementation. Write
the simplest correct solution.

### 5. The Balance

Write code that a Kubernetes contributor would review and approve — not
impressed by cleverness, but by clarity, correctness, and restraint.

---

## DRY (Don't Repeat Yourself)

- **No duplicate logic across files.** If the same pattern appears in 2+ places,
  extract it into a shared package. Example: network error detection must live in
  one place, not be reimplemented differently in `proxy/` and `dns/`.
- **No duplicate constants or format strings.** Version templates, default values,
  and error messages must be defined once and referenced everywhere else.
- **DRY does NOT mean premature abstraction.** Two lines that look similar but
  serve different purposes are fine. DRY applies to **logic and intent**, not
  surface syntax.
- **Static Asset Embedding:** When serving embedded UI assets (HTML, PNGs) from the Go binary via `//go:embed`, never duplicate raw Base64 strings in HTML. Encode the asset at `init()`, and use `strings.ReplaceAll` to burn it directly into the raw HTML string *before* calling `template.Parse()`. This guarantees zero runtime payload passing and strictly enforces DRY.

---

## Separation of Concerns (SoC)

- **One responsibility per file.** A CLI command file handles flag parsing and
  output formatting — not server lifecycle, not data transformation. If a
  function does 3 things, it should call 3 separate functions.
- **Package boundaries are API contracts.** Each `internal/` package owns one
  domain:

  | Package | Owns |
  |---|---|
  | `config` | YAML parsing, schema validation, defaults |
  | `router` | In-memory routing table, domain → target resolution |
  | `dns` | DNS protocol handling, A record responses |
  | `proxy` | HTTP reverse proxying, Host header routing |
  | `health` | Incarnation-scoped backend reachability observations |
  | `netutil` | Host/authority normalization and network error classification |
  | `daemon` | Unix socket IPC, CLI ↔ daemon communication |
  | `cli` | Flag parsing, user-facing output, error formatting |
  | `logger` | Structured logging (slog), log filtering, error tracing |

  Don't leak responsibilities across boundaries.
- **CLI is a thin layer.** Commands should parse flags, call domain logic, format
  output, and return errors. Business logic does not belong in `internal/cli/`.

---

## Error Handling

- **Use `errors.Is` / `errors.As` for wrapped errors.** Never use
  `os.IsNotExist` or direct `==` comparison on potentially wrapped errors.
  `fmt.Errorf("...: %w", err)` wraps errors — only `errors.Is` unwraps them.
- **No string-matching on error messages for control flow.** Use typed error
  checks (`errors.As(err, &opErr)`, `syscall.EACCES`). Error message text can
  change between Go versions and OS locales.
- **Cobra commands use `RunE`, not `Run` + `log.Fatalf`.** `log.Fatalf` kills
  the process, bypasses Cobra error handling, prevents testing, and exits with
  code 2 instead of 1. Return errors and let Cobra handle them.
- **Deterministic output.** Map iteration in Go is random. Any output (CLI
  tables, JSON API responses, log lines) derived from maps must be sorted before
  rendering.
- **Errors are for callers; logs are for operators.** Return errors up the call
  stack with context (`fmt.Errorf("dns: failed to bind: %w", err)`). Only log at
  the point where you handle the error — never log and return.
- **CLI Error Visibility.** Every command's `RunE` error must be visible on stderr before the process exits. `cobra.Command{SilenceErrors: true}` MUST be paired with explicit error printing at the call site.
  - **Enforcement:** A table-driven test that runs each command in a known-failing scenario and asserts stderr is non-empty and contains the expected substring — not just that `Execute()` returned non-nil.

---

## Concurrency

- **Race detector is mandatory.** All tests run with `-race`. Any data race is
  a P0 bug that blocks release.
- **Protect shared state.** If a field is accessed from multiple goroutines, it
  must be protected by a `sync.Mutex`, `sync.RWMutex`, or atomic operation.
  Document the locking invariant in a comment.
- **Context must be propagated.** HTTP clients, dialers, and long-running
  operations must accept and respect `context.Context` for cancellation and
  timeouts. Never ignore a context parameter.
- **Prefer `errgroup` for goroutine lifecycle.** The codebase already uses
  `errgroup` in `up.go`. New concurrent work should follow the same pattern:
  launch goroutines via `g.Go()`, return errors, and let the group coordinate
  shutdown.
- **Panic Recovery in Boundaries:** Any goroutine spawned to handle untrusted, external UDP or TCP payloads (e.g., DNS listeners, Proxy connections) MUST wrap its handler logic in a `defer recover()` block. 
  - Recovery alone is necessary but not sufficient. Any lock acquired inside a boundary handler MUST be released via `defer mu.Unlock()` immediately after `Lock()` — never conditionally, never after other logic — so a recovered panic cannot leave shared state permanently locked. 
  - The recovered log line must include `runtime/debug.Stack()`.
- **Signal Handlers Must Disarm After First Use:** Any goroutine using `signal.Notify` for graceful shutdown must call `signal.Stop()` once the shutdown sequence begins, so a second signal falls through to the OS default (immediate termination) instead of being silently absorbed by a channel nobody reads anymore.

---

## Testing

- **All new code ships with tests.** No exceptions. If a function is worth
  writing, it's worth testing.
- **Bug fixes must include regression tests.** A fix without a test that proves
  the bug existed is incomplete — it can silently regress.
- **Table-driven tests.** Follow the existing pattern in
  [config_test.go](../internal/config/config_test.go) and
  [router_test.go](../internal/router/router_test.go): define test cases as
  `[]struct{ name, input, want, wantErr }` and iterate with `t.Run`.
- **Use `t.Helper()`, `t.TempDir()`, `t.Cleanup()`.** These are standard Go
  test utilities. Don't reinvent temp file management.
- **Test Modules & Structure.** Isolate tests logically. Use separate test files
  for distinct components (`server_test.go`, `config_test.go`). Ensure edge
  cases, invalid inputs, and concurrency paths are thoroughly covered.
- **Ephemeral ports for network tests.** Never hardcode ports. Bind to `:0`
  and let the kernel assign an available port. Use `t.Cleanup()` to close
  listeners.
- **No Unguarded Global State Mutation in Tests:** Tests must not reassign package-level globals (`os.Stdout`, `os.Stderr`, env vars) without an unconditional `defer`-based restore registered *before* the code under test runs, so a panic mid-test can't corrupt global state for every subsequent test in the same process. Prefer passing an `io.Writer` into the code under test over reassigning globals, wherever the code allows it.

## 5. Networking & Boundaries

- **Defensive Edge Normalization:** Host/domain normalization MUST live in exactly one function per direction (e.g., `internal/netutil.NormalizeHost`), imported by every producer and every consumer of routing-table keys — not reimplemented per-package. This function must handle, in order:
  1. Strip a `[...]` IPv6 literal only when both the leading `[` and trailing `]` are present (`strings.HasPrefix(s, "[") && strings.HasSuffix(s, "]")`). Never use a blanket character-class `strings.Trim`.
  2. Strip the port via `net.SplitHostPort`, falling back to the original string only when it reports a confirmed `*net.AddrError` for a missing port or too many colons (the bare-IPv6 case); other split failures invalidate the host.
  3. Strip a trailing FQDN dot.
  4. Lowercase.
  - Normalization is not HTTP authority validation. The proxy must call `netutil.ValidateAuthority` before `NormalizeHost`; `NormalizeHost` alone does not make an arbitrary Host header safe to route.
  - **Any PR that adds a second implementation of this logic is a standards violation.**
- **Robust Streaming & Context Integrity:** DevTether must operate as a resilient reverse proxy, supporting modern continuous-connection protocols (SSE, WebSockets, GraphQL subscriptions).
  1. Any HTTP middleware that intercepts a `http.ResponseWriter` must distinguish informational `1xx` responses (except `101`), a committed final response, and a successful hijack. Informational headers do not commit the final response; before the final response is committed the proxy may still return its branded error response, but once the final status/body has started a downstream error MUST abort with `panic(http.ErrAbortHandler)` rather than writing fallback headers/body. A successful hijack transfers ownership to the protocol handler and is reported as a neutral outcome, not a fabricated final status.
  2. Resolution logic must only occur once per request; inject the resolved target into `context.Context` in `ServeHTTP` and read it everywhere downstream, including inside `Rewrite`.
- **No Implicit-Timeout Network Primitives:** Any `http.Client`, `http.Transport`, or `net.Dialer` constructed anywhere in this codebase must set explicit non-zero timeouts (dial, response-header-wait, and TLS handshake where applicable). Never rely on Go's zero-value/infinite defaults.

## 6. Logging Namespace Boundaries

To maintain strict Separation of Concerns and reduce cognitive overload, all logs must be prefixed with a `[tag]` that maps directly to the isolated engine emitting it:

- `[dns]`: Emitted strictly by `internal/dns` (DNS server lifecycle and request diagnostics).
- `[proxy]`: Emitted strictly by `internal/proxy` (HTTP Reverse Proxy core, including raw `dial tcp` traces).
- `[access]`: Reserved for the future access-control/traffic layer; it is not a current beta namespace.
- `[daemon]`: Emitted by `internal/daemon` (IPC Unix socket server).
- `[route]`: Emitted by `internal/router` and the one-shot route health check in `up.go` (Global routing state changes).
- `[init]`: Emitted by the `devtether init` wizard for setup diagnostics.
- `[doctor]`: Emitted by `devtether doctor` diagnostics.
- `[devtether]`: Top-level CLI orchestration logs.

Never cross these boundaries (e.g., the `router` package should never emit a `[proxy]` log).

## 7. Test Coverage Strategy

Test coverage is uneven; packages should not be described as untested when tests already exist.

- **`internal/cli`**: Focused command/helper tests exist; broader end-to-end CLI coverage remains useful.
- **`internal/proxy`**: Core behavior is covered, but broader `httptest.Server` integration tests remain useful.
- **`internal/daemon`**: Lifecycle/state tests exist; additional OS-specific edge coverage can still be added.
- **`internal/netutil`**: Unit tests exist; expand coverage as normalization behavior grows.

---

## Dependencies

- **Pure Go dependencies only.** DevTether must not add CGo dependencies. This
  is codified in [ADR-006](adr/006-platform-support-and-cgo-policy.md).
  Release builds set `CGO_ENABLED=0` (see `.goreleaser.yaml`); local
  `go build`/`make build` use the Go toolchain default unless `CGO_ENABLED=0`
  is set explicitly.
- **Minimal dependency surface.** Every new `require` in `go.mod` must be
  justified. Prefer stdlib over third-party when the stdlib solution is
  reasonable. The current direct dependency surface is intentionally small:
  - `github.com/fsnotify/fsnotify` — efficient filesystem-event monitoring for `devtether logs -f`
  - `github.com/miekg/dns` — DNS protocol (stdlib has no DNS server)
  - `github.com/spf13/cobra` — CLI framework (industry standard)
  - `golang.org/x/sync` — errgroup
  - `golang.org/x/sys` — Unix-specific primitives without CGo
  - `golang.org/x/term` — TTY detection and terminal handling
  - `gopkg.in/yaml.v3` — YAML parsing

- **Verify before build.** `go mod verify` runs both locally and in CI.
  Binaries are never built from unverified dependencies.
- **Vulnerability scanning.** `govulncheck` and `gosec` run on every PR.

---

## Naming & Exports

- **Unexported by default.** Only export types, functions, and variables that
  are part of the package's public API. If it's only used within the package,
  it's unexported (lowercase).
- **File names match content.** `version.go` contains version logic. `init.go`
  contains the init command. No grab-bag files like `utils.go` or `helpers.go`.
- **Package names are singular nouns.** `config`, `router`, `proxy`, `daemon` —
  not `configs`, `routers`, `proxies`.
- **Godoc on all exported symbols.** Every exported function, type, and constant
  must have a doc comment starting with its name.
- **Permanent Terminology Only.** Never use ephemeral sprint/release terminology (e.g., "Phase 1", "Phase 2") in code comments, godocs, or public-facing documentation (like ADRs or `architecture.md`). "Phase" terminology is strictly scoped to `docs/workspace/` (ephemeral release planning). Use permanent architectural terms instead, such as "Engine 1", "Layer 1", "DNS Engine", or "Proxy Layer".

---

## Logging

- **Prefix-based structured logging.** All log lines use `[component]` prefixes:
  `[dns]`, `[proxy]`, `[daemon]`, `[route]`, `[init]`, `[doctor]`, `[devtether]`.
  `[access]` is reserved for a future traffic layer. This is the existing
  convention — maintain it.
- **Log at the right level.** `log.Printf` for informational, `log.Fatalf` only
  in `main()` (never in library code). In library packages, return errors
  instead of logging.
- **Don't log and return.** Either log the error and handle it, or wrap it and
  return it. Doing both creates duplicate log lines.
- **ANSI Discipline:** Core logging pipelines and internal formatters MUST NEVER hardcode ANSI escape characters. If colors are desired for CLI UX, they must be applied dynamically at the presentation layer (e.g., `cmd/devtether/`), and they must strictly respect non-TTY execution and standard `NO_COLOR` environment variables.
  - **Enforcement:** Use `golang.org/x/term.IsTerminal(int(os.Stdout.Fd()))` (pure Go, no cgo, consistent with ADR-006) as the primary TTY check, with `NO_COLOR` as an explicit override.

---

## Security

- **Restrictive permissions by default.** Unix sockets use `0600`, socket
  directories use `0700`. Config files use `0644`.
- **Strict Loopback Bindings & Least Privilege:** Binding to `""` or `":port"` is strictly forbidden. Network servers (DNS, Proxy, Orchestrator ports) MUST explicitly bind to `127.0.0.1:<port>` to enforce hard loopback isolation.
  - *Future Context:* When Engine 3 (Network Sharing) is implemented, binding to `0.0.0.0` will be permitted ONLY as an explicit, temporary opt-in (e.g., `--lan` flag), and must rigorously follow the principle of least privilege.
  - *ADR-002 Coupling:* This binding rule is coupled to ADR-002's decision to answer only `A` records for managed domains. If DNS `AAAA` support is ever added, the proxy and DNS server MUST bind `::1` as well, in the same change.
- **Fail-Fast Resource Acquisition Ordering:** Cheap, likely-to-fail conflict checks (existing daemon, existing lock file, existing PID) must run *before* claiming OS-level resources (port binds, file creates). Do not bind ports and then discover a conflict — discover the conflict first.
- **No hardcoded secrets or credentials.** This includes test fixtures.
  Use environment variables or file paths.
- **Validate all user input at the boundary.** Config values, CLI flags,
  and HTTP headers must be validated before use. The `config` package's
  `Validate()` method is the model to follow.
- **Supply chain integrity.** `go mod verify` checks module checksums
  against `go.sum`. `govulncheck` checks for known vulnerabilities.
  `gosec` scans for insecure coding patterns.
- **Zero-State Reuse & Defense-in-Depth:** DevTether enforces strict architectural boundaries to prevent cross-request state leakage, DNS rebinding, log forging, and protocol manipulation. For a comprehensive breakdown of these rules (including `sync.Pool` safety and `context.Context` isolation) and the massive industry failures that inspired them, you MUST read [ADR-009: Proxy Security Lessons & Defense-in-Depth](adr/009-proxy-security-lessons.md).

---

## Commit Messages

Follow [Conventional Commits](https://www.conventionalcommits.org/):

```
<type>(<scope>): <subject>

<body>
```

| Type | When to Use |
|---|---|
| `feat` | New feature or command |
| `fix` | Bug fix |
| `ci` | CI/CD pipeline changes |
| `docs` | Documentation only |
| `test` | Adding or fixing tests |
| `refactor` | Code change that neither fixes a bug nor adds a feature |
| `chore` | Build system, dependency updates |

---

## Pre-Push Checklist

Before pushing any branch:

```bash
# Run the local QA suite
make test
```

This script runs a local QA sequence: module verification → available local lint/security tools → vet → race-enabled tests → cross-compilation check → build.

CI remains authoritative and also installs its own security tooling and runs the test suite on both Ubuntu and macOS.

---

## Pull Request Requirements

1. CI must pass (all 3 jobs: lint, security, test)
2. All new/changed code must have tests
3. Bug fixes must include regression tests
4. No unresolved lint warnings
5. Commit messages follow Conventional Commits format
6. Documentation updated if CLI flags or behavior changed

---

## Authorized Exemptions & Boundaries

To preserve project velocity and support necessary features, the following specific deviations from the standard rules are authorized:

1. **ADR-008 Streaming Timeout Exemption:** `ReadTimeout` and `WriteTimeout` are explicitly omitted from the Proxy Engine's `http.Server` configuration. This is required to support long-lived HTTP streams (like Server-Sent Events or WebSockets) and large file uploads. To prevent resource exhaustion, `ReadHeaderTimeout` and `IdleTimeout` are strictly enforced instead.
2. **Watchdog Exit Exemption:** The `os.Exit(1)` call in the CLI shutdown watchdog (`cmd/devtether/main.go` and `internal/cli`) is an authorized exception to the "No `os.Exit` outside `main()`" rule. It acts as a fatal fallback if the graceful shutdown hangs indefinitely.
3. **`fsnotify` Dependency Rationale:** The `fsnotify` library is an accepted third-party dependency for `internal/cli/logs.go`. Standard library polling is too resource-intensive for log tailing, and `fsnotify` provides efficient, pure-Go, cross-platform event-driven reads.
4. **Windows Platform Boundary:** DevTether is officially supported on Unix-like environments (Linux, macOS) only. Windows native support is deferred per [ADR-006](adr/006-platform-support-and-cgo-policy.md). WSL2 is required for Windows users.
