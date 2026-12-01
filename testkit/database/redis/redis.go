// Package redis starts a disposable in-process Redis server for tests.
package redis

import (
	"errors"
	"net"
	"strconv"
	"time"

	"github.com/alicebob/miniredis/v2"
)

// ErrInvalidConfig identifies invalid fixture settings.
var ErrInvalidConfig = errors.New("invalid Redis fixture configuration")

// Config supplies a loopback listener address. Port zero asks the OS to choose.
type Config struct{ Address string }

// ConfigError reports a rejected field.
type ConfigError struct{ Field, Reason string }

func (e *ConfigError) Error() string { return "testkit/redis: " + e.Field + ": " + e.Reason }
func (e *ConfigError) Unwrap() error { return ErrInvalidConfig }

// DefaultConfig uses a loopback ephemeral listener.
func DefaultConfig() Config { return Config{Address: "127.0.0.1:0"} }

// Validate allows explicit loopback addresses only.
func (c Config) Validate() error {
	host, port, err := net.SplitHostPort(c.Address)
	if err != nil || !net.ParseIP(host).IsLoopback() {
		return &ConfigError{"Address", "must contain a loopback IP and numeric port"}
	}
	if _, err = strconv.ParseUint(port, 10, 16); err != nil {
		return &ConfigError{"Address", "port must be between 0 and 65535"}
	}
	return nil
}

// Server owns the temporary Redis listener.
type Server struct{ server *miniredis.Miniredis }

// Open starts a local Redis fixture.
func Open(c Config) (*Server, error) {
	if err := c.Validate(); err != nil {
		return nil, err
	}
	m := miniredis.NewMiniRedis()
	if err := m.StartAddr(c.Address); err != nil {
		return nil, err
	}
	return &Server{server: m}, nil
}

// Addr returns the actual listener address.
func (s *Server) Addr() string { return s.server.Addr() }

// Set seeds a string directly in the fixture.
func (s *Server) Set(key, value string) error { return s.server.Set(key, value) }

// FastForward advances key expirations without sleeping.
func (s *Server) FastForward(d time.Duration) { s.server.FastForward(d) }

// Close shuts down the fixture's listener and client sessions.
func (s *Server) Close() { s.server.Close() }
