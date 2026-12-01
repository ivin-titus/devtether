// Package dns provides an embedded DNS resolver that answers A record
// queries for domains registered in the DevTether routing table.
//
// Design decisions (see ADR-002):
//   - Non-recursive: never forwards queries upstream. Unknown domains get NXDOMAIN.
//   - Loopback-only: binds to literal IPv4 loopback 127.0.0.1:<port>. There is no LAN exposure mode.
//   - Route-aware: only answers for domains that exist in the routing table.
//   - Does NOT support the ".local" TLD (reserved by mDNS, RFC 6762).
package dns

import (
	"context"
	"fmt"
	"net"
	"runtime/debug"
	"strings"
	"time"

	"github.com/ivin-titus/devtether/internal/config"
	"github.com/ivin-titus/devtether/internal/logger"
	"github.com/ivin-titus/devtether/internal/netutil"
	"github.com/ivin-titus/devtether/internal/router"
	"github.com/miekg/dns"
)

// Server is an embedded DNS resolver that answers A record queries
// for domains registered in the DevTether routing table.
type Server struct {
	resolver router.Resolver
	bind     string
}

// NewServer creates a DNS server configured by the given DNSConfig.
// The resolver is used to determine which domains have active routes.
func NewServer(cfg config.DNSConfig, resolver router.Resolver) *Server {
	return &Server{
		resolver: resolver,
		bind:     cfg.Bind,
	}
}

// Listen binds the DNS server to the configured port and returns the packet connection.
func (s *Server) Listen(ctx context.Context) (net.PacketConn, error) {
	if err := config.ValidateDNSBind(s.bind); err != nil {
		return nil, fmt.Errorf("dns server failed: invalid bind: %w", err)
	}
	var lc net.ListenConfig
	pc, err := lc.ListenPacket(ctx, "udp", s.bind)
	if err != nil {
		return nil, fmt.Errorf("dns server failed: %w", err)
	}
	return pc, nil
}

// Serve begins handling DNS queries on the provided PacketConn.
// It blocks until the context is cancelled.
func (s *Server) Serve(ctx context.Context, pc net.PacketConn) error {
	mux := dns.NewServeMux()
	mux.HandleFunc(".", s.handleRequest)

	server := &dns.Server{PacketConn: pc, Handler: mux}
	shutdownStarted := make(chan struct{})

	shutdownComplete := make(chan struct{})

	//nolint:gosec // Shutdown requires a fresh, uncancelled context.
	go func() {
		<-ctx.Done()
		close(shutdownStarted)
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = server.ShutdownContext(shutdownCtx)
		close(shutdownComplete)
	}()

	logger.New("dns").Debug(fmt.Sprintf("listening on %s (tld: localhost)", pc.LocalAddr().String()))

	err := server.ActivateAndServe()
	if err == nil {
		<-shutdownComplete
		return nil
	}
	return err
}

// handleRequest processes incoming DNS queries for the managed .localhost
// namespace. A records for routed domains return 127.0.0.1, unsupported
// qtypes for existing routes return NODATA, and unknown routes return
// NXDOMAIN (per ADR-002).
func (s *Server) handleRequest(w dns.ResponseWriter, r *dns.Msg) {
	defer func() {
		if rv := recover(); rv != nil {
			logger.New("dns").Error("panic recovered in handler",
				fmt.Errorf("%v\n%s", rv, debug.Stack()))
		}
	}()

	m := new(dns.Msg)
	m.SetReply(r)
	m.Compress = false
	m.Authoritative = true

	if r.Opcode != dns.OpcodeQuery {
		_ = w.WriteMsg(m)
		return
	}

	matched := false
	for _, q := range m.Question {
		// DNS names are FQDN with trailing dot — strip it for lookup.
		name := netutil.NormalizeHost(q.Name)

		if !s.matchesTLD(name) {
			continue
		}

		// Check route existence FIRST, independent of query type.
		if _, ok := s.resolver.Resolve(name); !ok {
			continue
		}
		matched = true // Route exists — prevents NXDOMAIN.

		// Only generate A records for TypeA queries.
		if q.Qtype == dns.TypeA {
			rr := &dns.A{
				Hdr: dns.RR_Header{
					Name:   q.Name,
					Rrtype: dns.TypeA,
					Class:  dns.ClassINET,
					Ttl:    60,
				},
				A: net.ParseIP("127.0.0.1"),
			}
			m.Answer = append(m.Answer, rr)
		}
		// AAAA/HTTPS for valid routes → matched=true, 0 answers → NODATA (RFC 4074).
	}

	// Return NXDOMAIN for queries that matched no routes (ADR-002 contract).
	if !matched && len(m.Answer) == 0 {
		m.Rcode = dns.RcodeNameError
	}

	_ = w.WriteMsg(m)
}

// matchesTLD checks if the given hostname ends with the hardcoded "localhost" TLD.
func (s *Server) matchesTLD(name string) bool {
	return strings.HasSuffix(name, ".localhost") || name == "localhost"
}
