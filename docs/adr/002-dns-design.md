# ADR-002: DNS Design — Non-Recursive, Loopback-Only

**Status:** Accepted  
**Date:** 2026-05-30  
**Reconciled:** 2026-09-28

## Context

DevTether embeds a DNS server so local HTTP routes can use named `.localhost` domains without editing `/etc/hosts`.

A DNS listener must not become an open resolver or accidentally expose local development services to other devices.

## Decision

### 1. Non-recursive

DevTether never forwards unmatched DNS queries to an upstream resolver. It only answers for managed `.localhost` routes.

### 2. Safe default bind

The current default is:

```text
127.0.0.1:5335
```

This keeps the current Engine 1 DNS listener local and unprivileged.

Port 53 is supported only as an explicit configuration when the host provides the required privileges. `dns.bind` is restricted to a literal IPv4 loopback address `127.0.0.1:<port>` with a numeric port from 1 to 65535; hostnames, IPv6, wildcards, blank hosts, bracketed forms, and port zero are rejected. Earlier 53-default and 5353-fallback behavior is historical, not current.

### 3. Route-aware response contract

The response depends on route existence and query type:

| Active route exists? | Query type | Response |
|---|---|---|
| No | Any | NXDOMAIN |
| Yes | A | A = 127.0.0.1 |
| Yes | Unsupported type, such as AAAA/HTTPS | NOERROR with zero answers (NODATA) |

The active registered route must therefore be distinguished from an unsupported record type. "Active" means currently registered in the router, including ephemeral live routes; DNS does not answer for removed or never-added names.

### 4. Host integration

`devtether init` may configure supported Linux/macOS resolver integrations with explicit user consent. It writes the safe default DNS port (`5335`) into the generated resolver configuration; the generated `devtether.yaml` keeps `dns.bind` commented as an advanced override.

If `dns.bind` is changed manually, the host resolver must be updated to match.

### 5. TLD scope

The current engine hardcodes `.localhost`.

`.internal` and arbitrary/custom TLD configuration are **not supported in the current beta**. A future Engine 3 implementation may define a separate sharing namespace, but that is a future architectural decision.

## Consequences

- The current resolver stays local and non-recursive.
- Unmanaged DNS names are rejected rather than forwarded.
- Dual-stack clients can query unsupported types without the hostname being treated as nonexistent.
- OS resolver integration remains explicit and auditable.

## Reconciliation note

2026-12-01: clarified that DNS answers are scoped to active registered routes (static and live), that `dns.bind` is literal IPv4 loopback only, and that `devtether init` writes the default DNS port while leaving `dns.bind` as a commented override.

## Historical note

Earlier revisions used port 53 as the default and experimented with fallback behavior. Those contracts are superseded by the current 5335 fail-fast design.
