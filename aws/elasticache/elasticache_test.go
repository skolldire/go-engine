package elasticache

import (
	"net/url"
	"strings"
	"testing"

	"github.com/skolldire/go-engine/aws/core"
)

func TestTokenScope(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "ELASTICACHEUNITTEST")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "unit-test-signing-secret")
	t.Setenv("AWS_SESSION_TOKEN", "unit-test-session")
	session, err := core.Load(t.Context(), core.Config{Region: "us-east-1"})
	if err != nil {
		t.Fatal(err)
	}
	for _, serverless := range []bool{false, true} {
		signer, err := New(session, Config{CacheName: "orders-cache", Username: "app-user", Serverless: serverless})
		if err != nil {
			t.Fatal(err)
		}
		token, err := signer.Token(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		u, err := url.Parse("http://" + token)
		if err != nil {
			t.Fatal("invalid token URL")
		}
		q := u.Query()
		if u.Host != "orders-cache" || u.Path != "/" || q.Get("Action") != "connect" || q.Get("User") != "app-user" ||
			q.Get("X-Amz-Expires") != "900" || q.Get("X-Amz-Signature") == "" || q.Get("X-Amz-Security-Token") != "unit-test-session" ||
			!strings.Contains(q.Get("X-Amz-Credential"), "/us-east-1/elasticache/aws4_request") ||
			(q.Get("ResourceType") == "ServerlessCache") != serverless {
			t.Fatal("incorrect ElastiCache token scope")
		}
	}
}

func FuzzConfig(f *testing.F) {
	f.Add("orders-cache", "app-user")
	f.Add("host?query", "")
	f.Fuzz(func(t *testing.T, cache, user string) {
		if err := (Config{CacheName: cache, Username: user}).Validate(); err == nil && (cache == "" || user == "" || strings.ContainsAny(cache, "/?#")) {
			t.Fatal("invalid cache identity")
		}
	})
}
