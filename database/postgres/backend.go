package postgres

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"database/sql/driver"
	"errors"
	"net"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	atomic "github.com/skolldire/go-engine/database/atomic"
)

// ErrInvalidConfig identifies invalid backend configuration.
var ErrInvalidConfig = errors.New("invalid postgres configuration")

// ConfigError names an invalid field without its supplied value.
type ConfigError struct {
	// Field identifies the invalid field without its supplied value.
	Field string
	// Reason describes the validation failure without secrets.
	Reason string
}

// Error returns a value-free validation message.
func (e *ConfigError) Error() string { return "postgres " + e.Field + ": " + e.Reason }

// Unwrap exposes the local sentinel.
func (e *ConfigError) Unwrap() error { return ErrInvalidConfig }

// Config contains explicit connection identity, security and pool settings.
type Config struct {
	// Host sets the explicit host; see DefaultConfig, Validate and README.md.
	Host string `mapstructure:"host" json:"host"`
	// Port sets the explicit port; see DefaultConfig, Validate and README.md.
	Port int `mapstructure:"port" json:"port"`
	// Database sets the explicit database; see DefaultConfig, Validate and README.md.
	Database string `mapstructure:"database" json:"database"`
	// Username sets the explicit username; see DefaultConfig, Validate and README.md.
	Username string `mapstructure:"username" json:"username"`
	// Password is explicit and is never included in local validation messages.
	Password string `mapstructure:"password" json:"password"`
	// Pool sets explicit atomic pool and transaction budgets.
	Pool atomic.Config `mapstructure:"pool" json:"pool"`
	// ConnectTimeout sets the explicit connect timeout; see DefaultConfig, Validate and README.md.
	ConnectTimeout time.Duration `mapstructure:"connect_timeout" json:"connect_timeout"`
	// TLSMode sets the explicit tlsmode; see DefaultConfig, Validate and README.md.
	TLSMode string `mapstructure:"tls_mode" json:"tls_mode"`
	// Schema sets the explicit schema; see DefaultConfig, Validate and README.md.
	Schema string `mapstructure:"schema" json:"schema"`
}

// Dependencies contains borrowed native configuration and TLS settings, copied at construction.
type Dependencies struct {
	// ConnConfig is the caller-prepared native configuration; it is copied without calling its parser.
	ConnConfig *pgx.ConnConfig
	// TLSConfig is cloned; callers must not mutate shared certificate pools during use.
	TLSConfig *tls.Config
	// PasswordProvider supplies a password for every new physical connection.
	// The callback may run concurrently. Leave Config.Password empty when using it.
	PasswordProvider func(context.Context) (string, error)
}

// DefaultConfig returns explicit defaults without choosing credentials or a host.
func DefaultConfig() Config {
	return Config{Port: 5432, Pool: atomic.DefaultConfig(), ConnectTimeout: 5 * time.Second, TLSMode: "verify-full"}
}

// Validate checks literals without silently supplying defaults.
func (c Config) Validate() error {
	if c.Host == "" || strings.ContainsAny(c.Host, "\x00,/") {
		return &ConfigError{"Host", "required DNS name or IP"}
	}
	if !validHost(c.Host) {
		return &ConfigError{"Host", "invalid DNS name or IP"}
	}
	if c.Port < 1 || c.Port > 65535 {
		return &ConfigError{"Port", "out of range"}
	}
	if c.Database == "" || strings.ContainsRune(c.Database, 0) {
		return &ConfigError{"Database", "required"}
	}
	if c.Username == "" || strings.ContainsRune(c.Username, 0) {
		return &ConfigError{"Username", "required"}
	}
	if strings.ContainsRune(c.Password, 0) {
		return &ConfigError{"Password", "invalid encoding"}
	}
	if err := c.Pool.Validate(); err != nil {
		return err
	}
	if c.ConnectTimeout <= 0 {
		return &ConfigError{"ConnectTimeout", "must be positive"}
	}
	if c.TLSMode != "verify-full" && c.TLSMode != "require" && c.TLSMode != "disable" && c.TLSMode != "verify-ca" {
		return &ConfigError{"TLSMode", "unsupported"}
	}
	if c.Schema != "" {
		for i, r := range c.Schema {
			if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && r != '_' && (i == 0 || r < '0' || r > '9') {
				return &ConfigError{"Schema", "requires one SQL identifier"}
			}
		}
	}
	return nil
}

// Connector validates and captures native settings without opening connections.
func Connector(c Config, d Dependencies) (driver.Connector, error) {
	if e := c.Validate(); e != nil {
		return nil, e
	}
	if d.PasswordProvider != nil && c.Password != "" {
		return nil, &ConfigError{"Password", "conflicts with PasswordProvider"}
	}
	security, err := buildTLS(c, d)
	if err != nil {
		return nil, err
	}
	if d.ConnConfig == nil {
		return nil, &ConfigError{"ConnConfig", "required"}
	}
	cfg := d.ConnConfig.Copy()
	cfg.Host = c.Host
	cfg.Port = uint16(c.Port) // #nosec G115 -- Validate enforces the inclusive 1..65535 range.
	cfg.Database = c.Database
	cfg.User = c.Username
	cfg.Password = c.Password
	cfg.ConnectTimeout = c.ConnectTimeout
	cfg.TLSConfig = security
	cfg.Fallbacks = nil
	cfg.RuntimeParams = map[string]string{}
	cfg.LookupFunc = net.DefaultResolver.LookupHost
	cfg.DialFunc = (&net.Dialer{Timeout: c.ConnectTimeout}).DialContext
	cfg.Tracer = nil
	cfg.OnNotice = nil
	cfg.OnNotification = nil
	cfg.OnPgError = nil
	cfg.ValidateConnect = nil
	cfg.AfterConnect = nil
	if c.Schema != "" {
		cfg.RuntimeParams["search_path"] = pgx.Identifier{c.Schema}.Sanitize()
	}
	if d.PasswordProvider == nil {
		return stdlib.GetConnector(*cfg), nil
	}
	return stdlib.GetConnector(*cfg, stdlib.OptionBeforeConnect(func(ctx context.Context, attempt *pgx.ConnConfig) error {
		secret, err := d.PasswordProvider(ctx)
		if err != nil {
			return err
		}
		if secret == "" || strings.ContainsRune(secret, 0) {
			return &ConfigError{"PasswordProvider", "returned an invalid password"}
		}
		attempt.Password = secret
		return nil
	})), nil
}

// Open constructs an owned atomic pool and checks startup connectivity.
func Open(ctx context.Context, c Config, d Dependencies) (*atomic.Pool, error) {
	if ctx == nil {
		return nil, atomic.ErrNilContext
	}
	connector, e := Connector(c, d)
	if e != nil {
		return nil, e
	}
	return atomic.Open(ctx, c.Pool, connector)
}

func validHost(host string) bool {
	if net.ParseIP(host) != nil {
		return true
	}
	if len(host) > 253 {
		return false
	}
	host = strings.TrimSuffix(host, ".")
	for _, label := range strings.Split(host, ".") {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, r := range label {
			if r != '-' && (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') {
				return false
			}
		}
	}
	return true
}

func buildTLS(c Config, d Dependencies) (*tls.Config, error) {
	if c.TLSMode == "disable" && d.TLSConfig != nil {
		return nil, &ConfigError{"TLSConfig", "conflicts with disabled TLS"}
	}
	var security *tls.Config
	if c.TLSMode != "disable" {
		security = &tls.Config{MinVersion: tls.VersionTLS12}
		if d.TLSConfig != nil {
			if d.TLSConfig.ServerName != "" && d.TLSConfig.ServerName != c.Host {
				return nil, &ConfigError{"TLSConfig", "server name conflicts with Host"}
			}
			security = d.TLSConfig.Clone()
		}
		security.ServerName = c.Host
		security.InsecureSkipVerify = c.TLSMode == "require"
	}
	if c.TLSMode == "verify-ca" {
		security.InsecureSkipVerify = true
		roots := security.RootCAs
		security.VerifyConnection = func(state tls.ConnectionState) error {
			if len(state.PeerCertificates) == 0 {
				return errors.New("postgres certificate missing")
			}
			intermediates := x509.NewCertPool()
			for _, cert := range state.PeerCertificates[1:] {
				intermediates.AddCert(cert)
			}
			_, err := state.PeerCertificates[0].Verify(x509.VerifyOptions{Roots: roots, Intermediates: intermediates, KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}})
			return err
		}
	}
	return security, nil
}
