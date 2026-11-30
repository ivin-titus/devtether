package proxy

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ivin-titus/devtether/internal/health"
	"github.com/ivin-titus/devtether/internal/router"
)

func captureProxyLogs(t *testing.T, debug bool) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	level := slog.LevelInfo
	if debug {
		level = slog.LevelDebug
	}
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: level})))
	t.Cleanup(func() { slog.SetDefault(old) })
	return &buf
}

func closedTCPPort(t *testing.T) int {
	t.Helper()
	l, err := new(net.ListenConfig).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	if err := l.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	return port
}

type forwardedCapture struct {
	mu          sync.Mutex
	host        string
	backendHost string
	xfHost      string
	xfHostCount int
	xfFor       string
	xfProto     string
	xfPort      string
	forwarded   string
	method      string
	uri         string
	body        string
}

type hijackResponseWriter struct {
	header http.Header
}

func (h *hijackResponseWriter) Header() http.Header {
	if h.header == nil {
		h.header = make(http.Header)
	}
	return h.header
}

func (h *hijackResponseWriter) Write(b []byte) (int, error) { return len(b), nil }
func (h *hijackResponseWriter) WriteHeader(int)             {}

func (h *hijackResponseWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	client, backend := net.Pipe()
	go func() {
		_, _ = io.Copy(io.Discard, backend)
		_ = backend.Close()
	}()
	return client, bufio.NewReadWriter(bufio.NewReader(client), bufio.NewWriter(client)), nil
}

func proxyRequest(t *testing.T, proxyURL, host, method, path, body string, spoof bool) *http.Response {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var rdr io.Reader
	if body != "" {
		rdr = strings.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, proxyURL+path, rdr)
	if err != nil {
		t.Fatalf("failed to create request: %v", err)
	}
	req.Host = host
	if spoof {
		req.Header.Set("Forwarded", `for=203.0.113.9;host=evil.example;proto=https`)
		req.Header.Set("X-Forwarded-For", "203.0.113.9")
		req.Header.Set("X-Forwarded-Host", "evil.example")
		req.Header.Add("X-Forwarded-Host", "evil2.example")
		req.Header.Set("X-Forwarded-Proto", "https")
		req.Header.Set("X-Forwarded-Port", "443")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("proxy request failed: %v", err)
	}
	return resp
}

func TestForwardedHeadersPreserveAuthorityAndTrust(t *testing.T) {
	var captured forwardedCapture
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		captured.mu.Lock()
		captured.host = r.Host
		captured.backendHost = r.Host
		captured.xfHost = r.Header.Get("X-Forwarded-Host")
		captured.xfHostCount = len(r.Header.Values("X-Forwarded-Host"))
		captured.xfFor = r.Header.Get("X-Forwarded-For")
		captured.xfProto = r.Header.Get("X-Forwarded-Proto")
		captured.xfPort = r.Header.Get("X-Forwarded-Port")
		captured.forwarded = r.Header.Get("Forwarded")
		captured.method = r.Method
		captured.uri = r.URL.RequestURI()
		captured.body = string(body)
		captured.mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	defer backend.Close()
	proxySrv := newTestProxy(t, backendPort(t, backend))
	defer proxySrv.Close()

	wantBackendHost := fmt.Sprintf("127.0.0.1:%d", backendPort(t, backend))
	cases := []struct {
		host   string
		wantXF string
	}{
		{"app.localhost", "app.localhost"},
		{"app.localhost:8080", "app.localhost:8080"},
		{"app.localhost:80", "app.localhost:80"},
		{"APP.LOCALHOST.:8080", "APP.LOCALHOST.:8080"},
	}
	for _, tc := range cases {
		resp := proxyRequest(t, proxySrv.URL, tc.host, http.MethodGet, "/ok", "", false)
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("host %q: status = %d", tc.host, resp.StatusCode)
		}
		captured.mu.Lock()
		if captured.xfHost != tc.wantXF || captured.xfHostCount != 1 {
			t.Fatalf("host %q: X-Forwarded-Host = %q count=%d; want %q count=1", tc.host, captured.xfHost, captured.xfHostCount, tc.wantXF)
		}
		if captured.backendHost != wantBackendHost {
			t.Fatalf("host %q: backend Host = %q; want %q", tc.host, captured.backendHost, wantBackendHost)
		}
		captured.mu.Unlock()
	}

	resp := proxyRequest(t, proxySrv.URL, "app.localhost:8080", http.MethodPost, "/submit?x=1&y=2", "hello", true)
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("spoofed request status = %d", resp.StatusCode)
	}
	captured.mu.Lock()
	defer captured.mu.Unlock()
	if captured.xfHost != "app.localhost:8080" || captured.xfHostCount != 1 {
		t.Fatalf("spoofed X-Forwarded-Host = %q count=%d; want app.localhost:8080 count=1", captured.xfHost, captured.xfHostCount)
	}
	if captured.xfFor == "" || strings.Contains(captured.xfFor, "203.0.113.9") || strings.Contains(captured.xfFor, ", ") {
		t.Fatalf("X-Forwarded-For = %q; want immediate peer only", captured.xfFor)
	}
	if captured.xfProto != "http" {
		t.Fatalf("X-Forwarded-Proto = %q; want http", captured.xfProto)
	}
	if captured.xfPort != "" || captured.forwarded != "" {
		t.Fatalf("untrusted forwarding headers survived: port=%q forwarded=%q", captured.xfPort, captured.forwarded)
	}
	if captured.method != http.MethodPost || captured.uri != "/submit?x=1&y=2" || captured.body != "hello" {
		t.Fatalf("request not preserved: method=%q uri=%q body=%q", captured.method, captured.uri, captured.body)
	}
}

func TestMalformedAuthorityResponses(t *testing.T) {
	engine := router.NewEngine()
	handler := NewHandler(engine, health.NewTracker())
	tests := []struct {
		host string
		want int
	}{
		{"app.localhost:abc", http.StatusBadRequest},
		{"app.localhost:0", http.StatusBadRequest},
		{"app.localhost:65536", http.StatusBadRequest},
		{"app.localhost:", http.StatusBadRequest},
		{"app.localhost:80:80", http.StatusBadRequest},
		{"::1", http.StatusBadRequest},
		{"[::1", http.StatusBadRequest},
		{"[::1]x", http.StatusBadRequest},
		{"[127.0.0.1]", http.StatusBadRequest},
		{"app%2elocalhost", http.StatusBadRequest},
		{"app.localhöst", http.StatusBadRequest},
		{":8080", http.StatusBadRequest},
		{"example.com:8080", http.StatusNotFound},
		{"[::1]", http.StatusNotFound},
	}
	for _, tc := range tests {
		t.Run(tc.host, func(t *testing.T) {
			req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "http://proxy.invalid/", nil)
			req.Host = tc.host
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("Host %q status = %d; want %d", tc.host, rec.Code, tc.want)
			}
		})
	}
}

func TestProxyErrorLoggingThrottleAndNamespace(t *testing.T) {
	closedPort := closedTCPPort(t)
	engine := router.NewEngine()
	if _, err := engine.AddRoute(testHost, "closed", closedPort, router.RouteStatic); err != nil {
		t.Fatalf("AddRoute: %v", err)
	}
	tracker := health.NewTracker()
	tracker.Register(testHost, 1)
	logs := captureProxyLogs(t, false)
	handler := LoggingMiddleware(NewHandler(engine, tracker))

	for i := 0; i < 2; i++ {
		req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "http://proxy.local/", nil)
		req.Host = testHost
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadGateway {
			t.Fatalf("request %d status = %d; want 502", i, rec.Code)
		}
	}
	out := logs.String()
	if strings.Count(out, "proxy request failed:") != 1 {
		t.Fatalf("expected one throttled diagnostic, got logs:\n%s", out)
	}
	if !strings.Contains(out, "[proxy]") || strings.Contains(out, "[access]") {
		t.Fatalf("access summary namespace incorrect:\n%s", out)
	}
	if strings.Count(out, "level=WARN") != 1 || strings.Count(out, "level=") != 1 {
		t.Fatalf("expected exactly one default-mode WARN record, got logs:\n%s", out)
	}
	if strings.Contains(out, "level=ERROR") || strings.Contains(out, "level=DEBUG") || strings.Contains(out, "error=") {
		t.Fatalf("default-mode output leaked ERROR/DEBUG/raw diagnostics:\n%s", out)
	}
}

func TestProxyErrorVerboseDiagnostic(t *testing.T) {
	closedPort := closedTCPPort(t)
	engine := router.NewEngine()
	if _, err := engine.AddRoute(testHost, "closed", closedPort, router.RouteStatic); err != nil {
		t.Fatalf("AddRoute: %v", err)
	}
	tracker := health.NewTracker()
	tracker.Register(testHost, 1)
	logs := captureProxyLogs(t, true)
	handler := LoggingMiddleware(NewHandler(engine, tracker))

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "http://proxy.local/", nil)
	req.Host = testHost
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("status = %d; want 502", rec.Code)
	}
	out := logs.String()
	if strings.Count(out, "level=WARN") != 1 || !strings.Contains(out, "proxy request failed:") {
		t.Fatalf("missing throttled WARN diagnostic:\n%s", out)
	}
	if strings.Count(out, "level=DEBUG") != 2 || !strings.Contains(out, "error=") || !strings.Contains(out, "→ 502 Bad Gateway") {
		t.Fatalf("verbose raw diagnostic/access summary missing:\n%s", out)
	}
	if strings.Contains(out, "level=ERROR") {
		t.Fatalf("proxy-generated 502 emitted ERROR in verbose mode:\n%s", out)
	}
}

func TestBackendGeneratedBadGatewayStaysError(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer backend.Close()
	engine := router.NewEngine()
	if _, err := engine.AddRoute(testHost, "backend-502", backendPort(t, backend), router.RouteStatic); err != nil {
		t.Fatalf("AddRoute: %v", err)
	}
	logs := captureProxyLogs(t, false)
	handler := LoggingMiddleware(NewHandler(engine, health.NewTracker()))

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "http://proxy.local/", nil)
	req.Host = testHost
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("status = %d; want 502", rec.Code)
	}
	out := logs.String()
	if strings.Count(out, "level=ERROR") != 1 || strings.Count(out, "level=") != 1 || !strings.Contains(out, "→ 502") {
		t.Fatalf("backend-generated 502 not logged exactly once as ERROR:\n%s", out)
	}
	if strings.Contains(out, "proxy request failed:") || strings.Contains(out, "level=WARN") || strings.Contains(out, "level=DEBUG") {
		t.Fatalf("backend-generated 502 produced proxy diagnostic or non-ERROR summary:\n%s", out)
	}
}

func TestProxyErrorThrottleIndependentTargets(t *testing.T) {
	engine := router.NewEngine()
	tracker := health.NewTracker()
	for _, domain := range []string{"a.localhost", "b.localhost"} {
		inc, err := engine.AddRoute(domain, domain, closedTCPPort(t), router.RouteStatic)
		if err != nil {
			t.Fatalf("AddRoute %s: %v", domain, err)
		}
		tracker.Register(domain, inc)
	}
	logs := captureProxyLogs(t, false)
	handler := LoggingMiddleware(NewHandler(engine, tracker))

	for _, req := range []struct{ host, path string }{
		{"a.localhost", "/a"},
		{"b.localhost", "/b"},
		{"a.localhost", "/a2"},
	} {
		httpReq := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "http://proxy.local"+req.path, nil)
		httpReq.Host = req.host
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httpReq)
		if rec.Code != http.StatusBadGateway {
			t.Fatalf("%s status = %d; want 502", req.host, rec.Code)
		}
	}
	out := logs.String()
	if strings.Count(out, "proxy request failed:") != 2 || strings.Count(out, "level=WARN") != 2 || strings.Count(out, "level=") != 2 {
		t.Fatalf("independent targets should each log once with no default-mode summaries, got logs:\n%s", out)
	}
	if strings.Contains(out, "level=ERROR") || strings.Contains(out, "level=DEBUG") {
		t.Fatalf("independent target test leaked ERROR/DEBUG records:\n%s", out)
	}
}

func TestProxyErrorThrottleSharedTarget(t *testing.T) {
	engine := router.NewEngine()
	tracker := health.NewTracker()
	for _, domain := range []string{"shared-a.localhost", "shared-b.localhost"} {
		inc, err := engine.AddRoute(domain, domain, 1, router.RouteStatic)
		if err != nil {
			t.Fatalf("AddRoute %s: %v", domain, err)
		}
		tracker.Register(domain, inc)
	}
	logs := captureProxyLogs(t, false)
	h := NewHandler(engine, tracker)
	h.rp.Transport = roundTripFunc(func(*http.Request) (*http.Response, error) {
		return nil, dialOpError(errors.New("connection refused"))
	})
	handler := LoggingMiddleware(h)

	for _, req := range []struct{ host, path string }{
		{"shared-a.localhost", "/a"},
		{"shared-b.localhost", "/b"},
		{"shared-a.localhost", "/a2"},
	} {
		httpReq := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "http://proxy.local"+req.path, nil)
		httpReq.Host = req.host
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httpReq)
		if rec.Code != http.StatusBadGateway {
			t.Fatalf("%s status = %d; want 502", req.host, rec.Code)
		}
	}
	out := logs.String()
	if strings.Count(out, "proxy request failed:") != 1 || strings.Count(out, "level=WARN") != 1 || strings.Count(out, "level=") != 1 {
		t.Fatalf("shared target should throttle to one default-mode WARN diagnostic, got logs:\n%s", out)
	}
	if strings.Contains(out, "level=ERROR") || strings.Contains(out, "level=DEBUG") {
		t.Fatalf("shared target test leaked ERROR/DEBUG records:\n%s", out)
	}
}

func TestAccessLogSanitizesUntrustedMetadata(t *testing.T) {
	logs := captureProxyLogs(t, false)
	handler := LoggingMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "http://proxy.local/ok", nil)
	req.Method = "GE\x1bT"
	req.Host = "app\x1b.localhost"
	req.URL.Path = "/ok\x1b"
	req.URL.RawQuery = "q=\x1b"
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d; want 204", rec.Code)
	}
	out := logs.String()
	if strings.ContainsAny(out, "\x1b\x7f\r") {
		t.Fatalf("log output retained terminal control characters:\n%q", out)
	}
	if !strings.Contains(out, "GET app.localhost/ok?q= → 204 No Content") {
		t.Fatalf("sanitized access summary missing:\n%s", out)
	}
}

func TestAccessLogImplicitFinalStatus(t *testing.T) {
	logs := captureProxyLogs(t, false)
	handler := LoggingMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("ok"))
	}))
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "http://proxy.local/implicit", nil)
	req.Host = testHost
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d; want 200", rec.Code)
	}
	if !strings.Contains(logs.String(), "GET app.localhost/implicit → 200 OK") {
		t.Fatalf("implicit final status not logged:\n%s", logs.String())
	}
}

func TestAccessLogNoFinalResponseNoSummary(t *testing.T) {
	logs := captureProxyLogs(t, true)
	handler := LoggingMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "http://proxy.local/cancelled", nil)
	req.Host = testHost
	handler.ServeHTTP(httptest.NewRecorder(), req)
	if out := logs.String(); out != "" {
		t.Fatalf("response without final status produced access log:\n%s", out)
	}
}

func TestHijackedUpgradeLogsNeutralOutcome(t *testing.T) {
	logs := captureProxyLogs(t, true)
	var hijacked bool
	handler := LoggingMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hj, ok := w.(http.Hijacker)
		if !ok {
			return
		}
		conn, _, err := hj.Hijack()
		if err != nil {
			return
		}
		hijacked = true
		_ = conn.Close()
	}))
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "http://proxy.local/ws", nil)
	req.Host = testHost
	req.Header.Set("Upgrade", "websocket")
	req.Header.Set("Connection", "Upgrade")
	handler.ServeHTTP(&hijackResponseWriter{}, req)
	if !hijacked {
		t.Fatal("handler did not hijack")
	}
	out := logs.String()
	if !strings.Contains(out, "level=DEBUG") || !strings.Contains(out, "→ hijacked") {
		t.Fatalf("neutral hijack outcome missing:\n%s", out)
	}
	if strings.Contains(out, "101") || strings.Contains(out, "Switching Protocols") {
		t.Fatalf("hijack outcome fabricated a 101 response:\n%s", out)
	}
}

func TestThrottleCacheCooldownExpirationAndBounded(t *testing.T) {
	c := &throttleCache{}
	cooldown := time.Hour
	if c.LoggedRecently("a", cooldown) {
		t.Fatal("first call should not be throttled")
	}
	if !c.LoggedRecently("a", cooldown) {
		t.Fatal("second call inside cooldown should be throttled")
	}
	c.items["a"] = time.Now().Add(-2 * cooldown)
	if c.LoggedRecently("a", cooldown) {
		t.Fatal("call after cooldown expiration should not be throttled")
	}

	bounded := &throttleCache{}
	for i := 0; i < logCacheLimit+1; i++ {
		bounded.LoggedRecently(fmt.Sprintf("target-%d", i), cooldown)
	}
	if len(bounded.items) > logCacheLimit {
		t.Fatalf("throttle cache length = %d; want <= %d", len(bounded.items), logCacheLimit)
	}
}

func TestProxyErrorLoggingConcurrent(t *testing.T) {
	rt := roundTripFunc(func(*http.Request) (*http.Response, error) {
		return nil, dialOpError(dialTimeoutErr{})
	})
	proxySrv, _ := newProxyWithTransport(t, rt)
	defer proxySrv.Close()

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 5; j++ {
				resp := proxyGet(t, context.Background(), proxySrv.URL, "/")
				_ = resp.Body.Close()
				if resp.StatusCode != http.StatusBadGateway {
					t.Errorf("status = %d; want 502", resp.StatusCode)
					return
				}
			}
		}()
	}
	wg.Wait()
}

func TestInformationalResponseDoesNotBlockFinal(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusEarlyHints)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	defer backend.Close()
	proxySrv := newTestProxy(t, backendPort(t, backend))
	defer proxySrv.Close()

	resp := proxyGet(t, context.Background(), proxySrv.URL, "/")
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	if resp.StatusCode != http.StatusOK || string(body) != "ok" {
		t.Fatalf("status=%d body=%q; want 200 ok", resp.StatusCode, string(body))
	}
}

func TestFailedUpgradeDoesNotReport101(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hj, ok := w.(http.Hijacker)
		if !ok {
			http.Error(w, "no hijack", http.StatusInternalServerError)
			return
		}
		conn, brw, err := hj.Hijack()
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		_, _ = brw.WriteString("HTTP/1.1 101 Switching Protocols\r\nUpgrade: h2c\r\nConnection: Upgrade\r\n\r\n")
		_ = brw.Flush()
	}))
	defer backend.Close()
	proxySrv := newTestProxy(t, backendPort(t, backend))
	defer proxySrv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, err := (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, "tcp", strings.TrimPrefix(proxySrv.URL, "http://"))
	if err != nil {
		t.Fatalf("dial proxy: %v", err)
	}
	defer func() { _ = conn.Close() }()
	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	}
	_, _ = fmt.Fprintf(conn, "GET / HTTP/1.1\r\nHost: %s\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==\r\nSec-WebSocket-Version: 13\r\n\r\n", testHost)
	line, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		t.Fatalf("read status line: %v", err)
	}
	if !strings.Contains(line, "502") || strings.Contains(line, "101") {
		t.Fatalf("failed upgrade status line = %q; want 502", strings.TrimSpace(line))
	}
}
