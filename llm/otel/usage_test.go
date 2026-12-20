package llmotel

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/skolldire/go-engine/llm"
	"github.com/skolldire/go-engine/llm/llmtest"
	"github.com/skolldire/go-engine/llm/retryafter"
	"github.com/skolldire/go-engine/llm/routing"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/metric/noop"
	tracenoop "go.opentelemetry.io/otel/trace/noop"
)

type tokenMeter struct {
	noop.Meter
	counts map[string][]int64
	fail   bool
}

func (m *tokenMeter) Int64Histogram(name string, _ ...metric.Int64HistogramOption) (metric.Int64Histogram, error) {
	if m.fail || name != "gen_ai.client.token.usage" {
		return nil, errors.New("instrument unavailable")
	}
	return tokenHistogram{counts: m.counts}, nil
}

type tokenHistogram struct {
	noop.Int64Histogram
	counts map[string][]int64
}

func (h tokenHistogram) Record(_ context.Context, n int64, opts ...metric.RecordOption) {
	cfg := metric.NewRecordConfig(opts)
	attrs := cfg.Attributes()
	kind, _ := attrs.Value("gen_ai.token.type")
	key := kind.AsString()
	h.counts[key] = append(h.counts[key], n)
}

func TestTokenMetrics(t *testing.T) {
	base, err := New(Config{"provider", "model"}, tracenoop.NewTracerProvider().Tracer("test"), nil)
	if err != nil {
		t.Fatal(err)
	}
	m := &tokenMeter{counts: make(map[string][]int64)}
	d, err := base.WithTokenUsage(m)
	if err != nil {
		t.Fatal(err)
	}
	req := llm.ChatRequest{Messages: []llm.Message{{Role: llm.RoleUser, Text: "test"}}}
	for _, usage := range []*llm.Usage{nil, {InputTokens: 3, OutputTokens: 5, TotalTokens: 8}} {
		p := llmtest.New(llmtest.Replies{Chunks: []string{"a", "b"}, Chat: llm.ChatResponse{Summary: llm.Summary{Usage: usage}}})
		if _, err := base.Chat(p).Chat(t.Context(), req); err != nil {
			t.Fatal(err)
		}
		if _, err := d.Chat(p).Stream(t.Context(), req, func(string) error { return nil }); err != nil {
			t.Fatal(err)
		}
	}
	p := llmtest.New(llmtest.Replies{Embeddings: llm.EmbeddingResponse{Usage: &llm.Usage{InputTokens: 2, TotalTokens: 2}}})
	if _, err := d.Embeddings(p).Embed(t.Context(), llm.EmbeddingRequest{Texts: []string{"test"}}); err != nil {
		t.Fatal(err)
	}
	in, out := m.counts["input"], m.counts["output"]
	if len(m.counts) != 2 || len(in) != 2 || len(out) != 1 || in[0] != 3 || in[1] != 2 || out[0] != 5 {
		t.Fatal(m.counts)
	}
	m.fail = true
	if _, err := base.WithTokenUsage(m); err == nil {
		t.Fatal("missing initialization error")
	}
}

func TestUsageAcrossDestinations(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	meter := &tokenMeter{counts: make(map[string][]int64)}
	dest := []routing.Destination{}
	for _, id := range []string{"A", "B"} {
		d, err := New(Config{"test", id}, tracenoop.NewTracerProvider().Tracer("fixture"), nil)
		if err != nil {
			t.Fatal(err)
		}
		d, err = d.WithTokenUsage(meter)
		if err != nil {
			t.Fatal(err)
		}
		reply := llmtest.Replies{Chunks: []string{"ok"}, Chat: llm.ChatResponse{Summary: llm.Summary{Usage: &llm.Usage{InputTokens: 3}}}}
		if id == "A" {
			reply = llmtest.Replies{Err: retryafter.Throttle(http.Header{"Retry-After": {"0"}}, false, time.Now(), nil)}
		}
		dest = append(dest, routing.Destination{ID: id, Client: d.Chat(llmtest.New(reply))})
	}
	var attempts string
	_, err := routing.Stream(ctx, llm.ChatRequest{Messages: []llm.Message{{Role: llm.RoleUser, Text: "private"}}}, dest, 2, func(_ context.Context, id string, _ error) error { attempts += id; return nil }, func(string) error { return nil })
	if err != nil || attempts != "AB" || len(meter.counts["input"]) != 1 || meter.counts["input"][0] != 3 || len(meter.counts["output"]) != 0 {
		t.Fatal(err, attempts, meter.counts)
	}
}
