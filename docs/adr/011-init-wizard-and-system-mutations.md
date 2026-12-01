# ADR-011: Init Wizard & System Mutations

**Status:** Accepted
**Date:** 2026-09-19

## Context

Initially (as documented in ADR-002), configuring the host OS DNS resolver to forward `.localhost` traffic to DevTether's daemon was considered a strictly manual process. Users were expected to create configuration files in `/etc/systemd/resolved.conf.d/` or macOS's `/etc/resolver/` by hand.

However, during early beta testing, this proved to be a significant UX friction point. We needed a way to automate this setup without compromising our security model or silently escalating privileges without user consent. Furthermore, attempting to fall back from 53 to 5353 dynamically proved unreliable, leading to a shift to an unprivileged fail-fast default (5335).

## Decision

We introduced an interactive CLI wizard (`devtether init`) that explicitly requests permission to mutate the host OS resolver and apply `setcap` capabilities.

1. **Interactive Explicit Consent:** The wizard uses prompt-based interactions. It explicitly tells the user what command will be run (e.g., `sudo mkdir -p ...`) and requires a `y` confirmation.
2. **Resolver Port Injection:** The wizard uses the safe default DNS port (`5335`) for the generated configuration and writes that same port into the supported OS resolver configuration when DNS setup is applied. The generated `devtether.yaml` keeps `dns.bind` commented as an advanced override; if it is changed manually, the host resolver must be updated to match.
3. **Automated `sudo` Escalation:** Instead of requiring the entire `devtether init` command to be run as root (which would create root-owned config files in `$HOME`), the CLI runs as a standard user and escalates privileges *only* for the specific filesystem mutation commands using `sudo`.
4. **Non-TTY Behavior:** The wizard is interactive by default. If the CLI detects a non-TTY environment (e.g., a CI pipeline), interactive prompts are skipped and flag/default choices are used; on Linux an explicit `--setcap` flag can still request capability application, while system resolver configuration remains interactive-only.

## Reconciliation note

2026-12-01: removed an unsupported timing guarantee. Actual behavior remains explicit-consent system mutation: the wizard writes the default DNS port (`5335`) into supported resolver configurations while generated `devtether.yaml` keeps `dns.bind` commented; `setcap` escalation is requested only for privileged binds. Non-TTY input skips interactive prompts: explicit flags such as Linux `--setcap` can take effect without prompts, but system resolver configuration remains interactive-only.

## Consequences

### Positive
- **Lower-Friction Onboarding:** The wizard keeps `devtether.yaml` user-owned and performs only explicitly consented system changes.
- **Port Synchronization for Generated Setup:** When DNS setup is applied, the OS resolver and the default daemon configuration use the same port; manual `dns.bind` changes still require matching resolver updates.
- **Secure File Ownership:** The user's `devtether.yaml` remains owned by their standard user account, not `root`.

### Negative
- **Increased Code Complexity:** The CLI must now understand the intricacies of `systemd-resolved`, `dnsmasq`, and macOS resolvers, as well as `sudo` path environments.
- **Maintenance Burden:** OS resolver paths and behaviors change across OS upgrades (e.g., macOS Sequoia vs Sonoma). We must actively maintain these integration points.
