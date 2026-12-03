package http

import (
	"context"
	nethttp "net/http"
	"path"
	"reflect"
	"strings"

	"github.com/skolldire/go-engine/auth/jwt"
)

// Config contains explicit construction settings; use DefaultConfig for defaults and Validate for literal validation.
type Config struct {
	// Header names the HTTP header selected explicitly by configuration.
	Header string `mapstructure:"header" json:"header"`
	// SkipPaths lists exact paths or explicitly slash-terminated subtrees that bypass verification.
	SkipPaths []string `mapstructure:"skip_paths" json:"skip_paths"`
	// RequiredGroups accepts a token belonging to at least one listed group.
	RequiredGroups []string `mapstructure:"required_groups" json:"required_groups"`
}

// Verifier verifies tokens against explicit issuer/audience and bounded JWKS policy; the HTTP client remains borrowed.
type Verifier interface {
	// Verify returns verified claims or a classified private failure using ctx.
	// Shared implementations must support concurrent requests.
	Verify(context.Context, string) (jwt.Claims, error)
}

// ErrorWriter is a borrowed callback for public HTTP errors. It must not disclose internal causes or write a second response.
type ErrorWriter func(nethttp.ResponseWriter, *nethttp.Request, int, error)

// Dependencies contains explicit injected collaborators. Ownership and concurrency requirements are documented by New and the module README.
type Dependencies struct {
	// Verifier supplies verifier for Dependencies; the enclosing type defines validation and ownership.
	Verifier Verifier
	// OnError optionally writes public authentication errors; it receives the original private cause.
	OnError ErrorWriter
}

// DefaultConfig returns the documented configuration defaults. Required dependencies and caller-specific fields must still be supplied before construction.
func DefaultConfig() Config { return Config{Header: "Authorization"} }
func headerToken(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		valid := c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.ContainsRune("!#$%&'*+-.^_`|~", c)
		if !valid {
			return false
		}
	}
	return true
}
func canonicalPath(s string) bool {
	if !strings.HasPrefix(s, "/") || strings.ContainsAny(s, "\\%") || strings.Contains(s, "//") {
		return false
	}
	clean := path.Clean(s)
	if strings.HasSuffix(s, "/") && clean != "/" {
		clean += "/"
	}
	return clean == s
}

// Validate checks this literal configuration in declaration order without supplying defaults. Invalid fields return the package configuration error.
func (c Config) Validate() error {
	if !headerToken(c.Header) {
		return &jwt.ConfigError{Field: "Header", Reason: "invalid HTTP header name"}
	}
	for _, p := range c.SkipPaths {
		if !canonicalPath(p) {
			return &jwt.ConfigError{Field: "SkipPaths", Reason: "requires canonical absolute paths"}
		}
	}
	for _, g := range c.RequiredGroups {
		if g == "" {
			return &jwt.ConfigError{Field: "RequiredGroups", Reason: "empty group"}
		}
	}
	return nil
}
func nilPointer(value any) bool {
	if value == nil {
		return true
	}
	v := reflect.ValueOf(value)
	return v.Kind() == reflect.Pointer && v.IsNil()
}
