package core

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
)

var testAudienceSequence atomic.Uint64

func TestCredentialModes(t *testing.T) {
	for _, tc := range []struct {
		mode     Mode
		clientID string
	}{
		{DefaultAzureCredential, "00000000-0000-0000-0000-000000000002"},
		{ManagedIdentity, ""},
		{ManagedIdentity, "00000000-0000-0000-0000-000000000001"},
	} {
		t.Run(string(tc.mode)+tc.clientID, func(t *testing.T) {
			// The SDK cache outlives each test execution under go test -count.
			resource := "https://example.invalid/" + strconv.FormatUint(testAudienceSequence.Add(1), 10)
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				if r.Header.Get("X-Identity-Header") != "fixture" || r.URL.Query().Get("resource") != resource ||
					r.URL.Query().Get("client_id") != tc.clientID {
					t.Error("unexpected managed identity request")
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(map[string]any{
					"access_token": "fixture-token", "expires_in": 3600,
					"expires_on": time.Now().Add(time.Hour).Unix(), "resource": resource, "token_type": "Bearer",
				})
			}))
			defer server.Close()
			t.Setenv("IDENTITY_ENDPOINT", server.URL)
			t.Setenv("IDENTITY_HEADER", "fixture")
			t.Setenv("AZURE_TOKEN_CREDENTIALS", "ManagedIdentityCredential")
			t.Setenv("AZURE_CLIENT_ID", tc.clientID)

			cfg := DefaultConfig()
			cfg.Mode = tc.mode
			if tc.mode == ManagedIdentity {
				cfg.ClientID = tc.clientID
			}
			session, err := New(cfg, Dependencies{HTTPClient: server.Client()})
			if err != nil {
				t.Fatal(err)
			}
			if calls.Load() != 0 {
				t.Fatal("constructor obtained a token")
			}
			source, err := session.TokenSource(resource + "/.default")
			if err != nil {
				t.Fatal(err)
			}
			for range 2 {
				token, err := source(t.Context())
				if err != nil || token != "fixture-token" {
					t.Fatalf("token acquisition failed: %v, cause %v", err, errors.Unwrap(err))
				}
			}
			if n := calls.Load(); n != 1 {
				t.Fatalf("identity endpoint calls = %d, want 1", n)
			}
			ctx, cancel := context.WithCancel(t.Context())
			cancel()
			if _, err := source(ctx); !errors.Is(err, context.Canceled) {
				t.Fatalf("canceled request: %v", err)
			}
		})
	}
}

func TestCredentialErrors(t *testing.T) {
	for status, want := range map[int]error{401: ErrAuthentication, 429: ErrThrottled, 503: ErrUnavailable} {
		native := &azidentity.AuthenticationFailedError{RawResponse: &http.Response{StatusCode: status}}
		var recovered *azidentity.AuthenticationFailedError
		if err := classify(native); !errors.Is(err, want) || !errors.As(err, &recovered) {
			t.Fatal(err)
		}
	}
}

func FuzzConfig(f *testing.F) {
	f.Add("default", "", int64(time.Second))
	f.Add("managed_identity", "client-id", int64(time.Second))
	f.Fuzz(func(t *testing.T, mode, id string, timeout int64) {
		cfg := Config{Mode: Mode(mode), ClientID: id, Timeout: time.Duration(timeout)}
		if cfg.Validate() == nil && (cfg.Timeout <= 0 || cfg.Mode == DefaultAzureCredential && id != "") {
			t.Fatalf("accepted invalid settings: %+v", cfg)
		}
	})
}
