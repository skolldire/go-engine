package server

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"math/big"
	"os"
	"path/filepath"
	"runtime/pprof"
	"testing"
	"time"

	"github.com/skolldire/go-engine/rpc/grpc/client"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

func TestVerifiedTLSAndCleanDrain(t *testing.T) {
	cert, key := testCertificate(t)
	cfg := DefaultConfig()
	cfg.Listen = "127.0.0.1:0"
	cfg.TLS.CertFile, cfg.TLS.KeyFile = cert, key
	srv, err := New(cfg, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	if err := srv.Register(func(s *grpc.Server) {
		healthpb.RegisterHealthServer(s, health.NewServer())
	}); err != nil {
		t.Fatal(err)
	}
	serveCtx, stop := context.WithCancel(t.Context())
	defer stop()
	served := startServer(t, srv, serveCtx)
	if err := srv.Register(func(*grpc.Server) {}); !errors.Is(err, ErrAlreadyStarted) {
		t.Fatalf("Register while serving: %v", err)
	}
	if err := srv.Serve(t.Context()); !errors.Is(err, ErrAlreadyStarted) {
		t.Fatalf("second Serve: %v", err)
	}
	dial := client.DefaultConfig()
	dial.Target = srv.Address()
	dial.TLS.ServerName = "orders.test"
	dial.TLS.CAFile = cert
	dial.WaitForReady = true
	cli, err := client.Open(t.Context(), dial, client.Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cli.Close() }()
	res, err := healthpb.NewHealthClient(cli.Connection()).Check(t.Context(), &healthpb.HealthCheckRequest{})
	if err != nil || res.GetStatus() != healthpb.HealthCheckResponse_SERVING {
		t.Fatalf("TLS health call: %v, %v", res, err)
	}
	stop()
	if err := <-served; err != nil {
		t.Fatal(err)
	}
}

func TestNoLeakedShutdownGoroutines(t *testing.T) {
	profile := pprof.Lookup("goroutineleak")
	if profile == nil || profile.Count() != 0 {
		t.Fatal("goroutineleak profile unavailable or reports a leak")
	}
}

func testCertificate(t *testing.T) (string, string) {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	cert := &x509.Certificate{
		SerialNumber: big.NewInt(1), DNSNames: []string{"orders.test"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		KeyUsage:    x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		IsCA:        true, BasicConstraintsValid: true,
	}
	certDER, err := x509.CreateCertificate(rand.Reader, cert, cert, &priv.PublicKey, priv)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalECPrivateKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	certFile, keyFile := filepath.Join(dir, "cert.pem"), filepath.Join(dir, "key.pem")
	if err := os.WriteFile(certFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certDER}), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keyFile, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER}), 0600); err != nil {
		t.Fatal(err)
	}
	return certFile, keyFile
}
