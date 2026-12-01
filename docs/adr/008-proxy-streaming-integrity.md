# ADR 008: Proxy Streaming & Context Integrity

## Status
Accepted

## Context
During early iterations of the reverse proxy, HTTP middleware (like custom `ErrorHandler` and logging) failed to properly track the lifecycle of the underlying `http.ResponseWriter`.
Specifically, if a backend streamed a chunked response but crashed mid-stream:
1. The proxy caught the `io.EOF`.
2. Our custom `ErrorHandler` attempted to render an HTML 502 page and invoked `w.WriteHeader(502)`.
3. Because the middleware blindly allowed this, it injected a 502 status and a raw HTML payload directly into the middle of the client's broken binary or JSON stream, corrupting the payload entirely.

Additionally, routing logic occurred redundantly. The target was resolved in `ServeHTTP` and again in the `httputil.ReverseProxy.Rewrite` hook, introducing a Time-Of-Check to Time-Of-Use (TOCTOU) risk where a volatile route could disappear between the two steps.

## Decision
DevTether must operate as a resilient reverse proxy capable of seamlessly supporting modern continuous-connection protocols (e.g., Server-Sent Events / SSE, WebSockets, GraphQL subscriptions, and long-polling). To ensure this:

1. **Response-State Tracking:** Any HTTP middleware that intercepts or mutates a `http.ResponseWriter` MUST distinguish informational `1xx` responses (except `101`), a committed final response, and a successful hijack. Informational headers do not commit the final response; before the final response is committed the proxy may still return its branded error response.
2. **Abort After Commit:** If a downstream error is detected after the final response status/body has started, the middleware MUST NOT attempt to write fallback headers or error bodies. The correct action is to `panic(http.ErrAbortHandler)` to cleanly abort the TCP connection without a noisy standard library stack trace. A successful hijack transfers ownership to the protocol handler and is reported as a neutral outcome, not a fabricated final status.
3. **Context Isolation:** Routing resolution MUST only occur once per request. The resolved `Target` must be injected into the `context.Context` during `ServeHTTP`, and all downstream hooks (including `Rewrite`) must extract it from the context rather than re-resolving the host.

## Consequences
- **Positive:** Prevents fallback payloads from being injected into already-committed responses, preserving stream integrity for clients that receive a clean abort instead of corrupted data.
- **Positive:** Preserves upgrade handling by treating hijacks as protocol-owned rather than inventing a final HTTP status.
- **Positive:** Eliminates TOCTOU data races by resolving the target once per request.
- **Negative:** Middleware authors must be vigilant about wrapping `ResponseWriter` correctly.
- **Limit:** This does not guarantee delivery of every byte in an aborted stream; it guarantees the proxy does not append a conflicting fallback response after commit.
