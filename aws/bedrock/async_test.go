package bedrock

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/skolldire/go-engine/aws/core"
)

const testARN = "arn:aws:bedrock:us-east-1:123456789012:async-invoke/abcdef123456"

func asyncFixture(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	t.Setenv("AWS_ACCESS_KEY_ID", "testing")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "testing")
	t.Setenv("AWS_SESSION_TOKEN", "")
	s := httptest.NewServer(handler)
	t.Cleanup(s.Close)
	session, err := core.Load(t.Context(), core.Config{Region: "us-east-1", Endpoint: s.URL})
	if err != nil {
		t.Fatal(err)
	}
	c, err := New(session, Config{ModelID: "example-v1"})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestAsyncInvocation(t *testing.T) {
	var starts, polls atomic.Int32
	c := asyncFixture(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == "POST" && r.URL.Path == "/async-invoke" {
			starts.Add(1)
			var req struct {
				ModelID, ClientRequestToken string
				ModelInput                  struct{ Prompt string }
				OutputDataConfig            struct {
					S3OutputDataConfig struct{ S3URI, KMSKeyID string }
				}
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ModelID != "example-v1" || req.ClientRequestToken != "intent-1" || req.ModelInput.Prompt != "private" || req.OutputDataConfig.S3OutputDataConfig.S3URI != "s3://example/out" || req.OutputDataConfig.S3OutputDataConfig.KMSKeyID != "key" {
				t.Error("incorrect native payload")
			}
			_, _ = fmt.Fprintf(w, `{"invocationArn":%q}`, testARN)
			return
		}
		if r.Method != "GET" || r.URL.Path != "/async-invoke/"+testARN {
			t.Error(r.URL.Path)
		}
		status := "InProgress"
		if polls.Add(1) > 1 {
			status = "Completed"
		}
		_, _ = fmt.Fprintf(w, `{"invocationArn":%q,"status":%q,"outputDataConfig":{"s3OutputDataConfig":{"s3Uri":"s3://example/out"}}}`, testARN, status)
	})
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	arn, err := c.StartAsync(ctx, AsyncRequest{Token: "intent-1", Input: map[string]any{"prompt": "private"}, OutputURI: "s3://example/out", KMSKeyID: "key"})
	if err != nil || arn != testARN {
		t.Fatal(arn, err)
	}
	got, err := c.WaitAsync(ctx, arn, time.Millisecond)
	if err != nil || got.Status != "Completed" || got.OutputURI != "s3://example/out" || starts.Load() != 1 || polls.Load() != 2 {
		t.Fatal(got, err)
	}
}

func TestAsyncFailure(t *testing.T) {
	var calls atomic.Int32
	c := asyncFixture(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Method == "POST" {
			w.WriteHeader(503)
			return
		}
		_, _ = fmt.Fprintf(w, `{"invocationArn":%q,"status":"Failed","failureMessage":"private","outputDataConfig":{"s3OutputDataConfig":{"s3Uri":"s3://example/out"}}}`, testARN)
	})
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	if _, err := c.StartAsync(ctx, AsyncRequest{Token: "bad token"}); err == nil {
		t.Fatal("invalid request")
	}
	if _, err := c.GetAsync(ctx, "wrong"); err == nil {
		t.Fatal("invalid ARN")
	}
	if _, err := c.WaitAsync(context.Background(), testARN, time.Second); err == nil {
		t.Fatal("missing deadline")
	}
	if _, err := c.WaitAsync(ctx, testARN, 0); err == nil {
		t.Fatal("invalid interval")
	}
	if calls.Load() != 0 {
		t.Fatal("invalid input reached provider")
	}
	if _, err := c.StartAsync(ctx, AsyncRequest{Token: "intent", Input: map[string]any{"prompt": "private"}, OutputURI: "s3://example/out"}); err == nil || strings.Contains(err.Error(), "private") {
		t.Fatal("expected safe provider failure")
	}
	got, err := c.WaitAsync(ctx, testARN, time.Second)
	if got.Status != "Failed" || !errors.Is(err, ErrInvocationFailed) || strings.Contains(err.Error(), "private") {
		t.Fatal("expected safe terminal failure")
	}
	cancel()
	if _, err := c.WaitAsync(ctx, testARN, time.Second); !errors.Is(err, context.Canceled) || calls.Load() != 2 {
		t.Fatal(err, calls.Load())
	}
}

func TestResumeAfterLocalDeadline(t *testing.T) {
	var polls atomic.Int32
	c := asyncFixture(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/async-invoke/"+testARN {
			t.Error("unexpected operation")
		}
		polls.Add(1)
		_, _ = fmt.Fprintf(w, `{"invocationArn":%q,"status":"Completed","outputDataConfig":{"s3OutputDataConfig":{"s3Uri":"s3://example/out"}}}`, testARN)
	})
	ctx, cancel := context.WithDeadline(t.Context(), time.Unix(1, 0))
	defer cancel()
	if _, err := c.WaitAsync(ctx, testARN, time.Second); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	got, err := c.GetAsync(t.Context(), testARN)
	if err != nil || got.Status != "Completed" || polls.Load() != 1 {
		t.Fatal(err, polls.Load())
	}
}

func TestAsyncLostReceipt(t *testing.T) {
	var sends atomic.Int32
	c := asyncFixture(t, func(w http.ResponseWriter, r *http.Request) {
		var body struct{ ClientRequestToken string }
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.ClientRequestToken != "intent-1" {
			t.Error("missing original intent")
		}
		if sends.Add(1) == 1 {
			panic(http.ErrAbortHandler)
		}
		_, _ = fmt.Fprintf(w, `{"invocationArn":%q}`, testARN)
	})
	req := AsyncRequest{Token: "intent-1", Input: map[string]any{"prompt": "private"}, OutputURI: "s3://example/out"}
	if arn, err := c.StartAsync(t.Context(), req); err == nil || arn != "" || sends.Load() != 1 {
		t.Fatal("uncertain submission was replayed or reported as successful")
	}
	// Simulate a destination that reconciles by the original token.
	if arn, err := c.StartAsync(t.Context(), req); err != nil || arn != testARN || sends.Load() != 2 {
		t.Fatal(arn, err, sends.Load())
	}
}
