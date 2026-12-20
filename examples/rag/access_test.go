package main

import (
	"context"
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/skolldire/go-engine/aws/bedrock"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/llm"
	"github.com/skolldire/go-engine/llm/llmtest"
	"github.com/skolldire/go-engine/vector"
)

type search struct {
	vector.Store
	query func(vector.Query) []vector.Hit
}

func (s search) Query(_ context.Context, q vector.Query) ([]vector.Hit, error) {
	return s.query(q), nil
}
func TestEvidenceScope(t *testing.T) {
	p := llmtest.New(llmtest.Replies{JSON: []byte(`{"answer":"30 days","source":"returns"}`)})
	a := access{"a", "policies", "v1", func(id string) bool { return id == "returns" }}
	m := a.filter()
	m["source"] = "returns"
	m["text"] = "30 days"
	hits := []vector.Hit{{Key: "returns", Metadata: m}}
	store := search{query: func(q vector.Query) []vector.Hit {
		if !maps.Equal(q.Equals, a.filter()) {
			t.Fatal(q)
		}
		return hits
	}}
	ask := func() answer { return retrieve(t.Context(), p, store, []float32{1}, "window?", a) }
	if ask().Source != "returns" {
		t.Fatal("missing citation")
	}
	a.tenant = "b"
	if ask().Source != "" {
		t.Fatal("foreign source")
	}
	a.tenant = "a"
	a.allowed = func(string) bool { return false }
	if ask().Source != "" {
		t.Fatal("revoked source")
	}
	hits = nil
	if ask().Source != "" || len(p.Calls().StructuredWithUsage) != 1 {
		t.Fatal("unexpected generation")
	}
}

func TestBedrockModelRouting(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "testing")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "testing")
	t.Setenv("AWS_SESSION_TOKEN", "")
	var embeds, generations atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/model/" + bedrock.TitanTextEmbeddingsV2 + "/invoke":
			embeds.Add(1)
			v := make([]float32, 256)
			v[0] = 1
			if err := json.NewEncoder(w).Encode(map[string]any{"embedding": v}); err != nil {
				t.Error(err)
			}
		case "/model/generator/converse":
			generations.Add(1)
			_, _ = w.Write([]byte(`{"output":{"message":{"role":"assistant","content":[{"toolUse":{"name":"return_result","toolUseId":"abc","input":{"answer":"30 days","source":"returns"}}}]}},"stopReason":"tool_use"}`))
		default:
			t.Error(r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer server.Close()
	ctx := t.Context()
	session := must(core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: server.URL}))
	p := provider(settings{Model: "generator", EmbeddingModel: bedrock.TitanTextEmbeddingsV2, Dimension: 256, Backend: "bedrock"}, session)
	if _, err := p.Embed(ctx, llm.EmbeddingRequest{Texts: []string{"test"}}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := p.ConverseStructured(ctx, llm.Input{Prompt: "test", Schema: []byte(`{"type":"object"}`)}, llm.GenerationOptions{}); err != nil {
		t.Fatal(err)
	}
	if embeds.Load() != 1 || generations.Load() != 1 {
		t.Fatal("unexpected number of model calls")
	}
}

func TestRevokedDuringGeneration(t *testing.T) {
	checks := 0
	scope := access{"a", "orders", "v1", func(string) bool { checks++; return checks == 1 }}
	store := search{query: func(vector.Query) []vector.Hit {
		m := scope.filter()
		m["source"] = "returns"
		m["text"] = "30 days"
		return []vector.Hit{{Key: "returns", Metadata: m}}
	}}
	for _, id := range []string{"returns", "invented"} {
		checks = 0
		p := llmtest.New(llmtest.Replies{JSON: []byte(`{"answer":"30 days","source":"` + id + `"}`)})
		out := retrieve(t.Context(), p, store, []float32{1}, "window?", scope)
		if out.Source != "" || out.Answer != "Insufficient evidence." || len(p.Calls().StructuredWithUsage) != 1 {
			t.Fatal("unsafe citation")
		}
	}
}

func TestInventedCitation(t *testing.T) {
	p := llmtest.New(llmtest.Replies{JSON: []byte(`{"answer":"30 days","source":"invented"}`)})
	a := access{"a", "policies", "v1", func(string) bool { return true }}
	store := search{query: func(q vector.Query) []vector.Hit {
		m := a.filter()
		m["source"] = "returns"
		m["text"] = "30 days"
		return []vector.Hit{{Key: "returns", Metadata: m}}
	}}
	if got := retrieve(t.Context(), p, store, []float32{1}, "window?", a); got.Source != "" || got.Answer != "Insufficient evidence." || len(p.Calls().StructuredWithUsage) != 1 {
		t.Fatal("invented citation escaped")
	}
}
