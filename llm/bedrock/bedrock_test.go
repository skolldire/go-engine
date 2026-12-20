package bedrock_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"
	"time"

	awsbedrock "github.com/skolldire/go-engine/aws/bedrock"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/llm"
	"github.com/skolldire/go-engine/llm/bedrock"
	"github.com/skolldire/go-engine/llm/llmtest"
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

func TestStructuredTerminalFailure(t *testing.T) {
	for reason, want := range map[string]error{"max_tokens": llm.ErrTruncated, "guardrail_intervened": llm.ErrFiltered} {
		t.Run(reason, func(t *testing.T) {
			var requests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				requests.Add(1)
				_, _ = io.WriteString(w, `{"output":{"message":{"role":"assistant","content":[]}},"stopReason":"`+reason+`"}`)
			}))
			defer server.Close()
			c := bedrockFixtureClient(t, server.URL)
			body, _, err := c.ConverseStructured(t.Context(), llm.Input{Prompt: "test", Schema: []byte(`{"type":"object"}`)}, llm.GenerationOptions{})
			if !errors.Is(err, want) || llm.IsCorrectableResponse(err) || len(body) != 0 || requests.Load() != 1 {
				t.Fatal(err, requests.Load())
			}
		})
	}
}

func TestNativeSchema(t *testing.T) {
	const schema = `{"type":"object","properties":{"value":{"type":"integer"}},"required":["value"],"additionalProperties":false}`
	t.Setenv("AWS_ACCESS_KEY_ID", "testing")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "testing")
	t.Setenv("AWS_SESSION_TOKEN", "")
	for _, tc := range []struct {
		name, body, stop string
		want             error
	}{
		{"valid", `{"value":1}`, "end_turn", nil},
		{"schema", `{"other":1}`, "end_turn", llm.ErrInvalidResponse},
		{"validator", `{"value":0}`, "end_turn", llm.ErrInvalidResponse},
		{"truncated", `{"value":1}`, "max_tokens", llm.ErrTruncated},
		{"blocked", `{"value":1}`, "guardrail_intervened", llm.ErrFiltered},
		{"malformed", `{"value":`, "end_turn", llm.ErrInvalidResponse},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var sends atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				sends.Add(1)
				var request struct {
					ToolConfig   json.RawMessage
					OutputConfig struct {
						TextFormat struct {
							Type      string
							Structure struct{ JSONSchema struct{ Schema string } }
						}
					}
					InferenceConfig struct{ Temperature *float32 }
				}
				if err := json.NewDecoder(r.Body).Decode(&request); err != nil || request.ToolConfig != nil || request.OutputConfig.TextFormat.Type != "json_schema" || request.OutputConfig.TextFormat.Structure.JSONSchema.Schema != schema || request.InferenceConfig.Temperature == nil || *request.InferenceConfig.Temperature != 0 {
					t.Error("unexpected schema request")
				}
				if err := json.NewEncoder(w).Encode(map[string]any{"stopReason": tc.stop, "output": map[string]any{"message": map[string]any{"role": "assistant", "content": []any{map[string]string{"text": tc.body}}}}}); err != nil {
					t.Error(err)
				}
			}))
			defer server.Close()
			session, err := core.Load(t.Context(), core.Config{Region: "us-east-1", Endpoint: server.URL})
			if err != nil {
				t.Fatal(err)
			}
			c, err := awsbedrock.New(session, awsbedrock.Config{ModelID: "model-a"})
			if err != nil {
				t.Fatal(err)
			}
			provider, err := bedrock.NewWithJSONSchema(c)
			if err != nil {
				t.Fatal(err)
			}
			zero := 0.0
			req := llm.Request[map[string]int]{Input: llm.Input{Prompt: "test", Schema: []byte(schema)}, Validate: func(v map[string]int) error {
				if v["value"] < 1 {
					return errors.New("invalid")
				}
				return nil
			}}
			opts := llm.GenerationOptions{Temperature: &zero}
			got, err := llm.ConverseJSONWithUsage(t.Context(), provider, req, opts)
			if !errors.Is(err, tc.want) || sends.Load() != 1 || got.Model != "model-a" || got.Usage != nil || err != nil && got.Value != nil || err == nil && got.Value["value"] != 1 {
				t.Fatal(err, sends.Load())
			}
			if tc.want == nil {
				llmtest.CheckStructured(t, provider, req, opts)
			}
		})
	}
}
