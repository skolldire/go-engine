// Package transport constructs gRPC transport credentials from explicit TLS configuration.
package transport

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"os"

	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
)

// TLSConfig selects verified TLS or explicit plaintext for the transport.
type TLSConfig struct {
	Mode       string `mapstructure:"mode" json:"mode"`
	ServerName string `mapstructure:"server_name" json:"server_name"`
	CAFile     string `mapstructure:"ca_file" json:"ca_file"`
	CertFile   string `mapstructure:"cert_file" json:"cert_file"`
	KeyFile    string `mapstructure:"key_file" json:"key_file"`
}

// Validate checks transport settings without reading files.
func (c TLSConfig) Validate(server bool) error {
	switch c.Mode {
	case "verify":
		if server && c.ServerName != "" {
			return errors.New("server_name applies only to clients")
		}
		if (c.CertFile == "") != (c.KeyFile == "") || (server && c.CertFile == "") {
			return errors.New("certificate and key must be supplied together and are required on a TLS server")
		}
	case "insecure":
		if c.CAFile != "" || c.CertFile != "" || c.KeyFile != "" || c.ServerName != "" {
			return errors.New("TLS options require verify mode")
		}
	default:
		return errors.New("mode must be verify or insecure")
	}
	return nil
}

// Credentials builds the selected transport. A server CA bundle enables client certificate verification.
func (c TLSConfig) Credentials(server bool) (credentials.TransportCredentials, error) {
	if c.Mode == "insecure" {
		return insecure.NewCredentials(), nil
	}
	cfg := &tls.Config{MinVersion: tls.VersionTLS12, ServerName: c.ServerName}
	if c.CAFile != "" {
		pem, err := os.ReadFile(c.CAFile)
		if err != nil {
			return nil, fmt.Errorf("load CA bundle: %w", err)
		}
		cas := x509.NewCertPool()
		if !cas.AppendCertsFromPEM(pem) {
			return nil, errors.New("CA bundle contains no certificates")
		}
		if server {
			cfg.ClientCAs = cas
			cfg.ClientAuth = tls.RequireAndVerifyClientCert
		} else {
			cfg.RootCAs = cas
		}
	}
	if c.CertFile != "" {
		certificate, err := tls.LoadX509KeyPair(c.CertFile, c.KeyFile)
		if err != nil {
			return nil, fmt.Errorf("load TLS certificate: %w", err)
		}
		cfg.Certificates = []tls.Certificate{certificate}
	}
	return credentials.NewTLS(cfg), nil
}
