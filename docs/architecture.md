# Architecture Overview

> **Latest release:** v2.0.0-beta.7 · **Active development:** v2.0.0-beta.8 (unreleased)
>
> **Current implementation:** Engine 1 — Local Static Routing
>
> This document separates the architecture that exists today from the target architecture that may be implemented later.

## 1. Current Beta Architecture

DevTether is a single Go binary containing the CLI, daemon lifecycle, embedded DNS server, HTTP reverse proxy, router, configuration loader, logger, and supporting utilities.

There is no current Web GUI, process orchestrator, LAN/WAN tunnel engine, access-control engine, or OS service-install module in the develop tree.

### Current component flow

```mermaid
graph TB
    CLI["devtether CLI"] --> IPC["Unix-socket IPC"]
    CLI --> CFG["devtether.yaml"]
    CFG --> ROUTER["Static Router"]
    DNS["Embedded DNS"] --> ROUTER
    PROXY["HTTP Reverse Proxy"] --> ROUTER
    ROUTER --> APP1["Existing HTTP app on loopback port"]
    IPC --> ROUTER
    IPC --> DNS
    IPC --> PROXY
```

## 2. Current Configuration Contract

The current beta accepts:

```yaml
routes:
  web.localhost: 3222
  api.localhost: 8042

settings:
  daemon: false
  verbose: false
  log_path: "./.logs"

proxy:
  port: 80
  timeouts:
    idle: 120s

dns:
  bind: "127.0.0.1:5335"
```

Unknown YAML fields are rejected by strict decoding.

The config types contain future `orchestrate:`, `tunnel:`, and `access:` structures for long-term schema design, but current validation rejects configured `orchestrate` entries and `tunnel`/`access` settings because the corresponding engines are not implemented.

## 3. Current DNS Engine

Package: `internal/dns`

The DNS server is embedded in the main binary.

### Contract

- Default bind: `127.0.0.1:5335`.
- `dns.bind` must be literal IPv4 loopback `127.0.0.1:<port>` with a numeric port from 1 to 65535; omitted/empty values use the default. Hostnames, IPv6, wildcards, blank hosts, bracketed forms, malformed addresses, service names, and port zero are rejected without hostname resolution.
- Managed namespace: `.localhost`.
- No upstream forwarding.
- Only routes that exist in the router are managed.
- A record for a managed route returns `127.0.0.1`.
- An existing route queried with an unsupported type such as AAAA or HTTPS returns NOERROR with zero answers (NODATA).
- An unknown route returns NXDOMAIN.
- Network-boundary handler panic recovery is enabled.

`.internal` is not a current namespace.

### Host integration

`devtether init` can configure supported host resolvers with explicit user consent. The resolver configuration receives the exact DNS port used by the generated configuration. The safe default is `5335`.

If `dns.bind` is manually changed, the host resolver must be updated to match.

## 4. Current Proxy Engine

Package: `internal/proxy`

The current data plane is an HTTP reverse proxy.

### Bind behavior

1. Try the configured proxy port, default `127.0.0.1:80`.
2. If permission is denied or the address is already in use, try `127.0.0.1:8080`.
3. If the fallback also fails, startup fails.
4. There is no random or OS-assigned `:0` fallback.

Both configured and fallback listeners remain loopback-only.

Route backends cannot target the proxy listener: static backends must satisfy both the configured `proxy.port` restriction at config load and the actual bound-port restriction at startup after any fallback; live route creation is checked against the daemon's actual bound proxy port before router/tracker mutation or health probing. Port `8080` is not globally reserved; it is valid for a backend only when the proxy is not actually listening there.

### Request behavior

```text
HTTP request
  → validate Host authority
  → normalize Host for route lookup
  → exact route lookup
  → inject resolved Target and original authority into context
  → sanitize forwarding headers
  → httputil.ReverseProxy
  → loopback backend
```

The proxy supports WebSocket upgrades and streaming workloads. Fixed `ReadTimeout`/`WriteTimeout` values are intentionally omitted per ADR-008; `ReadHeaderTimeout` and `IdleTimeout` remain enforced.

The routing key is normalized, but forwarding metadata preserves the validated original authority: `X-Forwarded-Host` carries the original `Host` value (including any explicit port), while `X-Forwarded-Port` is removed because DevTether does not assign one. Client-supplied `Forwarded`, `X-Forwarded-For`, `X-Forwarded-Host`, `X-Forwarded-Proto`, and `X-Forwarded-Port` values are not trusted; `SetURL` still controls the backend `Host` header policy.

The proxy keeps a bounded error-log throttle cache keyed by target URL. It stores cooldown timestamps and uses random map eviction when its capacity limit is reached; it is not an LRU/TTL cache. Proxy traffic logs use `[proxy]`; proxy-generated upstream failures emit best-effort throttled `WARN` diagnostics per target per cooldown (at most one while its cache entry is retained), their per-request access summaries are `DEBUG`, backend-generated `5xx` responses remain `ERROR`, and hijacked upgrades emit a neutral `DEBUG` outcome rather than a fabricated final status.

## 5. Current Router

Package: `internal/router`

The router is a thread-safe in-memory map of normalized domain names to route targets.

- Static routes are loaded from `routes:` at startup.
- Runtime route mutation is supported through the IPC API: `POST /routes` adds an ephemeral `live` route and `DELETE /routes/{domain}?inc=N` conditionally removes a static or live route. Neither operation writes `devtether.yaml`.
- Every route insert receives a monotonically increasing incarnation, used for incarnation-aware health identity and as the conditional-delete version token.
- YAML configuration is not hot-reloaded: editing `devtether.yaml` still requires `devtether down && devtether up`.
- Route output is sorted where exposed by current CLI/API surfaces.

## 6. Current IPC Daemon

Package: `internal/daemon`

The CLI communicates with the daemon over an HTTP API carried by a Unix-domain socket.

Current endpoints:

| Method | Path | Purpose |
|---|---|---|
| GET | `/routes` | List active routes with type, incarnation and latest health observations |
| POST | `/routes` | Create an ephemeral live route (nonce; strict JSON `{"domain","port"}`) → 201, or 400/403/405/409/413/500 |
| DELETE | `/routes/{domain}?inc=N` | Conditionally remove a route by incarnation (nonce) → 204, or 400/403/404/405/409 |
| GET | `/status` | Report PID, uptime, route count, heap, absolute config path, and the proxy/DNS listener metadata captured from successful binds |
| POST | `/routes/check` | Probe every active route's backend and return structured results |
| POST | `/shutdown` | Request graceful shutdown using the daemon nonce |

The current API does not support configuration-file writes or YAML hot reload; runtime route mutation is memory-only and never persists to `devtether.yaml`. Static and live route backends are rejected when they would target the running proxy listener's actual bound port.

`/status` listener fields are immutable startup metadata: the daemon creates its IPC server only after the DNS and proxy binds succeed, then reports the actual bound addresses, the configured proxy port, and the classified fallback reason. Clients must treat absent listener fields as unknown rather than as proof that a listener is available.

### Instance and state ownership

- Runtime directories are per-user and validated before mutation.
- Instance ownership uses an exclusive `flock`.
- PID state is secondary diagnostic/fallback state.
- Shutdown requests use a startup nonce.
- Unix sockets are owner-only.
- Detached startup uses an anonymous readiness pipe so the parent can distinguish a successful child bind from an early startup failure.

### Liveness waiting

`WaitForExit` probes the daemon lock with a non-blocking `flock` every **500 ms** until the lock is released or the caller's context is cancelled. A future event-driven alternative remains deferred.

## 7. Current CLI Surface

| Command | Current behavior |
|---|---|
| `init` | Generate config; optionally configure resolver and Linux setcap |
| `up` / `start` | Start the routing daemon |
| `down` / `stop` | Gracefully stop the daemon |
| `status` | Show daemon state, loaded config path, bound listeners, and proxy fallback reason |
| `routes` | Show active routes (`--check` probes backends once) |
| `routes add <domain> <port>` | Add an ephemeral live route to the running daemon |
| `routes remove <domain>` | Remove a static or live route from the running daemon (confirmation; `-y` skips) |
| `logs` | Show detached daemon logs |
| `doctor` | Diagnose environment/configuration issues; use daemon runtime metadata when IPC is reachable; DNS proof uses one `.localhost` route as a representative test route |
| `version` | Show build information |

Detached logs use the configured log directory. When `settings.log_path` is omitted, the default is `.logs/devtether.log` relative to the config file. A custom relative `settings.log_path` is resolved from the process working directory; only the omitted default is config-file-relative. Log opening is fail-closed: symlinked log directories/files, non-regular files, hard-linked files, and group/world-writable or foreign-owned paths are rejected before the daemon starts (only the final directory and `devtether.log` are protected; intermediate ancestors may be symlinks). Ownership is checked against the invoking user's real UID, matching the ADR-003 runtime-directory rule. The default log directory is shared across execution modes, so a different UID cannot reuse it: run with the same mode that created it, or set `settings.log_path` to a separate directory. Filesystems that do not honor Unix ownership (for example NTFS/exFAT/FUSE mounts) cannot satisfy a different-UID ownership check.

## 8. Current Initialization Flow

`devtether init` is an explicit local integration command.

On supported systems it may:

1. create a valid `devtether.yaml`;
2. optionally apply Linux `setcap` for privileged proxy binding;
3. detect supported DNS resolver integration;
4. ask whether the user wants system resolver changes;
5. write the DNS port into the generated resolver configuration.

System mutations require explicit user consent. Unsupported resolver setups are reported instead of silently changed.

## 9. Current Health Reporting

Route health is observational metadata only; it never affects routing or DNS decisions and an `offline` route remains routable. There is no periodic health-check ticker: the daemon performs no recurring backend connection attempts while idle. Health state lives in an in-memory `internal/health` tracker inside the daemon process only — it is never persisted and never survives a restart.

Observations are incarnation-scoped: every route insert receives a monotonically increasing incarnation, and the tracker records an observation only against the live incarnation of a domain. Evidence from a replaced or removed route can never affect its successor, and conditional deletion (`DELETE /routes/{domain}?inc=N`) uses the same incarnation as its version token. A route with no conclusive observation reports `unknown` — which means "not yet checked" and is not the same as `offline`.

Four sources feed the tracker:

- **Startup verification:** `devtether up` runs a one-shot bounded check over a route snapshot captured when the check begins (normally the static YAML routes; a live route registered before the snapshot can be included) after bind, with bounded concurrency and a shared ~5-second budget. It never blocks daemon readiness. Conclusive results update the retained tracker observations; routes the check does not reach are `unknown` for that check and keep any earlier evidence.
- **Add-time probe:** a successful live-route addition (`POST /routes`) performs one bounded synchronous probe of the new route's backend. The probe never gates registration. A conclusive result is recorded under the route's incarnation; an inconclusive probe records no observation and never erases existing evidence. The 201 response reports the tracker's current observation for the new incarnation (read back after the probe), which may already be conclusive from a racing proxy or on-demand observation — never the raw probe outcome — so rejected, superseded, or inconclusive probe results are not misreported.
- **Proxy observations:** when proxied traffic reaches a backend (any HTTP response, including 4xx/5xx), the route is observed `online`. A confirmed dial-stage connection failure is observed `offline`. Client cancellations, post-connect failures, response-header timeouts, and streaming aborts (ADR-008) are inconclusive and never change the recorded status — so not every proxied request produces a conclusive observation.
- **On-demand diagnostics:** `devtether routes --check` asks the daemon over IPC (`POST /routes/check`) to run the same bounded check on demand. Conclusive results update the retained tracker observations; the printed results are point-in-time, and routes not reached within the shared budget are `unknown` for that check without erasing earlier evidence.

All probes measure TCP reachability, not application-level health; reported latency is connection latency, not HTTP response time. Observations are ordered by a generation allocated when an observation begins, so an older, slower probe cannot overwrite a newer observation.

## 10. Target Architecture — Future Engines

The target architecture contains four independent engines:

### Engine 1 — Local Static Routing

Current foundation:
- DNS;
- HTTP proxy;
- static router with runtime route mutation;
- daemon/IPC lifecycle;
- observational route health.

### Engine 2 — Orchestration

Future:
- process groups;
- process lifecycle supervision;
- dynamic `$PORT` allocation;
- unified process logs.

### Engine 3 — Tunneling

Future:
- LAN sharing;
- WAN tunnels;
- self-hosted relay;
- optional `devtether-relay` binary.

### Engine 4 — Access Control

Future:
- scoped access tokens;
- RBAC;
- service policy enforcement for shared/tunneled services.

The current beta intentionally rejects configuration for these future engines.

## 11. Future Web GUI / Traffic Inspection

A future GUI is proposed only after the IPC/config-management model is expanded.

The deferred design proposes:
- a lightweight UI served at `devtether.localhost`;
- embedded static assets;
- strict browser Origin/Host validation;
- richer `/api/*` management endpoints;
- traffic inspection/replay.

These are future proposals, not current beta capabilities.

## 12. Future OS Service Management

System-level `systemd`/launchd` integration is future/deferred work. It is not part of the current command surface or source tree.

## 13. Current Codebase Structure

```text
devtether/
├── cmd/
│   └── devtether/
├── internal/
│   ├── cli/
│   ├── config/
│   ├── daemon/
│   ├── dns/
│   ├── health/
│   ├── logger/
│   ├── netutil/
│   ├── proxy/
│   └── router/
├── docs/
├── scripts/
├── go.mod
└── README.md
```

Future packages such as `internal/orchestrator`, `internal/tunnel`, `internal/access`, and `cmd/devtether-relay/` are not present in the current source tree.

## 14. Lifecycle

### Startup

```text
1. Load and validate devtether.yaml
2. Apply explicit foreground/detached mode rules
3. Check for an existing daemon before binding listeners
4. Load static routes
5. Create DNS and proxy server objects
6. Bind DNS
7. Bind proxy, revalidate static targets against the actual bound port, and register static route incarnations with the health tracker
8. Create and bind the IPC server
9. Start serving goroutines
10. Render startup state and schedule the one-shot bounded startup health check
11. In detached mode, send readiness through the anonymous pipe
12. Block until shutdown
```

### Shutdown

```text
1. Receive SIGINT/SIGTERM or IPC shutdown request
2. Stop accepting new proxy work
3. Drain active proxy connections for up to 5 seconds
4. Shut down DNS and IPC
5. Release runtime ownership and clean transient state
6. Exit
```

Graceful streaming behavior is governed by ADR-008 and the implementation in the proxy/daemon lifecycle packages.

*Future architecture must remain clearly separated from the current beta contract.*
