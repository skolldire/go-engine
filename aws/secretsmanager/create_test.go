package secretsmanager

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	sdk "github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/skolldire/go-engine/aws/core"
)

func TestAWSEmulatorCreateImmutable(t *testing.T) {
	endpoint := os.Getenv("GO_ENGINE_AWS_EMULATOR_ENDPOINT")
	if endpoint == "" {
		t.Skip("requires AWS Emulator Secrets Manager")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: endpoint})
	if err != nil {
		t.Fatal(err)
	}
	client := newSecretClient(t, session)
	const token = "00000000-0000-4000-8000-000000000001"
	const value = "synthetic-signing-key"

	t.Run("create and retry", func(t *testing.T) {
		name := secretTestName(t, client)
		for range 2 {
			if ref, err := client.CreateImmutable(ctx, name, value, token); err != nil || ref != name {
				t.Fatalf("create or retry failed: %v", err)
			}
		}
		if ref, err := client.CreateImmutable(ctx, name, "other-key", token); ref != "" || !errors.Is(err, ErrSecretConflict) {
			t.Fatalf("expected conflict: %v", err)
		}
		assertSecret(t, ctx, client, name, value)
	})
	for _, distinct := range []bool{false, true} {
		t.Run(fmt.Sprintf("concurrent distinct=%t", distinct), func(t *testing.T) {
			name := secretTestName(t, client)
			start := make(chan struct{})
			type result struct {
				value string
				err   error
			}
			results := make(chan result, 2)
			for i := range 2 {
				go func() {
					<-start
					text := value
					if distinct && i == 1 {
						text = "another-synthetic-key"
					}
					ref, err := client.CreateImmutable(ctx, name, text, fmt.Sprintf("%032d", i+1))
					if err == nil && ref != name {
						err = errors.New("unexpected secret reference")
					}
					results <- result{text, err}
				}()
			}
			close(start)
			var successes, conflicts int
			for range 2 {
				got := <-results
				switch {
				case got.err == nil:
					successes++
					assertSecret(t, ctx, client, name, got.value)
				case errors.Is(got.err, ErrSecretConflict):
					conflicts++
				default:
					t.Fatal(got.err)
				}
			}
			if distinct && (successes != 1 || conflicts != 1) || !distinct && successes != 2 {
				t.Fatalf("successes %d, conflicts %d", successes, conflicts)
			}
		})
	}

	t.Run("lost response", func(t *testing.T) {
		name := secretTestName(t, client)
		retry := newSecretClient(t, session)
		upstream := retry.native.Options().HTTPClient
		var dropped atomic.Bool
		retry.native = sdk.NewFromConfig(session.Raw(), func(o *sdk.Options) {
			o.HTTPClient = secretTransport(func(req *http.Request) (*http.Response, error) {
				resp, err := upstream.Do(req)
				if err == nil && resp.StatusCode == http.StatusOK && strings.HasSuffix(req.Header.Get("X-Amz-Target"), ".CreateSecret") && dropped.CompareAndSwap(false, true) {
					_, _ = io.Copy(io.Discard, resp.Body)
					_ = resp.Body.Close()
					return nil, io.ErrUnexpectedEOF
				}
				return resp, err
			})
		})
		if ref, err := retry.CreateImmutable(ctx, name, value, token); ref != "" || err == nil || !dropped.Load() {
			t.Fatalf("expected a lost response: %v", err)
		}
		assertSecret(t, ctx, client, name, value)
		if ref, err := retry.CreateImmutable(ctx, name, value, token); err != nil || ref != name {
			t.Fatalf("retry after a lost response: %v", err)
		}
		assertSecret(t, ctx, client, name, value)
	})
}

type secretTransport func(*http.Request) (*http.Response, error)

func (f secretTransport) Do(r *http.Request) (*http.Response, error) { return f(r) }

func newSecretClient(t *testing.T, session *core.Session) *Client {
	t.Helper()
	client, err := New(session, Config{Prefix: "go-engine/"}, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func secretTestName(t *testing.T, client *Client) string {
	t.Helper()
	name := fmt.Sprintf("go-engine/immutable-%d", time.Now().UnixNano())
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := client.Raw().DeleteSecret(ctx, &sdk.DeleteSecretInput{
			SecretId: aws.String(name), ForceDeleteWithoutRecovery: aws.Bool(true),
		}); err != nil {
			t.Error(err)
		}
	})
	return name
}

func assertSecret(t *testing.T, ctx context.Context, client *Client, name, want string) {
	t.Helper()
	if got, err := client.Get(ctx, name); err != nil || got != want {
		t.Fatalf("unexpected stored secret: %v", err)
	}
}

func TestCreateImmutableValidationAndRedaction(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "fixture")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "fixture-secret")
	t.Setenv("AWS_SESSION_TOKEN", "")
	const value = "sensitive-fixture-text"
	const token = "00000000-0000-4000-8000-000000000001"
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		var input struct{ Name, SecretString, ClientRequestToken string }
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil ||
			input.Name != "go-engine/key" || input.SecretString != value || input.ClientRequestToken != token {
			t.Error("unexpected create request")
		}
		w.Header().Set("Content-Type", "application/x-amz-json-1.1")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = fmt.Fprintf(w, `{"__type":"AccessDeniedException","Message":%q}`, value)
	}))
	defer server.Close()
	ctx := t.Context()
	session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	client := newSecretClient(t, session)
	if _, err := client.CreateImmutable(ctx, "elsewhere/key", value, token); !errors.Is(err, core.ErrInvalidInput) {
		t.Fatal("expected prefix validation")
	}
	if _, err := client.CreateImmutable(ctx, "go-engine/key", value, "short"); !errors.Is(err, core.ErrInvalidInput) {
		t.Fatal("expected token validation")
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := client.CreateImmutable(canceled, "go-engine/key", value, token); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation: %v", err)
	}
	if calls.Load() != 0 {
		t.Fatal("rejected input reached the wire")
	}
	_, err = client.CreateImmutable(ctx, "go-engine/key", value, token)
	if !errors.Is(err, core.ErrAccessDenied) {
		t.Fatal("expected access denied classification")
	}
	for cause := err; cause != nil; cause = errors.Unwrap(cause) {
		if strings.Contains(cause.Error(), value) {
			t.Fatal("secret value escaped in the error chain")
		}
	}
}
