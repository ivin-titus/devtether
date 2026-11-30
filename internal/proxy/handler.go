package proxy

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httputil"
	"sync"
	"syscall"
	"time"

	"github.com/ivin-titus/devtether/internal/health"
	"github.com/ivin-titus/devtether/internal/logger"
	"github.com/ivin-titus/devtether/internal/netutil"
	"github.com/ivin-titus/devtether/internal/router"
)

type contextKey string

const (
	hostCtxKey      contextKey = "host"
	authorityCtxKey contextKey = "authority"
	targetCtxKey    contextKey = "target"
	genCtxKey       contextKey = "gen"
)

// Handler implements http.Handler. It inspects the Host header,
// resolves the target via the routing table, and reverse-proxies
// the request to the local backend.
type Handler struct {
	resolver router.Resolver
	tracker  *health.Tracker

	// rp is the shared reverse proxy engine.
	rp *httputil.ReverseProxy

	// errorLog tracks recently logged proxy-generated failures to prevent log
	// spam. Key: target URL, Value: last log time.
	errorLog      *throttleCache
	errorCooldown time.Duration
}

// NewHandler creates a proxy handler with the given resolver.
// tracker records reachability observations from real proxy traffic.
func NewHandler(resolver router.Resolver, tracker *health.Tracker) *Handler {
	h := &Handler{
		resolver:      resolver,
		tracker:       tracker,
		errorLog:      &throttleCache{},
		errorCooldown: 10 * time.Second,
	}

	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.ResponseHeaderTimeout = 30 * time.Second

	h.rp = &httputil.ReverseProxy{
		Transport: transport,
		Rewrite: func(pr *httputil.ProxyRequest) {
			target, ok := pr.In.Context().Value(targetCtxKey).(router.Target)
			if ok {
				pr.SetURL(target.URL)
				pr.SetXForwarded()
				authority, _ := pr.In.Context().Value(authorityCtxKey).(string)
				pr.Out.Header.Set("X-Forwarded-Host", authority)
				pr.Out.Header.Del("X-Forwarded-Port")
			}
		},
		// Any backend response — including HTTP 4xx/5xx — proves the backend
		// is reachable at TCP level and marks the route online.
		ModifyResponse: func(resp *http.Response) error {
			host, _ := resp.Request.Context().Value(hostCtxKey).(string)
			gen, _ := resp.Request.Context().Value(genCtxKey).(uint64)
			var inc uint64
			if target, ok := resp.Request.Context().Value(targetCtxKey).(router.Target); ok {
				inc = target.Incarnation
			}
			if host != "" {
				h.tracker.Observe(host, inc, gen, health.Observation{
					Status:    health.StatusOnline,
					CheckedAt: time.Now(),
				})
			}
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, req *http.Request, err error) {
			if errors.Is(err, context.Canceled) {
				return
			}
			// ADR-008: If headers were already sent (mid-stream crash),
			// abort the TCP connection cleanly — never corrupt the payload.
			if lrw, ok := w.(interface{ HeadersSent() bool }); ok && lrw.HeadersSent() {
				panic(http.ErrAbortHandler)
			}
			host, _ := req.Context().Value(hostCtxKey).(string)
			target, ok := req.Context().Value(targetCtxKey).(router.Target)
			var inc uint64
			if ok {
				inc = target.Incarnation
			}
			clientDone := req.Context().Err() != nil
			// If the incoming request context is already done (client
			// cancelled or its deadline expired), the transport error —
			// which may wrap an OpError with Op == "dial" — reflects
			// client-side termination, not backend unreachability.
			if !clientDone && netutil.IsDialFailure(err) {
				// Only a confirmed dial-stage failure marks the route
				// offline. Post-connect failures (mid-stream resets,
				// header timeouts) are inconclusive.
				gen, _ := req.Context().Value(genCtxKey).(uint64)
				h.tracker.Observe(host, inc, gen, health.Observation{
					Status:    health.StatusOffline,
					CheckedAt: time.Now(),
					Reason:    "connect failed",
				})
			}

			var targetURL string
			var port int
			if ok {
				targetURL = target.URL.String()
				port = target.Port
			}
			if port == 0 {
				port = 80 // Fallback generic assumption
			}

			if lrw, ok := w.(interface{ markProxyError() }); ok {
				lrw.markProxyError()
			}
			if !clientDone {
				h.logErrorThrottled(host, targetURL, proxyErrorCategory(err, false), err)
			}

			trace := ""
			if logger.IsVerbose() {
				trace = err.Error()
			}

			renderErrorPage(w, http.StatusBadGateway, ErrorPageData{
				StatusCode: http.StatusBadGateway,
				StatusText: "Bad Gateway",
				Message:    "DevTether received the request, but the backend service refused the connection.",
				Details: []ErrorDetail{
					{Label: "Requested:", Value: host},
					{Label: "Target:", Value: targetURL},
				},
				Hint: &ErrorHint{
					Title:   "Did you start your backend?",
					Message: fmt.Sprintf("Make sure your application is actually running and listening on port %d.", port),
				},
				ErrorTrace: trace,
			})
		},
	}

	return h
}

// ServeHTTP routes incoming HTTP requests to the correct backend
// based on the Host header.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if err := netutil.ValidateAuthority(r.Host); err != nil {
		renderErrorPage(w, http.StatusBadRequest, ErrorPageData{
			StatusCode: http.StatusBadRequest,
			StatusText: "Bad Request",
			Message:    "DevTether could not process the request because the Host header was missing or invalid.",
			Hint: &ErrorHint{
				Title:   "Invalid Request",
				Message: "Ensure your HTTP client is sending a valid Host header.",
			},
		})
		return
	}
	host := netutil.NormalizeHost(r.Host)

	if host == "" {
		renderErrorPage(w, http.StatusBadRequest, ErrorPageData{
			StatusCode: http.StatusBadRequest,
			StatusText: "Bad Request",
			Message:    "DevTether could not process the request because the Host header was missing or invalid.",
			Hint: &ErrorHint{
				Title:   "Invalid Request",
				Message: "Ensure your HTTP client is sending a valid Host header.",
			},
		})
		return
	}

	target, ok := h.resolver.Resolve(host)
	if !ok {
		renderErrorPage(w, http.StatusNotFound, ErrorPageData{
			StatusCode: http.StatusNotFound,
			StatusText: "Route Not Found",
			Message:    fmt.Sprintf("DevTether has no route registered for '%s' in the running daemon.", r.Host),
			Hint: &ErrorHint{
				Title: "Route Not Registered",
				Message: "Static routes come from devtether.yaml; live routes are added at runtime. " +
					"Check devtether.yaml for a static route, or add a live route with 'devtether routes add <domain> <port>'. " +
					"A removed static route returns on daemon restart; a removed live route does not. " +
					"Run 'devtether routes' to see registered routes.",
			},
		})
		return
	}

	ctx := context.WithValue(r.Context(), hostCtxKey, host)
	ctx = context.WithValue(ctx, authorityCtxKey, r.Host)
	ctx = context.WithValue(ctx, targetCtxKey, target)
	// The request is one health-observation operation; its generation is
	// allocated when it begins so late results cannot clobber newer evidence.
	ctx = context.WithValue(ctx, genCtxKey, h.tracker.Next())
	h.rp.ServeHTTP(w, r.WithContext(ctx))
}

// proxyErrorCategory returns a short sanitized classification for proxy
// diagnostics. It deliberately distinguishes dial-stage failures from
// post-connect and response-header failures without changing health rules.
func proxyErrorCategory(err error, clientDone bool) string {
	if clientDone {
		return "client disconnected"
	}
	if netutil.IsDialFailure(err) {
		if errors.Is(err, syscall.ECONNREFUSED) {
			return "connection refused"
		}
		var netErr net.Error
		if errors.As(err, &netErr) && netErr.Timeout() {
			return "dial timeout"
		}
		return "connect failed"
	}
	var netErr net.Error
	if errors.As(err, &netErr) {
		if netErr.Timeout() {
			return "response timeout"
		}
		var opErr *net.OpError
		if errors.As(err, &opErr) && (opErr.Op == "read" || opErr.Op == "write") {
			return "backend stream failed"
		}
		return "connection failed"
	}
	return "request failed"
}

// logErrorThrottled logs a proxy-generated failure at most once per cooldown
// period per target to prevent log spam when a backend is down.
func (h *Handler) logErrorThrottled(host, targetURL, category string, err error) {
	key := targetURL
	if h.errorLog.LoggedRecently(key, h.errorCooldown) {
		return
	}
	log := logger.New("proxy")
	log.Warn(fmt.Sprintf("proxy request failed: %s → %s (%s)", host, targetURL, category))
	log.Debug(fmt.Sprintf("%s → %s", host, targetURL), "error", err)
}

var logCacheLimit = 1024

// throttleCache is a bounded cache that prevents memory leaks when
// logging errors for dynamically generated or malicious target URLs.
type throttleCache struct {
	mu    sync.Mutex
	items map[string]time.Time
}

// LoggedRecently returns true if the targetURL was logged within the cooldown period.
// It implements a random eviction strategy to stay within logCacheLimit.
// For the true deferred TTL strategy, see docs/workspace/.ideas/hybrid_ttl_eviction.md.
func (c *throttleCache) LoggedRecently(targetURL string, cooldown time.Duration) bool {
	now := time.Now()

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.items == nil {
		c.items = make(map[string]time.Time)
	}

	if last, ok := c.items[targetURL]; ok && now.Sub(last) < cooldown {
		return true // Suppress — logged recently.
	}

	// If full, random eviction (Go maps randomize range order) O(1)
	if len(c.items) >= logCacheLimit {
		for k := range c.items {
			delete(c.items, k)
			break
		}
	}

	c.items[targetURL] = now
	return false
}

// renderErrorPage executes the HTML error template and writes the HTTP response.
func renderErrorPage(w http.ResponseWriter, statusCode int, data ErrorPageData) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(statusCode)
	if err := errorPageTemplate.Execute(w, data); err != nil {
		logger.New("proxy").Error("failed to render error page", err)
	}
}
