package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/ivin-titus/devtether/internal/daemon"
)

func TestRenderStatusRuntimeFields(t *testing.T) {
	var buf bytes.Buffer
	renderStatus(&buf, &daemon.StatusResponse{
		PID:                 1234,
		Uptime:              "2m",
		Routes:              2,
		MemAlloc:            4 * 1024 * 1024,
		ConfigPath:          "/tmp/project/devtether.yaml",
		ProxyAddr:           "127.0.0.1:8080",
		DNSAddr:             "127.0.0.1:5335",
		ConfiguredProxyPort: 80,
		ProxyFallbackReason: fallbackReasonOccupied,
	})
	out := buf.String()
	for _, want := range []string{
		"Config", "/tmp/project/devtether.yaml",
		"Proxy", "127.0.0.1:8080",
		"DNS", "127.0.0.1:5335",
		"Fallback", "already in use",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("status output missing %q:\n%s", want, out)
		}
	}
}

func TestRenderStatusOmitsFallbackWithoutReason(t *testing.T) {
	var buf bytes.Buffer
	renderStatus(&buf, &daemon.StatusResponse{
		PID:        1234,
		Uptime:     "2m",
		ConfigPath: "/tmp/project/devtether.yaml",
		ProxyAddr:  "127.0.0.1:8080",
		DNSAddr:    "127.0.0.1:5335",
	})
	if strings.Contains(buf.String(), "Fallback") {
		t.Fatalf("status output should omit fallback row without a reason:\n%s", buf.String())
	}
}

func TestRenderStatusMissingRuntimeMetadata(t *testing.T) {
	var buf bytes.Buffer
	renderStatus(&buf, &daemon.StatusResponse{PID: 1234, Uptime: "2m"})
	out := buf.String()
	for _, want := range []string{"Config", "unknown", "Proxy", "DNS"} {
		if !strings.Contains(out, want) {
			t.Fatalf("status output missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "127.0.0.1") {
		t.Fatalf("status output must not invent listener addresses:\n%s", out)
	}
}
