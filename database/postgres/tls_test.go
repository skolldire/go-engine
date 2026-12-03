package postgres

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"math/big"
	"testing"
	"time"
)

func TestTLSChainAndHostPolicies(t *testing.T) {
	key, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	cert := &x509.Certificate{SerialNumber: big.NewInt(1), NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour), DNSNames: []string{"different.example"}, IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	der, e := x509.CreateCertificate(rand.Reader, cert, cert, &key.PublicKey, key)
	if e != nil {
		t.Fatal(e)
	}
	parsed, e := x509.ParseCertificate(der)
	if e != nil {
		t.Fatal(e)
	}
	roots := x509.NewCertPool()
	roots.AddCert(parsed)
	c := DefaultConfig()
	c.Host = "configured.example"
	source := &tls.Config{RootCAs: roots}
	c.TLSMode = "verify-ca"
	cfg, e := buildTLS(c, Dependencies{TLSConfig: source})
	if e != nil {
		t.Fatal(e)
	}
	if e = cfg.VerifyConnection(tls.ConnectionState{PeerCertificates: []*x509.Certificate{parsed}}); e != nil {
		t.Fatal(e)
	}
	if source.InsecureSkipVerify {
		t.Fatal("mutated caller TLS")
	}
	if e = cfg.VerifyConnection(tls.ConnectionState{}); e == nil {
		t.Fatal("missing certificate accepted")
	}
	c.TLSMode = "verify-full"
	cfg, e = buildTLS(c, Dependencies{TLSConfig: source})
	if e != nil || cfg.InsecureSkipVerify || cfg.ServerName != c.Host {
		t.Fatal(cfg, e)
	}
	if e = parsed.VerifyHostname(cfg.ServerName); e == nil {
		t.Fatal("hostname mismatch accepted")
	}
	c.TLSMode = "require"
	cfg, e = buildTLS(c, Dependencies{})
	if e != nil || !cfg.InsecureSkipVerify {
		t.Fatal(e)
	}
}
