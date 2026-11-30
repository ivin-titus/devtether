package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/ivin-titus/devtether/internal/config"
	"github.com/ivin-titus/devtether/internal/daemon"
	devdns "github.com/ivin-titus/devtether/internal/dns"
	"github.com/ivin-titus/devtether/internal/proxy"
	"github.com/ivin-titus/devtether/internal/router"
	mdns "github.com/miekg/dns"
)

func reserveUDPPort(t *testing.T) int {
	t.Helper()
	pc, err := new(net.ListenConfig).ListenPacket(context.Background(), "udp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen udp: %v", err)
	}
	port := pc.LocalAddr().(*net.UDPAddr).Port
	_ = pc.Close()
	return port
}

func writeDoctorConfig(t *testing.T, proxyPort, dnsPort int, routes map[string]int) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "devtether.yaml")
	var b strings.Builder
	fmt.Fprintf(&b, "proxy:\n  port: %d\n", proxyPort)
	fmt.Fprintf(&b, "dns:\n  bind: 127.0.0.1:%d\n", dnsPort)
	if len(routes) > 0 {
		b.WriteString("routes:\n")
		domains := make([]string, 0, len(routes))
		for domain := range routes {
			domains = append(domains, domain)
		}
		// Keep output deterministic for review; config parsing is order-independent.
		for i := 0; i < len(domains); i++ {
			for j := i + 1; j < len(domains); j++ {
				if domains[j] < domains[i] {
					domains[i], domains[j] = domains[j], domains[i]
				}
			}
		}
		for _, domain := range domains {
			fmt.Fprintf(&b, "  %s: %d\n", domain, routes[domain])
		}
	}
	if err := os.WriteFile(path, []byte(b.String()), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	return path
}

func useConfigPath(t *testing.T, path string) {
	t.Helper()
	old := configPath
	configPath = path
	t.Cleanup(func() { configPath = old })
}

func startDoctorDNS(t *testing.T, engine *router.Engine) string {
	t.Helper()
	srv := devdns.NewServer(config.DNSConfig{Bind: fmt.Sprintf("127.0.0.1:%d", reserveUDPPort(t))}, engine)
	ctx, cancel := context.WithCancel(context.Background())
	pc, err := srv.Listen(ctx)
	if err != nil {
		cancel()
		t.Fatalf("dns listen: %v", err)
	}
	addr := pc.LocalAddr().String()
	done := make(chan error, 1)
	go func() { done <- srv.Serve(ctx, pc) }()
	t.Cleanup(func() {
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Errorf("dns server shutdown: %v", err)
			}
		case <-time.After(3 * time.Second):
			t.Errorf("dns server did not shut down")
		}
	})

	client := &mdns.Client{Timeout: 100 * time.Millisecond}
	msg := new(mdns.Msg)
	msg.SetQuestion("probe.localhost.", mdns.TypeA)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if _, _, err := client.Exchange(msg, addr); err == nil {
			return addr
		}
		select {
		case err := <-done:
			t.Fatalf("dns server exited before ready: %v", err)
		default:
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("dns server did not become ready")
	return ""
}

func TestQueryEmbeddedDNS(t *testing.T) {
	e := router.NewEngine()
	if _, err := e.AddRoute("app.localhost", "static", reservePort(t), router.RouteStatic); err != nil {
		t.Fatalf("AddRoute: %v", err)
	}
	dnsAddr := startDoctorDNS(t, e)
	ip, err := queryEmbeddedDNS(context.Background(), dnsAddr, "app.localhost")
	if err != nil {
		t.Fatalf("queryEmbeddedDNS: %v", err)
	}
	if ip != "127.0.0.1" {
		t.Fatalf("queryEmbeddedDNS ip = %q, want 127.0.0.1", ip)
	}
}

func TestValidateEmbeddedDNSResponse(t *testing.T) {
	aRecord := func(ip string) mdns.RR {
		return &mdns.A{
			Hdr: mdns.RR_Header{Name: "app.localhost.", Rrtype: mdns.TypeA, Class: mdns.ClassINET, Ttl: 60},
			A:   net.ParseIP(ip),
		}
	}
	response := func(rcode int, answers ...mdns.RR) *mdns.Msg {
		m := new(mdns.Msg)
		m.Rcode = rcode
		m.Answer = answers
		return m
	}

	tests := []struct {
		name    string
		resp    *mdns.Msg
		want    string
		wantErr string
	}{
		{name: "loopback A", resp: response(mdns.RcodeSuccess, aRecord("127.0.0.1")), want: "127.0.0.1"},
		{name: "nxdomain", resp: response(mdns.RcodeNameError), wantErr: "NXDOMAIN"},
		{name: "wrong address", resp: response(mdns.RcodeSuccess, aRecord("192.0.2.1")), wantErr: "unexpected A record"},
		{name: "no answers", resp: response(mdns.RcodeSuccess), wantErr: "no A record"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := validateEmbeddedDNSResponse(tt.resp)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("validateEmbeddedDNSResponse error = %v, want containing %q", err, tt.wantErr)
				}
				return
			}
			if err != nil || got != tt.want {
				t.Fatalf("validateEmbeddedDNSResponse = (%q, %v), want (%q, nil)", got, err, tt.want)
			}
		})
	}

	if _, err := validateEmbeddedDNSResponse(nil); err == nil || !strings.Contains(err.Error(), "empty DNS response") {
		t.Fatalf("nil response error = %v, want empty DNS response", err)
	}
}

func TestProbeDoctorDaemonStopped(t *testing.T) {
	shortRuntimeDir(t)
	probe := probeDoctorDaemon(context.Background())
	if probe.state != doctorDaemonStopped {
		t.Fatalf("expected stopped state, got %v (err=%v)", probe.state, probe.err)
	}
}

func TestProbeDoctorDaemonUnexpectedIPC(t *testing.T) {
	shortRuntimeDir(t)
	if _, err := daemon.RuntimeDir(); err != nil {
		t.Fatalf("RuntimeDir: %v", err)
	}
	socketPath, err := daemon.SocketPath()
	if err != nil {
		t.Fatalf("SocketPath: %v", err)
	}
	ln, err := new(net.ListenConfig).Listen(context.Background(), "unix", socketPath)
	if err != nil {
		t.Fatalf("listen unix: %v", err)
	}
	defer func() { _ = ln.Close() }()
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			_ = conn.Close()
		}
	}()

	probe := probeDoctorDaemon(context.Background())
	if probe.state != doctorDaemonUnknown {
		t.Fatalf("expected unknown state for unexpected IPC failure, got %v", probe.state)
	}
	if probe.permission {
		t.Fatal("unexpected IPC failure must not be classified as permission")
	}
}

func TestProbeDoctorDaemonHeldLockMissingSocket(t *testing.T) {
	shortRuntimeDir(t)
	if _, err := daemon.RuntimeDir(); err != nil {
		t.Fatalf("RuntimeDir: %v", err)
	}
	lock, err := daemon.AcquireLock()
	if err != nil {
		t.Fatalf("AcquireLock: %v", err)
	}
	t.Cleanup(func() { _ = lock.Close() })

	probe := probeDoctorDaemon(context.Background())
	if probe.state != doctorDaemonUnknown {
		t.Fatalf("expected unknown state for held lock without socket, got %v", probe.state)
	}
	if probe.permission {
		t.Fatal("held lock without socket must not be classified as permission")
	}
	if probe.err == nil || !strings.Contains(probe.err.Error(), "lock is held") {
		t.Fatalf("expected held-lock IPC error, got %v", probe.err)
	}
}

func TestProbeDoctorDaemonUnsafeRuntimeDir(t *testing.T) {
	shortRuntimeDir(t)
	xdg := os.Getenv("XDG_RUNTIME_DIR")
	if err := os.Symlink(t.TempDir(), filepath.Join(xdg, "devtether")); err != nil {
		t.Fatalf("symlink runtime leaf: %v", err)
	}

	probe := probeDoctorDaemon(context.Background())
	if probe.state != doctorDaemonUnknown {
		t.Fatalf("expected unknown state for unsafe runtime dir, got %v", probe.state)
	}
	if probe.permission {
		t.Fatal("unsafe runtime dir must not be classified as permission")
	}
}

func TestPrintDoctorDaemonCheckPermissionWarning(t *testing.T) {
	var buf bytes.Buffer
	passed, warnings, failed := 0, 0, 0
	printDoctorDaemonCheck(&buf, doctorDaemonProbe{
		state:      doctorDaemonUnknown,
		err:        errors.New("permission denied"),
		permission: true,
	}, "devtether.yaml", &passed, &warnings, &failed)
	out := buf.String()
	if !strings.Contains(out, "rerun with sudo") {
		t.Fatalf("permission failure should suggest sudo:\n%s", out)
	}
	if warnings != 1 || failed != 0 || passed != 0 {
		t.Fatalf("unexpected counters: passed=%d warnings=%d failed=%d", passed, warnings, failed)
	}
}

func TestPrintDoctorDaemonCheckConfigMismatch(t *testing.T) {
	var buf bytes.Buffer
	passed, warnings, failed := 0, 0, 0
	printDoctorDaemonCheck(&buf, doctorDaemonProbe{
		state:  doctorDaemonRunning,
		status: &daemon.StatusResponse{PID: 1, ConfigPath: "/tmp/other/devtether.yaml"},
	}, "/tmp/project/devtether.yaml", &passed, &warnings, &failed)
	out := buf.String()
	if !strings.Contains(out, "differs from daemon-loaded") {
		t.Fatalf("expected config mismatch warning:\n%s", out)
	}
	for _, want := range []string{
		"selected: /tmp/project/devtether.yaml",
		"daemon:   /tmp/other/devtether.yaml",
		"runtime checks use daemon routes",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("config mismatch output missing %q:\n%s", want, out)
		}
	}
	if warnings != 1 || failed != 0 || passed != 1 {
		t.Fatalf("unexpected counters: passed=%d warnings=%d failed=%d", passed, warnings, failed)
	}
}

func TestPrintDoctorListenersFallbackAndMissingMetadata(t *testing.T) {
	var buf bytes.Buffer
	passed, warnings := 0, 0
	printDoctorListeners(&buf, &daemon.StatusResponse{
		ProxyAddr:           "127.0.0.1:8080",
		DNSAddr:             "127.0.0.1:5335",
		ConfiguredProxyPort: 80,
		ProxyFallbackReason: fallbackReasonOccupied,
	}, &passed, &warnings)
	out := buf.String()
	if !strings.Contains(out, "proxy 127.0.0.1:8080") || !strings.Contains(out, "DNS 127.0.0.1:5335") {
		t.Fatalf("missing listener addresses:\n%s", out)
	}
	if !strings.Contains(out, "already in use") {
		t.Fatalf("missing fallback explanation:\n%s", out)
	}
	if passed != 1 || warnings != 1 {
		t.Fatalf("unexpected counters: passed=%d warnings=%d", passed, warnings)
	}

	buf.Reset()
	passed, warnings = 0, 0
	printDoctorListeners(&buf, &daemon.StatusResponse{}, &passed, &warnings)
	if !strings.Contains(buf.String(), "listener metadata unavailable") {
		t.Fatalf("missing metadata should warn, not claim listeners:\n%s", buf.String())
	}
	if passed != 0 || warnings != 1 {
		t.Fatalf("unexpected counters for missing metadata: passed=%d warnings=%d", passed, warnings)
	}
}

func TestDoctorRunningDaemon(t *testing.T) {
	routePort := reservePort(t)
	cfgPath := writeDoctorConfig(t, proxy.FallbackPort, reserveUDPPort(t), map[string]int{"app.localhost": routePort})
	useConfigPath(t, cfgPath)

	e := router.NewEngine()
	if _, err := e.AddRoute("app.localhost", "static", routePort, router.RouteStatic); err != nil {
		t.Fatalf("AddRoute: %v", err)
	}
	dnsAddr := startDoctorDNS(t, e)
	startTestDaemonWithRuntime(t, e, daemon.RuntimeInfo{
		ProxyAddr:           "127.0.0.1:8080",
		DNSAddr:             dnsAddr,
		ConfiguredProxyPort: proxy.FallbackPort,
	}, cfgPath)

	var buf bytes.Buffer
	if err := runDoctor(testCmd(context.Background(), &buf), nil); err != nil {
		t.Fatalf("doctor failed:\n%s\nerror: %v", buf.String(), err)
	}
	out := buf.String()
	for _, want := range []string{
		"Daemon", "running (PID",
		"Listeners", "proxy 127.0.0.1:8080", dnsAddr,
		"Embedded DNS", "System DNS",
		"representative test route app.localhost resolves to 127.0.0.1 via embedded DNS",
		"via system resolver",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("doctor output missing %q:\n%s", want, out)
		}
	}
	for _, unwanted := range []string{"cannot verify embedded DNS", "differs from daemon-loaded", "not running"} {
		if strings.Contains(out, unwanted) {
			t.Fatalf("doctor output should not contain %q:\n%s", unwanted, out)
		}
	}
}

func TestDoctorRunningDNSFailure(t *testing.T) {
	shortRuntimeDir(t)
	e := router.NewEngine()
	if _, err := e.AddRoute("app.localhost", "static", reservePort(t), router.RouteStatic); err != nil {
		t.Fatalf("AddRoute: %v", err)
	}
	startTestDaemonWithRuntime(t, e, daemon.RuntimeInfo{}, "devtether.yaml")

	var buf bytes.Buffer
	passed, warnings, failed := 0, 0, 0
	status := &daemon.StatusResponse{DNSAddr: fmt.Sprintf("127.0.0.1:%d", reserveUDPPort(t))}
	doctorRunningDNSCheck(context.Background(), &buf, status, &passed, &warnings, &failed)
	out := buf.String()
	if !strings.Contains(out, "Embedded DNS") || !strings.Contains(out, "System DNS") || !strings.Contains(out, "representative test route app.localhost does not resolve via embedded DNS") || !strings.Contains(out, "via system resolver") {
		t.Fatalf("expected embedded DNS failure plus system DNS diagnostic:\n%s", out)
	}
	if failed != 1 {
		t.Fatalf("unexpected failed count: %d", failed)
	}
}

func TestDoctorRunningListRoutesFailure(t *testing.T) {
	shortRuntimeDir(t)
	if _, err := daemon.RuntimeDir(); err != nil {
		t.Fatalf("RuntimeDir: %v", err)
	}
	socketPath, err := daemon.SocketPath()
	if err != nil {
		t.Fatalf("SocketPath: %v", err)
	}
	ln, err := new(net.ListenConfig).Listen(context.Background(), "unix", socketPath)
	if err != nil {
		t.Fatalf("listen unix: %v", err)
	}

	cfgPath := writeDoctorConfig(t, reservePort(t), reserveUDPPort(t), nil)
	useConfigPath(t, cfgPath)
	status := &daemon.StatusResponse{
		PID:        123,
		ConfigPath: cfgPath,
		ProxyAddr:  "127.0.0.1:8080",
		DNSAddr:    "127.0.0.1:5335",
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/status", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(status)
	})
	mux.HandleFunc("/routes", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "routes unavailable", http.StatusInternalServerError)
	})
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: time.Second}
	go func() { _ = srv.Serve(ln) }()
	t.Cleanup(func() { _ = srv.Close() })

	var buf bytes.Buffer
	err = runDoctor(testCmd(context.Background(), &buf), nil)
	var failErr *DoctorFailuresError
	if !errors.As(err, &failErr) || failErr.Count != 1 {
		t.Fatalf("expected one doctor failure, got %v", err)
	}
	if out := buf.String(); !strings.Contains(out, "cannot list live routes") {
		t.Fatalf("expected live-route retrieval failure:\n%s", out)
	}
}

func TestDoctorStoppedDaemon(t *testing.T) {
	shortRuntimeDir(t)
	proxyPort := reservePort(t)
	dnsPort := reserveUDPPort(t)
	cfgPath := writeDoctorConfig(t, proxyPort, dnsPort, nil)
	useConfigPath(t, cfgPath)

	var buf bytes.Buffer
	if err := runDoctor(testCmd(context.Background(), &buf), nil); err != nil {
		t.Fatalf("doctor failed for stopped daemon:\n%s\nerror: %v", buf.String(), err)
	}
	out := buf.String()
	for _, want := range []string{"Daemon", "not running", "DNS Route", "DNS Port", "no configured .localhost route", "representative DNS check"} {
		if !strings.Contains(out, want) {
			t.Fatalf("doctor output missing %q:\n%s", want, out)
		}
	}
	if runtime.GOOS == "linux" {
		for _, want := range []string{"Setcap", "not needed for unprivileged binds"} {
			if !strings.Contains(out, want) {
				t.Fatalf("doctor output missing %q:\n%s", want, out)
			}
		}
		if strings.Contains(out, "cap_net_bind_service") {
			t.Fatalf("unprivileged doctor output should not mention setcap capability:\n%s", out)
		}
	}
	if strings.Contains(out, "IPC unavailable") {
		t.Fatalf("stopped daemon must not be reported as unreachable:\n%s", out)
	}
}

func TestDoctorStoppedDNSCheck(t *testing.T) {
	var buf bytes.Buffer
	warnings := 0
	doctorStoppedDNSCheck(context.Background(), &buf, &config.Config{Routes: map[string]int{"app.localhost": 3000}}, &warnings)
	out := buf.String()
	for _, want := range []string{"System DNS", "embedded DNS requires a running daemon", "representative test route app.localhost", "system resolver"} {
		if !strings.Contains(out, want) {
			t.Fatalf("stopped DNS output missing %q:\n%s", want, out)
		}
	}
	if warnings != 1 {
		t.Fatalf("unexpected warning count: %d", warnings)
	}
}

func TestPrivilegedBindsConfigured(t *testing.T) {
	tests := []struct {
		name      string
		proxyPort int
		cfg       *config.Config
		want      bool
	}{
		{name: "privileged proxy port", proxyPort: 80, cfg: &config.Config{DNS: config.DNSConfig{Bind: config.DefaultDNSBind}}, want: true},
		{name: "unprivileged binds", proxyPort: proxy.FallbackPort, cfg: &config.Config{DNS: config.DNSConfig{Bind: config.DefaultDNSBind}}, want: false},
		{name: "privileged DNS bind", proxyPort: proxy.FallbackPort, cfg: &config.Config{DNS: config.DNSConfig{Bind: "127.0.0.1:53"}}, want: true},
		{name: "nil config with unprivileged proxy", proxyPort: proxy.FallbackPort, cfg: nil, want: false},
		{name: "unparseable DNS bind", proxyPort: proxy.FallbackPort, cfg: &config.Config{DNS: config.DNSConfig{Bind: "invalid"}}, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := privilegedBindsConfigured(tt.proxyPort, tt.cfg); got != tt.want {
				t.Fatalf("privilegedBindsConfigured() = %v, want %v", got, tt.want)
			}
		})
	}
}
