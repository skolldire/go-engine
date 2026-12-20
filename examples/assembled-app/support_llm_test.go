package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	native "github.com/skolldire/go-engine/aws/bedrock"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/config/viper"
	"github.com/skolldire/go-engine/engine"
	"github.com/skolldire/go-engine/llm"
	"github.com/skolldire/go-engine/llm/bedrock"
)

// Exercise the actual YAML source and both composition paths with a local
// protocol fixture. The URL identifies the requested model, not a physical host.
func TestSupportModelConfiguration(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "testing")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "testing")
	t.Setenv("AWS_SESSION_TOKEN", "")
	ctx := t.Context()
	paths := make(chan string, 8)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case paths <- r.URL.Path:
		default:
			t.Error("unexpected replay")
		}
		var in struct {
			InferenceConfig struct{ MaxTokens int32 }
			ToolConfig      struct{ ToolChoice map[string]json.RawMessage }
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.InferenceConfig.MaxTokens != 1024 || in.ToolConfig.ToolChoice["any"] == nil {
			t.Error("lost inference settings")
		}
		_, _ = io.WriteString(w, `{"output":{"message":{"role":"assistant","content":[{"toolUse":{"name":"return_result","toolUseId":"id","input":{"category":"billing"}}}]}},"stopReason":"tool_use"}`)
	}))
	defer server.Close()
	session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	check := func(p llm.Provider, id string) {
		t.Helper()
		_, err := llm.ConverseJSON(ctx, p, llm.Request[map[string]string]{Input: llm.Input{Prompt: "classify", Schema: []byte(`{"type":"object"}`)}, Validate: func(out map[string]string) error {
			if out["category"] != "billing" {
				return llm.ErrInvalidResponse
			}
			return nil
		}})
		if err != nil {
			t.Fatal(err)
		}
		select {
		case got := <-paths:
			if got != "/model/"+id+"/converse" {
				t.Fatal(got)
			}
		default:
			t.Fatal("no request")
		}
	}
	var first llm.Provider
	for _, id := range []string{"model-a", "model-b"} {
		file := viper.DefaultConfig()
		file.Files = []string{"app.yaml"}
		source, err := viper.New(file, viper.Dependencies{FS: fstest.MapFS{"app.yaml": {Data: []byte("aws:\n  bedrock:\n    instances:\n      support:\n        model_id: " + id + "\n        max_tokens: 1024\n")}}})
		if err != nil {
			t.Fatal(err)
		}
		snapshot, err := engine.Load(ctx, engine.DefaultConfig(), engine.Dependencies{Sources: []config.Source{source}})
		if err != nil {
			t.Fatal(err)
		}
		p, err := openSupportLLM(ctx, snapshot, session, supportLLMSelection{Provider: "bedrock", Instance: "support"})
		if err != nil {
			t.Fatal(err)
		}
		if first == nil {
			first = p
		}
		check(p, id)
		client, err := native.New(session, native.Config{ModelID: id, MaxTokens: 1024})
		if err != nil {
			t.Fatal(err)
		}
		direct, err := bedrock.New(client)
		if err != nil {
			t.Fatal(err)
		}
		check(direct, id)
	}
	check(first, "model-a")
	if len(paths) != 0 {
		t.Fatal("extra HTTP send")
	}
}
