package events

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/skolldire/go-engine/aws/core"
)

type testEvent struct {
	Order string `json:"order"`
}

func TestPublish(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "fixture")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "fixture-secret")
	t.Setenv("AWS_SESSION_TOKEN", "")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/event" || !strings.Contains(r.Header.Get("Authorization"), "/us-east-1/appsync/aws4_request") {
			t.Error("expected signed publish")
		}
		var body struct {
			Channel string
			Events  []string
		}
		if json.NewDecoder(r.Body).Decode(&body) != nil || len(body.Events) != 1 || body.Events[0] != `{"order":"42"}` {
			t.Errorf("unexpected payload %+v", body)
		}
		if body.Channel == "/orders/42" {
			fmt.Fprint(w, `{"successful":[{"identifier":"published","index":0}],"failed":[]}`)
			return
		}
		fmt.Fprint(w, `{"successful":[],"failed":[{"index":0,"errorCode":"BadRequest","errorMessage":"private"}]}`)
	}))
	defer server.Close()
	ctx := t.Context()
	session, err := core.Load(ctx, core.Config{Region: "us-east-1"})
	if err != nil {
		t.Fatal(err)
	}
	client, err := New[testEvent](session, Config{Endpoint: server.URL}, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Publish(ctx, "/orders/42", testEvent{"42"}); err != nil {
		t.Fatal(err)
	}
	if err := client.Publish(ctx, "/orders/other", testEvent{"42"}); !errors.Is(err, ErrRejected) {
		t.Fatalf("expected rejection, got %v", err)
	}
	if err := client.Publish(ctx, "/orders/*", testEvent{"42"}); !errors.Is(err, core.ErrInvalidInput) {
		t.Fatalf("expected invalid input, got %v", err)
	}
}
func FuzzConfig(f *testing.F) {
	f.Add("https://events.example.com", "/orders/42")
	f.Fuzz(func(t *testing.T, endpoint, channel string) {
		_ = (Config{Endpoint: endpoint}).Validate()
		_ = Channel(channel).Validate()
	})
}
