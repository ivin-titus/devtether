package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var testBinary string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "devtether-main-test-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	wd, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		_ = os.RemoveAll(dir)
		os.Exit(1)
	}
	testBinary = filepath.Join(dir, "devtether")
	//nolint:gosec // Test fixture: builds the package under test.
	build := exec.CommandContext(context.Background(), "go", "build", "-o", testBinary, ".")
	build.Dir = wd
	if out, err := build.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "go build: %v\n%s\n", err, out)
		_ = os.RemoveAll(dir)
		os.Exit(1)
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

type isoEnv struct {
	work       string
	env        []string
	runtimeDir string
}

func newIsoEnv(t *testing.T) isoEnv {
	t.Helper()
	work := t.TempDir()
	// Keep the runtime base short: Darwin's Unix socket sun_path is 104 bytes,
	// and t.TempDir() paths can exceed it once devtether/devtether.sock is appended.
	xdg, err := os.MkdirTemp("/tmp", "dt-")
	if err != nil {
		t.Fatalf("mkdir XDG_RUNTIME_DIR: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(xdg) })
	//nolint:gosec // Test fixture: XDG_RUNTIME_DIR must be exactly 0700.
	if err := os.Chmod(xdg, 0700); err != nil {
		t.Fatalf("chmod XDG_RUNTIME_DIR: %v", err)
	}
	runtimeDir := filepath.Join(xdg, "devtether")
	if err := os.Mkdir(runtimeDir, 0700); err != nil {
		t.Fatalf("mkdir runtime leaf: %v", err)
	}
	tmp := filepath.Join(work, "tmp")
	if err := os.Mkdir(tmp, 0700); err != nil {
		t.Fatalf("mkdir TMPDIR: %v", err)
	}
	return isoEnv{
		work:       work,
		env:        cleanEnv("XDG_RUNTIME_DIR="+xdg, "TMPDIR="+tmp, "NO_COLOR=1"),
		runtimeDir: runtimeDir,
	}
}

func cleanEnv(extra ...string) []string {
	skip := map[string]bool{
		"XDG_RUNTIME_DIR":      true,
		"TMPDIR":               true,
		"NO_COLOR":             true,
		"DEVTETHER_FOREGROUND": true,
		"DEVTETHER_FORKED":     true,
	}
	env := make([]string, 0, len(os.Environ())+len(extra))
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		if !skip[k] {
			env = append(env, kv)
		}
	}
	return append(env, extra...)
}

type cliResult struct {
	stdout string
	stderr string
	code   int
}

func runCLI(t *testing.T, iso isoEnv, timeout time.Duration, args ...string) cliResult {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	//nolint:gosec // Test fixture: executes the built binary under test.
	cmd := exec.CommandContext(ctx, testBinary, args...)
	cmd.Dir = iso.work
	cmd.Env = iso.env
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	res := cliResult{stdout: stdout.String(), stderr: stderr.String(), code: 0}
	if err == nil {
		return res
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && exitErr.ExitCode() >= 0 {
		res.code = exitErr.ExitCode()
		return res
	}
	t.Fatalf("run %v: %v\nstdout:\n%s\nstderr:\n%s", args, err, res.stdout, res.stderr)
	return res
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0750); err != nil {
		t.Fatalf("mkdir for %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func freeTCPPort(t *testing.T) int {
	t.Helper()
	ln, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("freeTCPPort: %v", err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	if err := ln.Close(); err != nil {
		t.Fatalf("close TCP listener: %v", err)
	}
	return port
}

func freeUDPPort(t *testing.T) int {
	t.Helper()
	pc, err := (&net.ListenConfig{}).ListenPacket(context.Background(), "udp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("freeUDPPort: %v", err)
	}
	port := pc.LocalAddr().(*net.UDPAddr).Port
	if err := pc.Close(); err != nil {
		t.Fatalf("close UDP socket: %v", err)
	}
	return port
}

func TestCLIErrorVisibility(t *testing.T) {
	type setup func(t *testing.T, iso isoEnv) []string
	tests := []struct {
		name       string
		timeout    time.Duration
		setup      setup
		wantCode   int
		wantStderr []string
		wantStdout []string
	}{
		{
			name:    "up missing config",
			timeout: 10 * time.Second,
			setup: func(t *testing.T, iso isoEnv) []string {
				return []string{"up", "--config", filepath.Join(iso.work, "missing.yaml")}
			},
			wantCode:   1,
			wantStderr: []string{"not found", "devtether init"},
		},
		{
			name:       "status daemon absent",
			timeout:    10 * time.Second,
			setup:      func(t *testing.T, iso isoEnv) []string { return []string{"status"} },
			wantCode:   1,
			wantStderr: []string{"DevTether daemon is not running"},
		},
		{
			name:       "routes check daemon absent",
			timeout:    10 * time.Second,
			setup:      func(t *testing.T, iso isoEnv) []string { return []string{"routes", "--check"} },
			wantCode:   1,
			wantStderr: []string{"DevTether daemon is not running"},
		},
		{
			name:    "routes invalid config",
			timeout: 10 * time.Second,
			setup: func(t *testing.T, iso isoEnv) []string {
				path := filepath.Join(iso.work, "bad.yaml")
				writeFile(t, path, "routes: [\n")
				return []string{"routes", "--config", path}
			},
			wantCode:   1,
			wantStderr: []string{"config error"},
		},
		{
			name:    "routes add invalid port",
			timeout: 10 * time.Second,
			setup: func(t *testing.T, iso isoEnv) []string {
				return []string{"routes", "add", "live.localhost", "notaport"}
			},
			wantCode:   1,
			wantStderr: []string{`invalid port "notaport": must be an integer`},
		},
		{
			name:       "routes add daemon absent",
			timeout:    10 * time.Second,
			setup:      func(t *testing.T, iso isoEnv) []string { return []string{"routes", "add", "live.localhost", "18080"} },
			wantCode:   1,
			wantStderr: []string{"DevTether daemon is not running"},
		},
		{
			name:       "routes remove daemon absent",
			timeout:    10 * time.Second,
			setup:      func(t *testing.T, iso isoEnv) []string { return []string{"routes", "remove", "missing.localhost"} },
			wantCode:   1,
			wantStderr: []string{"DevTether daemon is not running"},
		},
		{
			name:    "logs missing log file",
			timeout: 10 * time.Second,
			setup: func(t *testing.T, iso isoEnv) []string {
				return []string{"logs", "--config", filepath.Join(iso.work, "missing.yaml")}
			},
			wantCode:   1,
			wantStderr: []string{"no log file found"},
		},
		{
			name:    "init existing config",
			timeout: 10 * time.Second,
			setup: func(t *testing.T, iso isoEnv) []string {
				path := filepath.Join(iso.work, "devtether.yaml")
				writeFile(t, path, "routes: {}\n")
				return []string{"init", "--config", path}
			},
			wantCode:   1,
			wantStderr: []string{"already exists"},
		},
		{
			name:    "doctor occupied dns bind",
			timeout: 15 * time.Second,
			setup: func(t *testing.T, iso isoEnv) []string {
				pc, err := (&net.ListenConfig{}).ListenPacket(context.Background(), "udp", "127.0.0.1:0")
				if err != nil {
					t.Fatalf("reserve DNS UDP port: %v", err)
				}
				t.Cleanup(func() { _ = pc.Close() })
				dnsPort := pc.LocalAddr().(*net.UDPAddr).Port
				proxyPort := freeTCPPort(t)
				path := filepath.Join(iso.work, "devtether.yaml")
				writeFile(t, path, fmt.Sprintf("proxy:\n  port: %d\ndns:\n  bind: \"127.0.0.1:%d\"\nroutes: {}\n", proxyPort, dnsPort))
				return []string{"doctor", "--config", path}
			},
			wantCode:   1,
			wantStderr: []string{"doctor found", "failed checks"},
			wantStdout: []string{"DNS Port", "unavailable"},
		},
		{
			name:    "down ipc refused fallback unavailable",
			timeout: 10 * time.Second,
			setup: func(t *testing.T, iso isoEnv) []string {
				socketPath := filepath.Join(iso.runtimeDir, "devtether.sock")
				ln, err := (&net.ListenConfig{}).Listen(context.Background(), "unix", socketPath)
				if err != nil {
					t.Fatalf("listen fake IPC socket: %v", err)
				}
				t.Cleanup(func() { _ = ln.Close() })
				go func() {
					for {
						conn, err := ln.Accept()
						if err != nil {
							return
						}
						_ = conn.Close()
					}
				}()
				return []string{"down"}
			},
			wantCode:   1,
			wantStderr: []string{"daemon did not accept the IPC shutdown request", "no PID fallback"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			iso := newIsoEnv(t)
			args := tt.setup(t, iso)
			res := runCLI(t, iso, tt.timeout, args...)
			if res.code != tt.wantCode {
				t.Fatalf("exit code = %d, want %d\nargs: %v\nstdout:\n%s\nstderr:\n%s", res.code, tt.wantCode, args, res.stdout, res.stderr)
			}
			for _, want := range tt.wantStderr {
				if !strings.Contains(res.stderr, want) {
					t.Errorf("stderr missing %q\nargs: %v\nstderr:\n%s", want, args, res.stderr)
				}
			}
			for _, want := range tt.wantStdout {
				if !strings.Contains(res.stdout, want) {
					t.Errorf("stdout missing %q\nargs: %v\nstdout:\n%s", want, args, res.stdout)
				}
			}
		})
	}
}

func TestRoutesCheckOfflineExitCode(t *testing.T) {
	iso := newIsoEnv(t)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		//nolint:gosec // Test fixture: stops the isolated daemon if it started.
		cmd := exec.CommandContext(ctx, testBinary, "down")
		cmd.Dir = iso.work
		cmd.Env = iso.env
		_, _ = cmd.CombinedOutput()
	})
	proxyPort := freeTCPPort(t)
	dnsPort := freeUDPPort(t)
	backendPort := freeTCPPort(t)
	for backendPort == proxyPort {
		backendPort = freeTCPPort(t)
	}

	cfgPath := filepath.Join(iso.work, "devtether.yaml")
	writeFile(t, cfgPath, fmt.Sprintf("proxy:\n  port: %d\ndns:\n  bind: \"127.0.0.1:%d\"\nroutes:\n  down.localhost: %d\n", proxyPort, dnsPort, backendPort))

	up := runCLI(t, iso, 30*time.Second, "up", "-d", "--config", cfgPath)
	if up.code != 0 {
		t.Fatalf("up -d exit = %d\nstdout:\n%s\nstderr:\n%s", up.code, up.stdout, up.stderr)
	}

	res := runCLI(t, iso, 20*time.Second, "routes", "--check", "--config", cfgPath)
	if res.code != 2 {
		t.Fatalf("routes --check exit = %d, want 2\nstdout:\n%s\nstderr:\n%s", res.code, res.stdout, res.stderr)
	}
	if !strings.Contains(res.stderr, "one or more backends are unavailable or unchecked") {
		t.Errorf("stderr missing routes --check failure summary\nstderr:\n%s", res.stderr)
	}
	if !strings.Contains(res.stdout, "Summary: 0 online, 1 offline, 0 unknown") {
		t.Errorf("stdout missing offline summary\nstdout:\n%s", res.stdout)
	}
}
