package rds

import (
	"net/url"
	"testing"

	"github.com/skolldire/go-engine/aws/core"
)

func TestTokenScope(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "RDSUNITTEST")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "unit-test-signing-secret")
	t.Setenv("AWS_SESSION_TOKEN", "unit-test-session")
	session, err := core.Load(t.Context(), core.Config{Region: "us-east-1"})
	if err != nil {
		t.Fatal(err)
	}
	signer, err := New(session, Config{Host: "orders.example.us-east-1.rds.amazonaws.com", Port: 5432, Username: "orders"})
	if err != nil {
		t.Fatal(err)
	}
	token, err := signer.Token(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := url.Parse("https://" + token)
	if err != nil {
		t.Fatal("invalid token URL")
	}
	q := parsed.Query()
	if parsed.Path != "/" || parsed.Host != "orders.example.us-east-1.rds.amazonaws.com:5432" || q.Get("DBUser") != "orders" || q.Get("Action") != "connect" || q.Get("X-Amz-Expires") != "900" || q.Get("X-Amz-Signature") == "" {
		t.Fatal("token has incorrect RDS connection scope")
	}
}

func FuzzConfig(f *testing.F) {
	f.Add("orders.example.us-east-1.rds.amazonaws.com", "orders", 5432)
	f.Add("localhost/?", "bad\x00", 0)
	f.Fuzz(func(t *testing.T, host, user string, port int) {
		if err := (Config{Host: host, Port: port, Username: user}).Validate(); err == nil && (host == "" || user == "" || port < 1 || port > 65535) {
			t.Fatal("accepted invalid configuration")
		}
	})
}
