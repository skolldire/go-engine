package router

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"reflect"
	"sync"
	"time"
)

// ServerConfig contains explicit HTTP listener, timeout, header and TLS settings; zero write timeout is unlimited.
type ServerConfig struct {
	// Listen is the explicit listener address; no environment fallback is used.
	Listen string `mapstructure:"listen" json:"listen"`
	// ReadHeaderTimeout sets the read header timeout duration; validation and zero semantics follow the enclosing configuration.
	ReadHeaderTimeout time.Duration `mapstructure:"read_header_timeout" json:"read_header_timeout"`
	// ReadTimeout sets the read timeout duration; validation and zero semantics follow the enclosing configuration.
	ReadTimeout time.Duration `mapstructure:"read_timeout" json:"read_timeout"`
	// WriteTimeout bounds HTTP writes; zero means unlimited.
	WriteTimeout time.Duration `mapstructure:"write_timeout" json:"write_timeout"`
	// IdleTimeout sets the idle timeout duration; validation and zero semantics follow the enclosing configuration.
	IdleTimeout time.Duration `mapstructure:"idle_timeout" json:"idle_timeout"`
	// ShutdownTimeout sets the shutdown timeout duration; validation and zero semantics follow the enclosing configuration.
	ShutdownTimeout time.Duration `mapstructure:"shutdown_timeout" json:"shutdown_timeout"`
	// MaxHeaderBytes bounds header bytes under the enclosing configuration contract.
	MaxHeaderBytes int `mapstructure:"max_header_bytes" json:"max_header_bytes"`
	// TLSCertFile supplies tlscert file for ServerConfig; the enclosing type defines validation and ownership.
	TLSCertFile string `mapstructure:"tls_cert_file" json:"tls_cert_file"`
	// TLSKeyFile supplies tlskey file for ServerConfig; the enclosing type defines validation and ownership.
	TLSKeyFile string `mapstructure:"tls_key_file" json:"tls_key_file"`
}

// DefaultServerConfig returns HTTP server defaults without choosing a listening address.
func DefaultServerConfig() ServerConfig {
	return ServerConfig{ReadHeaderTimeout: 5 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 120 * time.Second, ShutdownTimeout: 15 * time.Second, MaxHeaderBytes: 1 << 20}
}

// Validate checks literal server fields in declaration order without I/O.
func (c ServerConfig) Validate() error {
	fields := []struct {
		name    string
		invalid bool
	}{
		{"Listen", c.Listen == ""}, {"ReadHeaderTimeout", c.ReadHeaderTimeout <= 0}, {"ReadTimeout", c.ReadTimeout < 0}, {"WriteTimeout", c.WriteTimeout < 0}, {"IdleTimeout", c.IdleTimeout <= 0}, {"ShutdownTimeout", c.ShutdownTimeout <= 0}, {"MaxHeaderBytes", c.MaxHeaderBytes <= 0}, {"TLSCertFile", (c.TLSCertFile == "") != (c.TLSKeyFile == "")},
	}
	for _, f := range fields {
		if f.invalid {
			return &ConfigError{f.name, "invalid value or incomplete TLS pair"}
		}
	}
	return nil
}
func nilPointer(v any) bool {
	if v == nil {
		return true
	}
	r := reflect.ValueOf(v)
	return r.Kind() == reflect.Pointer && r.IsNil()
}
func validateServe(ctx context.Context, c ServerConfig, h http.Handler) error {
	if ctx == nil {
		return fmt.Errorf("%w: ctx", ErrInvalidCall)
	}
	if err := c.Validate(); err != nil {
		return err
	}
	if nilPointer(h) {
		return fmt.Errorf("%w: handler", ErrInvalidCall)
	}
	return nil
}

// Serve validates configuration, opens the configured listener and serves until shutdown or failure. It reads no environment and installs no signal handler.
func Serve(ctx context.Context, c ServerConfig, h http.Handler) error {
	if err := validateServe(ctx, c, h); err != nil {
		return err
	}
	if ctx.Err() != nil {
		return nil
	}
	ln, err := net.Listen("tcp", c.Listen)
	if err != nil {
		return err
	}
	return ServeListener(ctx, c, ln, h)
}

// ServeListener serves using the supplied listener and drains on cancellation or serve failure. It owns the listener, not application dependencies.
func ServeListener(ctx context.Context, c ServerConfig, ln net.Listener, h http.Handler) error {
	if err := validateServe(ctx, c, h); err != nil {
		return err
	}
	if nilPointer(ln) {
		return fmt.Errorf("%w: listener", ErrInvalidCall)
	}
	if ctx.Err() != nil {
		return ln.Close()
	}
	ln = &ownedListener{Listener: ln}
	defer func() { _ = ln.Close() }()
	srv := &http.Server{Handler: h, ReadHeaderTimeout: c.ReadHeaderTimeout, ReadTimeout: c.ReadTimeout, WriteTimeout: c.WriteTimeout, IdleTimeout: c.IdleTimeout, MaxHeaderBytes: c.MaxHeaderBytes}
	done := make(chan error, 1)
	go func() {
		var err error
		if c.TLSCertFile != "" {
			err = srv.ServeTLS(ln, c.TLSCertFile, c.TLSKeyFile)
		} else {
			err = srv.Serve(ln)
		}
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		done <- err
	}()
	var serveErr error
	finished := false
	select {
	case serveErr = <-done:
		finished = true
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), c.ShutdownTimeout)
	defer cancel()
	shutdownErr := srv.Shutdown(shutdownCtx)
	if shutdownErr != nil {
		shutdownErr = errors.Join(shutdownErr, srv.Close())
	}
	if !finished {
		serveErr = <-done
	}
	return errors.Join(serveErr, shutdownErr)
}

// ServeTLS may fail before Serve takes ownership (for example loading a key).
// This wrapper lets all shutdown/startup paths close the borrowed listener once.
type ownedListener struct {
	net.Listener
	once sync.Once
	err  error
}

func (l *ownedListener) Close() error { l.once.Do(func() { l.err = l.Listener.Close() }); return l.err }

// validateServer preserves the original internal call sites used by regression fixtures.
func validateServer(c ServerConfig) error { return c.Validate() }
