package function

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/skolldire/go-engine/aws/core"
)

func TestInvokeProtocol(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "test")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "test")
	type request struct {
		Number int `json:"number"`
	}
	type response struct {
		Answer int `json:"answer"`
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var data request
		if err := json.NewDecoder(r.Body).Decode(&data); err != nil || data.Number != 21 {
			t.Error("unexpected Lambda request", err)
		}
		if r.Method != http.MethodPost || !strings.HasSuffix(r.URL.Path, "/invocations") {
			t.Error("unexpected Lambda invocation route", r.Method, r.URL.Path)
		}
		if strings.Contains(r.URL.Path, "/broken/") {
			w.Header().Set("X-Amz-Function-Error", "Unhandled")
		}
		if _, err := w.Write([]byte(`{"answer":42}`)); err != nil {
			t.Error(err)
		}
	}))
	defer server.Close()
	ctx := t.Context()
	session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	client, err := New(session, DefaultConfig(), Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	result, err := Invoke[request, response](ctx, client, "double", request{21})
	if err != nil || result.Answer != 42 {
		t.Fatal(result, err)
	}
	if _, err := Invoke[request, response](ctx, client, "broken", request{21}); !errors.Is(err, ErrFunction) {
		t.Fatal(err)
	}
}
