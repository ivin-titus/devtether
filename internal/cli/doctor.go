package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/ivin-titus/devtether/internal/config"
	"github.com/ivin-titus/devtether/internal/daemon"
	"github.com/ivin-titus/devtether/internal/logger"
	"github.com/ivin-titus/devtether/internal/netutil"
	"github.com/ivin-titus/devtether/internal/proxy"
	mdns "github.com/miekg/dns"
	"github.com/spf13/cobra"
)

// DoctorFailuresError reports the number of checks that prevent startup.
type DoctorFailuresError struct {
	Count int
}

func (e *DoctorFailuresError) Error() string {
	return fmt.Sprintf("doctor found %d failed checks", e.Count)
}

func init() {
	rootCmd.AddCommand(doctorCmd)
}

var doctorCmd = &cobra.Command{
	Use:   "doctor",
	Short: "Check system environment for common issues",
	Long: `Runs diagnostic checks against your system environment and, when reachable,
the running daemon's actual listener state.

Checks performed:
  - Configuration syntax and parsing
  - Daemon IPC state (running, stopped, or unreachable)
  - Availability of the configured proxy port and fallback port when stopped
  - Availability of the configured DNS bind address when stopped
  - Actual proxy/DNS listeners, embedded DNS A-record proof for a representative .localhost route, and system DNS resolution when running
  - Optional setcap guidance for privileged binds (Linux, stopped daemon only)
  - Stale IPC sockets from previous crashes

Output Legend:
  ✓ Passed: This check passed
  ⚠ Warning: Benign system restriction, degraded capability, or unverifiable diagnostic
  ✗ Failed: This check failed; startup impact depends on the check`,
	RunE: runDoctor,
}

type doctorDaemonState int

const (
	doctorDaemonStopped doctorDaemonState = iota
	doctorDaemonRunning
	doctorDaemonUnknown
)

type doctorDaemonProbe struct {
	state      doctorDaemonState
	status     *daemon.StatusResponse
	err        error
	permission bool
}

func runDoctor(cmd *cobra.Command, args []string) error {
	log := logger.New("doctor")
	log.Debug("starting diagnostic checks", "configPath", configPath)

	out := cmd.OutOrStdout()
	_, _ = fmt.Fprintln(out, "DevTether Doctor")
	_, _ = fmt.Fprintln(out)

	passed := 0
	warnings := 0
	failed := 0

	// Check 1: Config file.
	cfg, configErr := config.LoadConfig(configPath)
	if configErr == nil {
		printCheck(out, true, "Config", fmt.Sprintf("%s is valid", configPath))
		passed++
	} else {
		if errors.Is(configErr, os.ErrNotExist) {
			printCheck(out, false, "Config", configMissingHint(configPath).Error())
		} else {
			printCheck(out, false, "Config", fmt.Sprintf("%s: %v", configPath, configErr))
		}
		failed++
	}

	// Check 2: daemon IPC state. This is probed once and reused so doctor never
	// binds ports that a running daemon already holds.
	probe := probeDoctorDaemon(cmd.Context())
	printDoctorDaemonCheck(out, probe, configPath, &passed, &warnings, &failed)

	proxyPort := config.DefaultProxyPort
	if cfg != nil {
		proxyPort = cfg.Proxy.Port
	}

	// Check 3: setcap is only relevant to stopped-daemon privileged binds.
	hasSetcap := false
	if probe.state == doctorDaemonStopped && runtime.GOOS == "linux" {
		if privilegedBindsConfigured(proxyPort, cfg) {
			hasSetcap = checkSetcap(out, &passed, &warnings, &failed)
		} else {
			printCheck(out, true, "Setcap", "not needed for unprivileged binds")
			passed++
		}
	}

	switch probe.state {
	case doctorDaemonRunning:
		printDoctorListeners(out, probe.status, &passed, &warnings)
		doctorRunningDNSCheck(cmd.Context(), out, probe.status, &passed, &warnings, &failed)
	case doctorDaemonStopped:
		var routes map[string]int
		if cfg != nil {
			routes = cfg.Routes
		}
		checkProxyPortStopped(out, proxyPort, routes, hasSetcap, &passed, &warnings, &failed)
		checkDNSBindStopped(out, cfg, &passed, &failed)
		doctorStoppedDNSCheck(cmd.Context(), out, cfg, &warnings)
		checkStaleSocket(out, probe.err, &passed, &warnings)
	default:
		// The daemon may be running but unreachable; do not bind-check ports it
		// may already hold, and do not claim the daemon is stopped.
	}

	_, _ = fmt.Fprintln(out)
	_, _ = fmt.Fprintf(out, "  %d passed, %d warnings, %d failed\n", passed, warnings, failed)
	if failed > 0 {
		return &DoctorFailuresError{Count: failed}
	}
	return nil
}

func probeDoctorDaemon(ctx context.Context) doctorDaemonProbe {
	status, err := daemon.NewClient().Status(ctx)
	if err == nil {
		return doctorDaemonProbe{state: doctorDaemonRunning, status: status}
	}
	if isDaemonAbsentErr(err) {
		running, probeErr := daemon.DaemonRunning()
		if probeErr != nil {
			return doctorDaemonProbe{state: doctorDaemonUnknown, err: fmt.Errorf("IPC unavailable (%v); daemon lock probe failed: %w", err, probeErr)}
		}
		if running {
			return doctorDaemonProbe{state: doctorDaemonUnknown, err: fmt.Errorf("daemon lock is held but IPC is unreachable: %w", err)}
		}
		return doctorDaemonProbe{state: doctorDaemonStopped, err: err}
	}
	if netutil.IsPermissionError(err) {
		return doctorDaemonProbe{state: doctorDaemonUnknown, err: err, permission: true}
	}
	return doctorDaemonProbe{state: doctorDaemonUnknown, err: err}
}

func isDaemonAbsentErr(err error) bool {
	return errors.Is(err, syscall.ECONNREFUSED) || errors.Is(err, os.ErrNotExist)
}

func printDoctorDaemonCheck(out io.Writer, p doctorDaemonProbe, selectedConfig string, passed, warnings, failed *int) {
	switch p.state {
	case doctorDaemonRunning:
		printCheck(out, true, "Daemon", fmt.Sprintf("running (PID %d)", p.status.PID))
		*passed++
		if p.status.ConfigPath != "" {
			if abs, err := filepath.Abs(selectedConfig); err == nil && filepath.Clean(abs) != filepath.Clean(p.status.ConfigPath) {
				printWarn(out, "Config", fmt.Sprintf("selected config differs from daemon-loaded config; runtime checks use daemon routes\n    selected: %s\n    daemon:   %s", abs, p.status.ConfigPath))
				*warnings++
			}
		}
	case doctorDaemonStopped:
		printCheck(out, true, "Daemon", "not running")
		*passed++
	default:
		detail := "IPC unavailable"
		if p.err != nil {
			detail = p.err.Error()
		}
		if p.permission {
			printWarn(out, "Daemon", detail+"; rerun with sudo if a root-owned daemon is running")
			*warnings++
		} else {
			printCheck(out, false, "Daemon", detail)
			*failed++
		}
	}
}

func printDoctorListeners(out io.Writer, status *daemon.StatusResponse, passed, warnings *int) {
	proxyAddr := status.ProxyAddr
	if proxyAddr == "" {
		proxyAddr = "unknown"
	}
	dnsAddr := status.DNSAddr
	if dnsAddr == "" {
		dnsAddr = "unknown"
	}
	if status.ProxyAddr == "" || status.DNSAddr == "" {
		printWarn(out, "Listeners", "listener metadata unavailable; daemon may predate runtime status")
		*warnings++
	} else {
		printCheck(out, true, "Listeners", fmt.Sprintf("proxy %s, DNS %s", proxyAddr, dnsAddr))
		*passed++
	}
	if notice := proxyFallbackNotice(status.ConfiguredProxyPort, status.ProxyAddr, status.ProxyFallbackReason); notice != "" {
		printWarn(out, "Fallback", notice)
		*warnings++
	}
}

func doctorRunningDNSCheck(ctx context.Context, out io.Writer, status *daemon.StatusResponse, passed, warnings, failed *int) {
	if status.DNSAddr == "" {
		printWarn(out, "Embedded DNS", "daemon did not report a DNS listener")
		*warnings++
		return
	}
	routes, err := daemon.NewClient().ListRoutes(ctx)
	if err != nil {
		printCheck(out, false, "Routes", fmt.Sprintf("cannot list live routes: %v", err))
		*failed++
		return
	}
	domain := firstLocalhostRoute(routes)
	if domain == "" {
		printWarn(out, "DNS Route", "no active .localhost route available as a representative test route")
		*warnings++
		return
	}

	lookupCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	ip, lookupErr := queryEmbeddedDNS(lookupCtx, status.DNSAddr, domain)
	if lookupErr != nil {
		printCheck(out, false, "Embedded DNS", fmt.Sprintf("representative test route %s does not resolve via embedded DNS at %s: %v", domain, status.DNSAddr, lookupErr))
		*failed++
	} else {
		printCheck(out, true, "Embedded DNS", fmt.Sprintf("representative test route %s resolves to %s via embedded DNS at %s", domain, ip, status.DNSAddr))
		*passed++
	}
	doctorSystemDNSCheck(ctx, out, domain, passed, warnings)
}

func queryEmbeddedDNS(ctx context.Context, dnsAddr, domain string) (string, error) {
	msg := new(mdns.Msg)
	msg.SetQuestion(mdns.Fqdn(domain), mdns.TypeA)
	client := &mdns.Client{Timeout: 2 * time.Second}
	resp, _, err := client.ExchangeContext(ctx, msg, dnsAddr)
	if err != nil {
		return "", err
	}
	return validateEmbeddedDNSResponse(resp)
}

func validateEmbeddedDNSResponse(resp *mdns.Msg) (string, error) {
	if resp == nil {
		return "", errors.New("empty DNS response")
	}
	if resp.Rcode != mdns.RcodeSuccess {
		rcode := mdns.RcodeToString[resp.Rcode]
		if rcode == "" {
			rcode = fmt.Sprintf("rcode %d", resp.Rcode)
		}
		return "", fmt.Errorf("DNS response %s", rcode)
	}
	loopback := net.ParseIP("127.0.0.1")
	resolved := ""
	for _, rr := range resp.Answer {
		a, ok := rr.(*mdns.A)
		if !ok {
			continue
		}
		if !a.A.Equal(loopback) {
			return "", fmt.Errorf("unexpected A record %s (want 127.0.0.1)", a.A)
		}
		if resolved == "" {
			resolved = a.A.String()
		}
	}
	if resolved == "" {
		return "", errors.New("no A record in DNS response")
	}
	return resolved, nil
}

func doctorSystemDNSCheck(ctx context.Context, out io.Writer, domain string, passed, warnings *int) {
	lookupCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	addrs, err := net.DefaultResolver.LookupHost(lookupCtx, domain)
	if err != nil {
		printWarn(out, "System DNS", fmt.Sprintf("representative test route %s lookup failed via system resolver: %v", domain, err))
		*warnings++
		return
	}
	if len(addrs) == 0 {
		printWarn(out, "System DNS", fmt.Sprintf("representative test route %s returned no addresses via system resolver", domain))
		*warnings++
		return
	}
	if !allAddrsLoopback(addrs) {
		printWarn(out, "System DNS", fmt.Sprintf("representative test route %s resolves to %s via system resolver, not loopback", domain, strings.Join(addrs, ", ")))
		*warnings++
		return
	}
	printCheck(out, true, "System DNS", fmt.Sprintf("representative test route %s resolves to %s via system resolver", domain, strings.Join(addrs, ", ")))
	*passed++
}

func allAddrsLoopback(addrs []string) bool {
	for _, addr := range addrs {
		ip := net.ParseIP(addr)
		if ip == nil || !ip.IsLoopback() {
			return false
		}
	}
	return true
}

func firstLocalhostRoute(routes []daemon.RouteResponse) string {
	var domains []string
	for _, route := range routes {
		if strings.HasSuffix(route.Domain, ".localhost") {
			domains = append(domains, route.Domain)
		}
	}
	if len(domains) == 0 {
		return ""
	}
	sort.Strings(domains)
	return domains[0]
}

// checkProxyPortStopped verifies the configured port, then the fallback port
// only for the recoverable failures that trigger proxy fallback.
func checkProxyPortStopped(out io.Writer, port int, routes map[string]int, hasSetcap bool, passed, warnings, failed *int) {
	name := fmt.Sprintf("Port %d", port)
	ln, err := listenTCP(port)
	if err == nil {
		_ = ln.Close()
		printCheck(out, true, name, fmt.Sprintf("available on 127.0.0.1:%d", port))
		*passed++
		return
	}
	if !netutil.IsRecoverable(err) {
		printCheck(out, false, name, fmt.Sprintf("cannot bind on 127.0.0.1:%d: %v", port, err))
		*failed++
		return
	}

	detail := fmt.Sprintf("unavailable on 127.0.0.1:%d", port)
	switch classifyBindFailure(err) {
	case fallbackReasonPrivilege:
		if hasSetcap {
			detail = "unavailable despite cap_net_bind_service; check another process or capability policy"
		} else {
			detail = "requires elevated privileges"
		}
	case fallbackReasonOccupied:
		detail = "already in use by another process"
	}

	if port == proxy.FallbackPort {
		printCheck(out, false, name, detail+"; no distinct fallback port is available")
		*failed++
		return
	}
	fallbackLn, fallbackErr := listenTCP(proxy.FallbackPort)
	if fallbackErr == nil {
		_ = fallbackLn.Close()
		if domain := fallbackRouteConflict(routes, proxy.FallbackPort); domain != "" {
			printCheck(out, false, name, fmt.Sprintf("%s; fallback port %d is used by configured route %q and cannot be the proxy listener", detail, proxy.FallbackPort, domain))
			*failed++
			return
		}
		printWarn(out, name, fmt.Sprintf("%s; DevTether will use 127.0.0.1:%d", detail, proxy.FallbackPort))
		*warnings++
		return
	}
	printCheck(out, false, name, fmt.Sprintf("%s; fallback port %d is also unavailable", detail, proxy.FallbackPort))
	*failed++
}

func listenTCP(port int) (net.Listener, error) {
	var lc net.ListenConfig
	return lc.Listen(context.Background(), "tcp", fmt.Sprintf("127.0.0.1:%d", port))
}

func fallbackRouteConflict(routes map[string]int, port int) string {
	var domains []string
	for domain, backendPort := range routes {
		if backendPort == port {
			domains = append(domains, domain)
		}
	}
	if len(domains) == 0 {
		return ""
	}
	sort.Strings(domains)
	return domains[0]
}

func checkDNSBindStopped(out io.Writer, cfg *config.Config, passed, failed *int) {
	if cfg == nil {
		return
	}
	var lc net.ListenConfig
	pc, err := lc.ListenPacket(context.Background(), "udp", cfg.DNS.Bind)
	if err == nil {
		_ = pc.Close()
		printCheck(out, true, "DNS Port", fmt.Sprintf("available on %s", cfg.DNS.Bind))
		*passed++
		return
	}
	printCheck(out, false, "DNS Port", fmt.Sprintf("unavailable on %s: %v", cfg.DNS.Bind, err))
	*failed++
}

func doctorStoppedDNSCheck(ctx context.Context, out io.Writer, cfg *config.Config, warnings *int) {
	if cfg == nil {
		return
	}
	var domains []string
	for domain := range cfg.Routes {
		if strings.HasSuffix(domain, ".localhost") {
			domains = append(domains, domain)
		}
	}
	if len(domains) == 0 {
		printWarn(out, "DNS Route", "no configured .localhost route for a representative DNS check")
		*warnings++
		return
	}
	sort.Strings(domains)
	lookupCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	domain := domains[0]
	addrs, lookupErr := net.DefaultResolver.LookupHost(lookupCtx, domain)
	var resolution string
	switch {
	case lookupErr != nil:
		resolution = fmt.Sprintf("system resolver cannot resolve representative test route %s: %v", domain, lookupErr)
	case len(addrs) == 0:
		resolution = fmt.Sprintf("system resolver returned no addresses for representative test route %s", domain)
	case !allAddrsLoopback(addrs):
		resolution = fmt.Sprintf("system resolver resolves representative test route %s to %s, not loopback", domain, strings.Join(addrs, ", "))
	default:
		resolution = fmt.Sprintf("system resolver resolves representative test route %s to %s", domain, strings.Join(addrs, ", "))
	}
	printWarn(out, "System DNS", "embedded DNS requires a running daemon;\n    "+resolution)
	*warnings++
}

func checkStaleSocket(out io.Writer, dialErr error, passed, warnings *int) {
	socketPath, socketErr := daemon.SocketPath()
	if socketErr != nil {
		if errors.Is(socketErr, os.ErrNotExist) {
			printCheck(out, true, "Socket", "no stale socket file")
			*passed++
		} else {
			printWarn(out, "Socket", fmt.Sprintf("runtime directory unavailable: %v", socketErr))
			*warnings++
		}
		return
	}
	if _, statErr := os.Stat(socketPath); statErr != nil {
		printCheck(out, true, "Socket", "no stale socket file")
		*passed++
		return
	}
	if errors.Is(dialErr, syscall.ECONNREFUSED) {
		printWarn(out, "Socket", "stale socket found (will be cleaned on next startup)")
	} else {
		printWarn(out, "Socket", "socket file present but daemon is not running")
	}
	*warnings++
}

func printCheck(out io.Writer, ok bool, name, detail string) {
	mark := "✓"
	if !ok {
		mark = "✗"
	}
	_, _ = fmt.Fprintf(out, "  %s %-12s %s\n", mark, name, detail)
}

func printWarn(out io.Writer, name, detail string) {
	_, _ = fmt.Fprintf(out, "  ⚠ %-12s %s\n", name, detail)
}

func privilegedPort(port int) bool {
	return port > 0 && port < 1024
}

func privilegedBindsConfigured(proxyPort int, cfg *config.Config) bool {
	if privilegedPort(proxyPort) {
		return true
	}
	if cfg == nil {
		return false
	}
	_, portStr, err := net.SplitHostPort(cfg.DNS.Bind)
	if err != nil {
		return false
	}
	port, err := strconv.Atoi(portStr)
	return err == nil && privilegedPort(port)
}

func checkSetcap(out io.Writer, passed, warnings, failed *int) bool {
	exe, err := os.Executable()
	if err != nil {
		printCheck(out, false, "Setcap", fmt.Sprintf("cannot resolve binary path: %v", err))
		*failed++
		return false
	}

	//nolint:gosec // G204: getcap is a fixed binary name, exe is from os.Executable
	cmdOut, err := exec.CommandContext(context.Background(), "getcap", exe).Output()
	if err != nil {
		printWarn(out, "Setcap", "cannot check cap_net_bind_service (install libcap2-bin); setcap is optional for privileged binds")
		*warnings++
		return false
	}

	if strings.Contains(string(cmdOut), "cap_net_bind_service") {
		printCheck(out, true, "Setcap", "cap_net_bind_service is set")
		*passed++
		return true
	}
	printWarn(out, "Setcap", fmt.Sprintf("not set — optional for privileged binds; to bind privileged ports without sudo run: sudo setcap cap_net_bind_service=+ep %q", exe))
	*warnings++
	return false
}
