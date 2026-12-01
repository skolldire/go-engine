package mysql

import (
	"context"
	"crypto/tls"
	"database/sql/driver"
	"errors"
	"net"
	"strconv"
	"strings"
	"time"

	native "github.com/go-sql-driver/mysql"
	atomic "github.com/skolldire/go-engine/database/atomic"
)

// ErrInvalidConfig identifies invalid backend configuration.
var ErrInvalidConfig = errors.New("invalid mysql configuration")

// ConfigError names an invalid field without its supplied value.
type ConfigError struct {
	// Field identifies the invalid field without its supplied value.
	Field string
	// Reason describes the validation failure without secrets.
	Reason string
}

// Error returns a value-free validation message.
func (e *ConfigError) Error() string { return "mysql " + e.Field + ": " + e.Reason }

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
	// Flavor sets the explicit flavor; see DefaultConfig, Validate and README.md.
	Flavor string `mapstructure:"flavor" json:"flavor"`
	// Charset sets the explicit charset; see DefaultConfig, Validate and README.md.
	Charset string `mapstructure:"charset" json:"charset"`
	// Timezone must be exactly UTC in L11; no zone files are read.
	Timezone string `mapstructure:"timezone" json:"timezone"`
}

// Dependencies contains borrowed native configuration and TLS settings, copied at construction.
type Dependencies struct{ TLSConfig *tls.Config }

// DefaultConfig returns explicit defaults without choosing credentials or a host.
func DefaultConfig() Config {
	return Config{Port: 3306, Pool: atomic.DefaultConfig(), ConnectTimeout: 5 * time.Second, TLSMode: "verify-full", Flavor: "mysql", Charset: "utf8mb4", Timezone: "UTC"}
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
	if c.TLSMode != "verify-full" && c.TLSMode != "require" && c.TLSMode != "disable" {
		return &ConfigError{"TLSMode", "unsupported"}
	}
	if c.Flavor != "mysql" && c.Flavor != "mariadb" {
		return &ConfigError{"Flavor", "unsupported"}
	}
	if !validCharset(c.Charset) {
		return &ConfigError{"Charset", "requires one character-set identifier"}
	}
	if c.Timezone != "UTC" {
		return &ConfigError{"Timezone", "invalid location"}
	}
	return nil
}

// Connector validates and captures native settings without opening connections.
func Connector(c Config, d Dependencies) (driver.Connector, error) {
	if e := c.Validate(); e != nil {
		return nil, e
	}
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
	cfg := native.NewConfig()
	cfg.Logger = quietLogger{}
	cfg.Net = "tcp"
	cfg.Addr = net.JoinHostPort(c.Host, strconv.Itoa(c.Port))
	cfg.User = c.Username
	cfg.Passwd = c.Password
	cfg.DBName = c.Database
	cfg.Timeout = c.ConnectTimeout
	cfg.TLS = security
	cfg.ParseTime = true
	cfg.Loc = time.UTC
	cfg.Params = map[string]string{"time_zone": "'+00:00'"}
	if err := cfg.Apply(native.Charset(c.Charset, "")); err != nil {
		return nil, &ConfigError{"Charset", "invalid"}
	}
	return native.NewConnector(cfg)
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

// CapabilitySet describes the portable subset, not every server-version feature.
type CapabilitySet struct {
	// Placeholder sets the explicit placeholder; see DefaultConfig, Validate and README.md.
	Placeholder string
	// Returning sets the explicit returning; see DefaultConfig, Validate and README.md.
	Returning bool
}

// Capabilities returns conservative portable capabilities for an explicit flavor.
func Capabilities(flavor string) (CapabilitySet, error) {
	if flavor != "mysql" && flavor != "mariadb" {
		return CapabilitySet{}, &ConfigError{"Flavor", "unsupported"}
	}
	return CapabilitySet{Placeholder: "?"}, nil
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

func validCharset(value string) bool {
	if value == "" {
		return false
	}
	for i, r := range value {
		if r != '_' && (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (i == 0 || r < '0' || r > '9') {
			return false
		}
	}
	return true
}

// quietLogger disables only this connector's automatic SDK diagnostics.
type quietLogger struct{}

func (quietLogger) Print(...any) {}
