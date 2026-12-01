// Package config provides the schema, parsing, validation, and defaults
// for the devtether.yaml configuration file.
//
// The current schema implements Engine 1 static routing. Future top-level
// engine fields are reserved for schema planning; validation rejects
// configured future-engine settings while omitted fields stay absent. See
// ADR-001 and ADR-005.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/ivin-titus/devtether/internal/netutil"
)

// Config is the top-level schema for devtether.yaml.
// The current beta implements Engine 1. Future engine fields are reserved for
// schema planning; validation rejects configured future-engine settings
// (non-empty `orchestrate` entries or present `tunnel`/`access` sections)
// while omitted fields stay absent.
type Config struct {
	Settings    SettingsConfig           `yaml:"settings,omitempty"`
	Routes      map[string]int           `yaml:"routes,omitempty"`
	Orchestrate map[string]ServiceConfig `yaml:"orchestrate,omitempty"`
	Tunnel      *TunnelConfig            `yaml:"tunnel,omitempty"`
	Access      *AccessConfig            `yaml:"access,omitempty"`
	Proxy       ProxyConfig              `yaml:"proxy,omitempty"`
	DNS         DNSConfig                `yaml:"dns,omitempty"`
}

// SettingsConfig defines engine-level runtime settings.
type SettingsConfig struct {
	Daemon  bool   `yaml:"daemon,omitempty"`
	Verbose bool   `yaml:"verbose,omitempty"`
	LogPath string `yaml:"log_path,omitempty"`
}

// ServiceConfig defines an orchestrated service (Engine 2).
type ServiceConfig struct {
	Domain  string            `yaml:"domain"`
	Command string            `yaml:"command"`
	Cwd     string            `yaml:"cwd,omitempty"`
	Env     map[string]string `yaml:"env,omitempty"`
	Restart string            `yaml:"restart,omitempty"`
}

// TunnelConfig defines tunneling options (Engine 3).
type TunnelConfig struct {
	LAN   bool   `yaml:"lan,omitempty"`
	Relay string `yaml:"relay,omitempty"`
}

// AccessConfig defines RBAC rules (Engine 4).
type AccessConfig struct {
	Enabled      bool     `yaml:"enabled,omitempty"`
	RequireToken []string `yaml:"require_token,omitempty"`
	Public       []string `yaml:"public,omitempty"`
}

// ProxyConfig defines reverse proxy behavior.
type ProxyConfig struct {
	Port     int           `yaml:"port,omitempty"`
	Timeouts TimeoutConfig `yaml:"timeouts,omitempty"`
}

// TimeoutConfig defines proxy connection timeouts.
type TimeoutConfig struct {
	Idle string `yaml:"idle,omitempty"`
}

// DNSConfig defines DNS engine behavior.
type DNSConfig struct {
	Bind string `yaml:"bind,omitempty"`
}

// legacyConfig is used solely to detect the old v0 schema and provide
// a helpful migration error.
type legacyConfig struct {
	Services map[string]interface{} `yaml:"services"`
}

// DefaultProxyPort is the default port for the reverse proxy.
const DefaultProxyPort = 80

// DefaultDNSBind is the default bind address for the DNS engine.
// Loopback-only by default per ADR-003 (secure by default).
const DefaultDNSBind = "127.0.0.1:5335"

// DefaultIdleTimeout is the default proxy idle timeout.
const DefaultIdleTimeout = 120 * time.Second

// LoadConfig reads a devtether.yaml file from disk, parses it into a
// Config struct, applies defaults for missing fields, and validates
// all populated sections.
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// Detect legacy v0 schema before parsing the real config.
	if err := detectLegacySchema(data); err != nil {
		return nil, err
	}

	var cfg Config
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err := decoder.Decode(&cfg); err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	cfg.applyDefaults()

	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return &cfg, nil
}

// detectLegacySchema checks if the YAML contains the old v0 "services:" key
// and returns a helpful migration error.
func detectLegacySchema(data []byte) error {
	var legacy legacyConfig
	_ = yaml.Unmarshal(data, &legacy) // Let the real parser handle malformed YAML.
	if len(legacy.Services) > 0 {
		return fmt.Errorf(
			"devtether.yaml uses the legacy 'services:' format which is no longer supported.\n" +
				"Please migrate to the new schema:\n\n" +
				"  routes:\n" +
				"    your-app.localhost: 3000\n\n" +
				"See: https://github.com/ivin-titus/devtether#usage",
		)
	}
	return nil
}

// applyDefaults fills in zero-value fields with sensible defaults.
func (c *Config) applyDefaults() {
	if c.Proxy.Port == 0 {
		c.Proxy.Port = DefaultProxyPort
	}
	if c.Proxy.Timeouts.Idle == "" {
		c.Proxy.Timeouts.Idle = DefaultIdleTimeout.String()
	}
	if c.DNS.Bind == "" {
		c.DNS.Bind = DefaultDNSBind
	}
}

// validate checks all populated sections for correctness.
func (c *Config) validate() error {
	if err := c.validateRoutes(); err != nil {
		return err
	}
	if err := c.validateUnimplemented(); err != nil {
		return err
	}
	if err := c.validateProxy(); err != nil {
		return err
	}
	if err := c.validateProxyTargets(); err != nil {
		return err
	}
	return c.validateDNS()
}

// localhostRouteName matches a DNS name under the .localhost TLD: one or more
// lowercase labels of 1-63 characters (RFC 1035 label length), each starting
// and ending alphanumerically, followed by the .localhost TLD. Nested
// subdomains are allowed; wildcards and invalid characters are not, so a typo
// cannot register a route the DNS engine would never answer for (ADR-002)
// and wildcard abuse is rejected.
var localhostRouteName = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?(\.[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?)*\.localhost$`)

// ValidateRouteDomain checks that a route domain is valid: non-empty, free
// of surrounding whitespace, and a DNS name ending in .localhost. It is the
// domain-only half of ValidateRoute, shared by endpoints that validate a
// domain without a port (e.g. conditional route removal).
func ValidateRouteDomain(domain string) error {
	if domain == "" {
		return fmt.Errorf("empty domain name is not allowed")
	}
	if strings.TrimSpace(domain) != domain {
		return fmt.Errorf("domain %q must not have surrounding whitespace", domain)
	}
	// DNS names are case-insensitive (RFC 4343) and the router lowercases
	// keys on registration, so enforce structure on the normalized form.
	if !localhostRouteName.MatchString(strings.ToLower(domain)) {
		return fmt.Errorf("domain %q must be a DNS name ending in .localhost (no wildcards; e.g. app.localhost)", domain)
	}
	return nil
}

// ValidateRoute checks that a single route entry has a valid domain and
// port. It is the shared validation seam for both YAML configuration and
// runtime route creation, so both paths enforce exactly the same
// restrictions (ADR-003 parity). The domain is validated literally, before
// any normalization.
func ValidateRoute(domain string, port int) error {
	if err := ValidateRouteDomain(domain); err != nil {
		return err
	}
	if port < 1 || port > 65535 {
		return fmt.Errorf("port %d for domain '%s' is out of valid range (1-65535)", port, domain)
	}
	return nil
}

// ValidateProxyTarget rejects a route backend that would target DevTether's
// own proxy listener. proxyPort is the listener port that will actually serve
// proxy traffic, which may differ from proxy.port after fallback.
func ValidateProxyTarget(domain string, backendPort, proxyPort int) error {
	if backendPort == proxyPort {
		return fmt.Errorf("route %q cannot use backend port %d because it targets the DevTether proxy listener on port %d; choose a different backend port", domain, backendPort, proxyPort)
	}
	return nil
}

// validateRoutes checks that all static route entries are valid and that no
// two entries share a normalized domain (ADR-007). The engine keys routes by
// normalized domain, so case-variant duplicates would otherwise pass config
// validation and fail daemon startup with ErrRouteExists.
func (c *Config) validateRoutes() error {
	seen := make(map[string]string, len(c.Routes))
	for domain, port := range c.Routes {
		if err := ValidateRoute(domain, port); err != nil {
			return fmt.Errorf("routes: %w", err)
		}
		normalized := netutil.NormalizeHost(domain)
		if first, dup := seen[normalized]; dup {
			return fmt.Errorf("routes: duplicate domain %q: %q and %q normalize to the same route", normalized, first, domain)
		}
		seen[normalized] = domain
	}
	return nil
}

// validateUnimplemented returns clear errors for engines that are not
// yet implemented. Explicit is better than silent.
func (c *Config) validateUnimplemented() error {
	if len(c.Orchestrate) > 0 {
		return fmt.Errorf("'orchestrate:' engine is not yet implemented. Remove this section to proceed")
	}
	if c.Tunnel != nil {
		return fmt.Errorf("'tunnel:' engine is not yet implemented. Remove this section to proceed")
	}
	if c.Access != nil {
		return fmt.Errorf("'access:' engine is not yet implemented. Remove this section to proceed")
	}
	return nil
}

// validateProxy checks proxy configuration values.
func (c *Config) validateProxy() error {
	if c.Proxy.Port < 1 || c.Proxy.Port > 65535 {
		return fmt.Errorf("proxy.port: %d is out of valid range (1-65535)", c.Proxy.Port)
	}
	if c.Proxy.Timeouts.Idle != "" {
		if _, err := time.ParseDuration(c.Proxy.Timeouts.Idle); err != nil {
			return fmt.Errorf("proxy.timeouts.idle: invalid duration '%s': %w", c.Proxy.Timeouts.Idle, err)
		}
	}
	return nil
}

// validateProxyTargets rejects static routes that would point back at the
// configured proxy listener. The actual-bound re-check happens after bind
// because proxy.port may fall back to 127.0.0.1:8080.
func (c *Config) validateProxyTargets() error {
	domains := make([]string, 0, len(c.Routes))
	for domain := range c.Routes {
		domains = append(domains, domain)
	}
	sort.Strings(domains)
	for _, domain := range domains {
		if err := ValidateProxyTarget(domain, c.Routes[domain], c.Proxy.Port); err != nil {
			return fmt.Errorf("routes: %w", err)
		}
	}
	return nil
}

// ValidateDNSBind checks the DNS listener bind address. The supported form is
// exactly literal IPv4 loopback with an explicit numeric port; hostnames are
// never resolved to decide whether they are loopback.
func ValidateDNSBind(bind string) error {
	if strings.HasPrefix(bind, "[") {
		return fmt.Errorf("must be a literal IPv4 loopback address with an explicit numeric port (127.0.0.1:<port>); got %q", bind)
	}
	host, portStr, err := net.SplitHostPort(bind)
	if err != nil {
		return fmt.Errorf("must be a literal IPv4 loopback address with an explicit numeric port (127.0.0.1:<port>); got %q", bind)
	}
	if host != "127.0.0.1" {
		return fmt.Errorf("host %q is not literal IPv4 loopback 127.0.0.1", host)
	}
	port, err := strconv.ParseUint(portStr, 10, 64)
	if err != nil {
		return fmt.Errorf("port %q must be a decimal number", portStr)
	}
	if port < 1 || port > 65535 {
		return fmt.Errorf("port %d is out of valid range (1-65535)", port)
	}
	return nil
}

// validateDNS checks DNS configuration values.
func (c *Config) validateDNS() error {
	if err := ValidateDNSBind(c.DNS.Bind); err != nil {
		return fmt.Errorf("dns.bind: %w", err)
	}
	return nil
}

// ParseDuration is a helper that parses a timeout string from the config.
// Returns the parsed duration or the provided fallback if the string is empty.
func ParseDuration(s string, fallback time.Duration) time.Duration {
	if s == "" {
		return fallback
	}
	d, err := time.ParseDuration(s)
	if err != nil {
		return fallback
	}
	return d
}
