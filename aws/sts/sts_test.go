package sts

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/skolldire/go-engine/aws/core"
)

const roleARN = "arn:aws:iam::123456789012:role/uploads"

func TestAssumeRoleRenewsCredentials(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "source-key")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "source-secret")
	t.Setenv("AWS_SESSION_TOKEN", "")
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
			w.WriteHeader(400)
			return
		}
		if r.Form.Get("Action") != "AssumeRole" || r.Form.Get("RoleArn") != roleARN ||
			r.Form.Get("RoleSessionName") != "uploads" || r.Form.Get("ExternalId") != "integration" {
			t.Errorf("unexpected AssumeRole request: %v", r.Form)
		}
		if r.Header.Get("X-Amz-Security-Token") != "" || !strings.Contains(r.Header.Get("Authorization"), "Credential=source-key/") {
			t.Error("STS used the assumed session as its source")
		}
		call := calls.Add(1)
		expires := time.Now().Add(time.Hour)
		if call == 1 {
			expires = time.Now().Add(10 * time.Second)
		}
		w.Header().Set("Content-Type", "text/xml")
		fmt.Fprintf(w, "<AssumeRoleResponse><AssumeRoleResult><Credentials><AccessKeyId>assumed-%d</AccessKeyId><SecretAccessKey>temporary-secret</SecretAccessKey><SessionToken>token-%d</SessionToken><Expiration>%s</Expiration></Credentials></AssumeRoleResult></AssumeRoleResponse>", call, call, expires.UTC().Format(time.RFC3339))
	}))
	defer server.Close()
	ctx := t.Context()
	source, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	cfg := DefaultConfig()
	cfg.RoleARN, cfg.SessionName, cfg.ExternalID = roleARN, "uploads", "integration"
	assumed, err := AssumeRole(ctx, source, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 1 {
		t.Fatalf("expected one startup request, got %d", calls.Load())
	}
	var readers sync.WaitGroup
	for range 8 {
		readers.Go(func() {
			current, err := assumed.Raw().Credentials.Retrieve(ctx)
			if err != nil {
				t.Error(err)
				return
			}
			if current.AccessKeyID != "assumed-2" || current.SessionToken != "token-2" {
				t.Error("expected refreshed credentials")
			}
		})
	}
	readers.Wait()
	if calls.Load() != 2 {
		t.Fatalf("expected one renewal, got %d requests total", calls.Load())
	}
	unchanged, err := source.Raw().Credentials.Retrieve(context.Background())
	if err != nil || unchanged.AccessKeyID != "source-key" {
		t.Fatalf("source changed: %v", err)
	}
}

func FuzzConfig(f *testing.F) {
	f.Add(roleARN, "uploads", int64(3600))
	f.Fuzz(func(t *testing.T, role, name string, seconds int64) {
		_ = (Config{RoleARN: role, SessionName: name, Duration: time.Duration(seconds) * time.Second}).Validate()
	})
}
