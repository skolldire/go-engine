package bedrock_test

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aws/smithy-go/eventstream"
	native "github.com/skolldire/go-engine/aws/bedrock"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/llm"
	"github.com/skolldire/go-engine/llm/bedrock"
)

// This workload uses only loopback transport and deterministic wire events.
func BenchmarkLocal(b *testing.B) {
	b.Setenv("AWS_ACCESS_KEY_ID", "testing")
	b.Setenv("AWS_SECRET_ACCESS_KEY", "testing")
	var sends atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		sends.Add(1)
		w.Header().Set("Content-Type", "application/vnd.amazon.eventstream")
		for _, e := range [][2]string{{"messageStart", `{"role":"assistant"}`}, {"contentBlockDelta", `{"contentBlockIndex":0,"delta":{"text":"hi"}}`}, {"contentBlockStop", `{"contentBlockIndex":0}`}, {"messageStop", `{"stopReason":"end_turn"}`}} {
			var h eventstream.Headers
			h.Set(":message-type", eventstream.StringValue("event"))
			h.Set(":event-type", eventstream.StringValue(e[0]))
			h.Set(":content-type", eventstream.StringValue("application/json"))
			if err := eventstream.NewEncoder().Encode(w, eventstream.Message{Headers: h, Payload: []byte(e[1])}); err != nil {
				b.Error(err)
				return
			}
		}
	}))
	defer srv.Close()
	session, err := core.Load(b.Context(), core.Config{Region: "us-east-1", Endpoint: srv.URL})
	if err != nil {
		b.Fatal(err)
	}
	build := func() *bedrock.Client {
		n, err := native.New(session, native.Config{ModelID: "A"})
		if err != nil {
			b.Fatal(err)
		}
		c, err := bedrock.New(n)
		if err != nil {
			b.Fatal(err)
		}
		return c
	}
	b.Run("New", func(b *testing.B) {
		for b.Loop() {
			build()
		}
	})
	c := build()
	b.Run("Stream", func(b *testing.B) {
		req := llm.ChatRequest{Messages: []llm.Message{{Role: llm.RoleUser, Text: "hi"}}}
		var first time.Duration
		sends.Store(0)
		for b.Loop() {
			start := time.Now()
			_, err := c.Stream(b.Context(), req, func(string) error { first += time.Since(start); return nil })
			if err != nil {
				b.Fatal(err)
			}
		}
		b.ReportMetric(float64(first.Nanoseconds())/float64(b.N), "first-ns/op")
		b.ReportMetric(float64(sends.Load())/float64(b.N), "sends/op")
	})
}
