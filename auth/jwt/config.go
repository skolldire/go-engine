package jwt

import (
	"errors"
	"fmt"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"
)

var (
	// ErrInvalidConfig identifies invalid JWT configuration. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrInvalidConfig = errors.New("invalid JWT configuration")
	// ErrInvalidCall identifies invalid JWT call. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrInvalidCall = errors.New("invalid JWT call")
	// ErrNilContext identifies nil JWT context. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrNilContext = errors.New("nil JWT context")
	// ErrInvalidToken identifies invalid token. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrInvalidToken = errors.New("invalid token")
	// ErrExpiredToken identifies expired token. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrExpiredToken = fmt.Errorf("%w: expired token", ErrInvalidToken)
	// ErrUnknownKey identifies unknown key. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrUnknownKey = fmt.Errorf("%w: unknown key", ErrInvalidToken)
	// ErrKeySetUnavailable identifies key set unavailable. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrKeySetUnavailable = errors.New("key set unavailable")
	// ErrForbidden identifies forbidden. Match it with errors.Is; returned errors may wrap additional private causes.
	ErrForbidden = errors.New("forbidden")
)

// ConfigError identifies an invalid configuration field without including its supplied value; Unwrap exposes ErrInvalidConfig.
type ConfigError struct {
	// Field identifies the invalid configuration field.
	Field string
	// Reason describes the validation failure without the supplied value.
	Reason string
}

// Error returns the error description without adding caller payloads.
func (e *ConfigError) Error() string { return "jwt: " + e.Field + ": " + e.Reason }

// Unwrap returns the underlying sentinel for errors.Is and errors.As traversal.
func (e *ConfigError) Unwrap() error { return ErrInvalidConfig }

// Config contains explicit construction settings; use DefaultConfig for defaults and Validate for literal validation.
type Config struct {
	// Issuer is the exact required issuer.
	Issuer string `mapstructure:"issuer" json:"issuer"`
	// Audience selects the expected audience or records verified audiences, according to the enclosing type.
	Audience string `mapstructure:"audience" json:"audience"`
	// AudienceClaim names the audience claim; it must be nonempty.
	AudienceClaim string `mapstructure:"audience_claim" json:"audience_claim"`
	// GroupsClaim names the group-list claim; it must be nonempty.
	GroupsClaim string `mapstructure:"groups_claim" json:"groups_claim"`
	// JWKSURL is the HTTPS key-set URL; HTTP is allowed only for loopback hosts.
	JWKSURL string `mapstructure:"jwks_url" json:"jwks_url"`
	// Algorithms lists allowed asymmetric signature algorithms.
	Algorithms []string `mapstructure:"algorithms" json:"algorithms"`
	// CacheTTL bounds the lifetime of a successfully fetched key set.
	CacheTTL time.Duration `mapstructure:"cache_ttl" json:"cache_ttl"`
	// RefreshTimeout sets the refresh timeout duration; validation and zero semantics follow the enclosing configuration.
	RefreshTimeout time.Duration `mapstructure:"refresh_timeout" json:"refresh_timeout"`
	// ClockSkew allows nonnegative leeway when checking token timestamps.
	ClockSkew time.Duration `mapstructure:"clock_skew" json:"clock_skew"`
	// StaleGrace opts into bounded use of expired keys after refresh failure; zero fails closed.
	StaleGrace time.Duration `mapstructure:"stale_grace" json:"stale_grace"`
	// MaxTokenBytes bounds token bytes under the enclosing configuration contract.
	MaxTokenBytes int `mapstructure:"max_token_bytes" json:"max_token_bytes"`
	// MaxJWKSBytes bounds jwksbytes under the enclosing configuration contract.
	MaxJWKSBytes int `mapstructure:"max_jwks_bytes" json:"max_jwks_bytes"`
}

// Dependencies contains explicit injected collaborators. Ownership and concurrency requirements are documented by New and the module README.
type Dependencies struct {
	// HTTPClient is the borrowed client; construction performs no requests and the module never closes it.
	HTTPClient *http.Client
}

// Claims contains verified identity and an independent JSON claim tree, with no provider-specific fields.
type Claims struct {
	// Subject records the verified subject.
	Subject string
	// Issuer is the exact required issuer.
	Issuer string
	// Audience selects the expected audience or records verified audiences, according to the enclosing type.
	Audience []string
	// ID identifies the job or verified token according to its enclosing type.
	ID string
	// Expiry records token expiration.
	Expiry time.Time
	// NotBefore records token not-before time, or zero when absent.
	NotBefore time.Time
	// IssuedAt records token issue time, or zero when absent.
	IssuedAt time.Time
	// Groups contains an independent list of verified groups.
	Groups []string
	// Custom is an independent JSON tree of remaining claims, without arbitrary Go objects or cycles.
	Custom map[string]any
}

// DefaultConfig returns the documented configuration defaults. Required dependencies and caller-specific fields must still be supplied before construction.
func DefaultConfig() Config {
	return Config{AudienceClaim: "aud", GroupsClaim: "groups", Algorithms: []string{"RS256"}, CacheTTL: time.Hour, RefreshTimeout: 5 * time.Second, ClockSkew: 30 * time.Second, MaxTokenBytes: 16 << 10, MaxJWKSBytes: 1 << 20}
}
func allowedAlgorithm(s string) bool {
	switch s {
	case "RS256", "RS384", "RS512", "PS256", "PS384", "PS512", "ES256", "ES384":
		return true
	}
	return false
}
func validEndpoint(raw string) bool {
	u, e := url.Parse(raw)
	if e != nil || u.Host == "" || u.User != nil || u.Fragment != "" || u.Opaque != "" {
		return false
	}
	if u.Scheme == "https" {
		return true
	}
	if u.Scheme != "http" {
		return false
	}
	h := u.Hostname()
	if strings.EqualFold(h, "localhost") {
		return true
	}
	ip, e := netip.ParseAddr(h)
	return e == nil && ip.IsLoopback()
}

// Validate checks this literal configuration in declaration order without supplying defaults. Invalid fields return the package configuration error.
func (c Config) Validate() error {
	checks := []struct {
		field string
		bad   bool
	}{{"Issuer", c.Issuer == ""}, {"Audience", c.Audience == ""}, {"AudienceClaim", c.AudienceClaim == ""}, {"GroupsClaim", c.GroupsClaim == ""}, {"JWKSURL", !validEndpoint(c.JWKSURL)}}
	for _, x := range checks {
		if x.bad {
			return &ConfigError{x.field, "required or invalid value"}
		}
	}
	if len(c.Algorithms) == 0 {
		return &ConfigError{"Algorithms", "is required"}
	}
	for _, a := range c.Algorithms {
		if !allowedAlgorithm(a) {
			return &ConfigError{"Algorithms", "unsupported algorithm"}
		}
	}
	for _, x := range []struct {
		field string
		bad   bool
	}{{"CacheTTL", c.CacheTTL <= 0}, {"RefreshTimeout", c.RefreshTimeout <= 0}, {"ClockSkew", c.ClockSkew < 0}, {"StaleGrace", c.StaleGrace < 0}, {"MaxTokenBytes", c.MaxTokenBytes <= 0}, {"MaxJWKSBytes", c.MaxJWKSBytes <= 0}} {
		if x.bad {
			return &ConfigError{x.field, "invalid duration or size"}
		}
	}
	return nil
}

// RequireGroup requires an exact group match; empty group returns ErrInvalidCall and absence returns ErrForbidden.
func RequireGroup(c Claims, group string) error {
	if group == "" {
		return fmt.Errorf("%w: group", ErrInvalidCall)
	}
	for _, g := range c.Groups {
		if g == group {
			return nil
		}
	}
	return ErrForbidden
}
