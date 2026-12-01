package proxy

import (
	"bufio"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"
	"unicode"

	"github.com/ivin-titus/devtether/internal/logger"
)

// loggingResponseWriter wraps an http.ResponseWriter to capture the HTTP
// status code and response size.
type loggingResponseWriter struct {
	http.ResponseWriter
	statusCode   int
	bytesWritten int
	wroteHeader  bool
	proxyError   bool
	hijacked     bool
}

func newLoggingResponseWriter(w http.ResponseWriter) *loggingResponseWriter {
	return &loggingResponseWriter{ResponseWriter: w}
}

func (lrw *loggingResponseWriter) WriteHeader(code int) {
	if code >= 100 && code <= 199 && code != http.StatusSwitchingProtocols {
		if lrw.wroteHeader {
			return
		}
		lrw.ResponseWriter.WriteHeader(code)
		return
	}
	if lrw.wroteHeader {
		return
	}
	lrw.wroteHeader = true
	lrw.statusCode = code
	lrw.ResponseWriter.WriteHeader(code)
}

func (lrw *loggingResponseWriter) Write(b []byte) (int, error) {
	if !lrw.wroteHeader {
		lrw.WriteHeader(http.StatusOK)
	}
	size, err := lrw.ResponseWriter.Write(b)
	lrw.bytesWritten += size
	return size, err
}

// HeadersSent reports whether HTTP headers have already been written to the client.
// Used by the ErrorHandler to detect mid-stream failures (ADR-008).
func (lrw *loggingResponseWriter) HeadersSent() bool {
	return lrw.wroteHeader
}

// Unwrap exposes the underlying http.ResponseWriter to http.ResponseController,
// allowing standard library proxies to successfully hijack the connection for
// WebSockets (e.g., Next.js HMR) without breaking byte-tracking middleware.
func (lrw *loggingResponseWriter) Unwrap() http.ResponseWriter {
	return lrw.ResponseWriter
}

// Hijack delegates to the underlying writer. A successful hijack means the
// connection is owned by the protocol handler, not that the 101 handshake has
// been written and flushed; keep the outcome neutral for access logging.
func (lrw *loggingResponseWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	hj, ok := lrw.ResponseWriter.(http.Hijacker)
	if !ok {
		return nil, nil, http.ErrNotSupported
	}
	conn, brw, err := hj.Hijack()
	if err != nil {
		return nil, nil, err
	}
	lrw.wroteHeader = true
	lrw.hijacked = true
	return conn, brw, nil
}

func (lrw *loggingResponseWriter) markProxyError() {
	lrw.proxyError = true
}

// sanitize removes terminal control characters from untrusted user input
// before it is embedded in single-line log messages. It is not limited to
// CRLF: all Unicode control runes are stripped.
func sanitize(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, s)
}

// LoggingMiddleware wraps an http.Handler to provide access logging.
// Informational 1xx responses other than 101 do not commit the final
// response; an explicit 101 or the first final status does. A successful
// hijack is tracked separately and reported as a neutral outcome rather than
// a fabricated final status.
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		lrw := newLoggingResponseWriter(w)

		next.ServeHTTP(lrw, r)

		duration := time.Since(start).Milliseconds()
		cleanMethod := sanitize(r.Method)
		cleanHost := sanitize(r.Host)
		cleanPath := sanitize(r.URL.Path)
		if r.URL.RawQuery != "" {
			cleanPath += "?" + sanitize(r.URL.RawQuery)
		}

		if lrw.statusCode == 0 {
			if !lrw.hijacked {
				return
			}
			logger.New("proxy").Debug(fmt.Sprintf("%s %s%s → hijacked (%dms)", cleanMethod, cleanHost, cleanPath, duration))
			return
		}

		// Proxy-generated failures already have one throttled WARN diagnostic;
		// keep their per-request summaries out of default-mode output.
		logLvl := "INFO"
		if lrw.proxyError {
			logLvl = "DEBUG"
		} else if lrw.statusCode >= 500 {
			logLvl = "ERROR"
		} else if lrw.statusCode >= 400 {
			logLvl = "WARN"
		} else {
			dest := r.Header.Get("Sec-Fetch-Dest")
			conn := strings.ToLower(r.Header.Get("Connection"))
			// Downgrade framework assets and HMR WebSockets to DEBUG.
			if dest == "script" || dest == "style" || dest == "image" || dest == "font" || strings.Contains(conn, "upgrade") {
				logLvl = "DEBUG"
			}
		}

		// Emit: [proxy] GET api.localhost/v1 → 200 OK (45ms)
		msg := fmt.Sprintf("%s %s%s → %d %s (%dms)",
			cleanMethod,
			cleanHost,
			cleanPath,
			lrw.statusCode,
			http.StatusText(lrw.statusCode),
			duration,
		)

		accessLog := logger.New("proxy")
		switch logLvl {
		case "DEBUG":
			accessLog.Debug(msg)
		case "WARN":
			accessLog.Warn(msg)
		case "ERROR":
			accessLog.Error(msg, nil)
		default:
			accessLog.Info(msg)
		}
	})
}
