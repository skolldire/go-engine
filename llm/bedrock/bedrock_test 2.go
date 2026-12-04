package bedrock_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	awsbedrock "github.com/skolldire/go-engine/aws/bedrock"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/llm"
	"github.com/skolldire/go-engine/llm/bedrock"
)

func TestBedrockProvider(t *testing.T) {
	endpoint := os.Getenv("GO_ENGINE_AWS_EMULATOR_ENDPOINT")
	if endpoint == "" {
		t.Skip("requires AWS Emulator Bedrock Runtime")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 25*time.Second)
	defer cancel()
	session, err := core.Load(ctx, core.Config{Endpoint: endpoint, Region: "us-east-1"})
	if err != nil {
		t.Fatal(err)
	}
	native, err := awsbedrock.New(session, awsbedrock.Config{ModelID: "amazon.nova-lite-v1:0"})
	if err != nil {
		t.Fatal(err)
	}
	client, err := bedrock.New(native)
	if err != nil {
		t.Fatal(err)
	}
	type result struct {
		Category string `json:"category"`
	}
	got, err := llm.ConverseJSON(ctx, client, llm.Request[result]{
		Input: llm.Input{
			Prompt: "I was charged twice.",
			Schema: []byte(`{"type":"object","properties":{"category":{"type":"string","enum":["billing"]}},"required":["category"],"additionalProperties":false}`),
		},
		Validate: func(r result) error {
			if r.Category != "billing" {
				return errors.New("invalid category")
			}
			return nil
		},
	})
	if err != nil || got.Category != "billing" {
		t.Fatalf("result = %+v, err = %v", got, err)
	}
}

func FuzzConverseSchema(f *testing.F) {
	f.Setenv("AWS_ACCESS_KEY_ID", "testing")
	f.Setenv("AWS_SECRET_ACCESS_KEY", "testing")
	f.Setenv("AWS_SESSION_TOKEN", "")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"output":{"message":{"role":"assistant","content":[{"toolUse":{"name":"return_result","toolUseId":"result","input":{"category":"billing"}}}]}},"stopReason":"tool_use"}`)
	}))
	defer server.Close()
	session, err := core.Load(context.Background(), core.Config{Region: "us-east-1", Endpoint: server.URL})
	if err != nil {
		f.Fatal(err)
	}
	native, err := awsbedrock.New(session, awsbedrock.Config{ModelID: "amazon.nova-lite-v1:0"})
	if err != nil {
		f.Fatal(err)
	}
	client, err := bedrock.New(native)
	if err != nil {
		f.Fatal(err)
	}
	f.Add(`{"type":"object"}`)
	f.Add(`{"type":"array"}`)
	f.Fuzz(func(t *testing.T, schema string) {
		in := llm.Input{Prompt: "Classify", Schema: json.RawMessage(schema)}
		got, err := client.Converse(t.Context(), in)
		if in.Validate() != nil {
			if !errors.Is(err, llm.ErrInvalidInput) {
				t.Fatalf("invalid schema: %v", err)
			}
			return
		}
		var result map[string]string
		if err != nil || json.Unmarshal(got, &result) != nil || result["category"] != "billing" {
			t.Fatalf("unexpected result: %s, err = %v", got, err)
		}
	})
}
