package netutil

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"strconv"
	"strings"
	"unicode"
)

// NormalizeHost normalizes the host header by removing brackets, ports, and trailing dots.
func NormalizeHost(host string) string {
	// First, strip IPv6 `[` and `]` literals only when both are present.
	if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
		host = host[1 : len(host)-1]
	}

	// Then, use net.SplitHostPort to strip the port (handling the case where there is no port).
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	} else {
		var addrErr *net.AddrError
		if !errors.As(err, &addrErr) || (addrErr.Err != "missing port in address" && addrErr.Err != "too many colons in address") {
			host = ""
		}
	}

	if host == "" {
		return ""
	}

	// Sync DNS and Proxy FQDN stripping: remove trailing dot.
	host = strings.TrimSuffix(host, ".")

	return strings.ToLower(host)
}

// PortFromAddr returns the numeric port from a host:port address.
func PortFromAddr(addr string) (int, error) {
	_, portStr, err := net.SplitHostPort(addr)
	if err != nil {
		return 0, err
	}
	port, err := strconv.Atoi(portStr)
	if err != nil {
		return 0, err
	}
	if port < 1 || port > 65535 {
		return 0, fmt.Errorf("port %d is out of valid range (1-65535)", port)
	}
	return port, nil
}

var errInvalidAuthority = errors.New("invalid HTTP authority")

// ValidateAuthority reports whether authority is syntactically valid HTTP
// authority (host or bracketed IPv6 literal with optional numeric port). It
// does not normalize, resolve, or route the value.
func ValidateAuthority(authority string) error {
	if authority == "" || strings.IndexFunc(authority, func(r rune) bool {
		return unicode.IsControl(r) || r == ' '
	}) >= 0 {
		return errInvalidAuthority
	}

	if strings.HasPrefix(authority, "[") {
		end := strings.Index(authority, "]")
		if end <= 1 {
			return errInvalidAuthority
		}
		addr, err := netip.ParseAddr(authority[1:end])
		if err != nil || !addr.Is6() || addr.Zone() != "" {
			return errInvalidAuthority
		}
		rest := authority[end+1:]
		if rest == "" {
			return nil
		}
		if !strings.HasPrefix(rest, ":") {
			return errInvalidAuthority
		}
		return validateAuthorityPort(rest[1:])
	}

	if strings.ContainsAny(authority, "[]") || strings.Count(authority, ":") > 1 {
		return errInvalidAuthority
	}
	host := authority
	if i := strings.LastIndex(authority, ":"); i >= 0 {
		host = authority[:i]
		if err := validateAuthorityPort(authority[i+1:]); err != nil {
			return err
		}
	}
	if !validAuthorityHost(host) {
		return errInvalidAuthority
	}
	return nil
}

func validateAuthorityPort(port string) error {
	if port == "" {
		return errInvalidAuthority
	}
	for i := 0; i < len(port); i++ {
		if port[i] < '0' || port[i] > '9' {
			return errInvalidAuthority
		}
	}
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 {
		return errInvalidAuthority
	}
	return nil
}

func validAuthorityHost(host string) bool {
	if host == "" {
		return false
	}
	return strings.IndexFunc(host, func(r rune) bool {
		switch r {
		case '/', '?', '#', '@', '[', ']', '\\', '"', '<', '>', '^', '`', '{', '|', '}', '%':
			return true
		}
		return r > 0x7f || unicode.IsControl(r) || r == ' '
	}) < 0
}
