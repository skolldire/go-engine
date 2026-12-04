package bedrock_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/skolldire/go-engine/llm"
)

func TestToolTurnAndStream(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Messages   []struct{ Content []map[string]json.RawMessage }
			ToolConfig struct{ Tools []json.RawMessage }
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.Messages) != 1 || len(req.Messages[0].Content) != 3 ||
			req.Messages[0].Content[1]["image"] == nil || req.Messages[0].Content[2]["document"] == nil || len(req.ToolConfig.Tools) != 1 {
			t.Error(req, err)
		}
		if !strings.HasSuffix(r.URL.Path, "/converse-stream") {
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"output":{"message":{"role":"assistant","content":[{"toolUse":{"toolUseId":"lookup-1","name":"lookup","input":{"id":42}}}]}},"stopReason":"tool_use","usage":{"inputTokens":8,"outputTokens":2,"totalTokens":10}}`)
			return
		}
		w.Header().Set("Content-Type", "application/vnd.amazon.eventstream")
		writeEvent(t, w, "messageStart", `{"role":"assistant"}`)
		writeEvent(t, w, "contentBlockStart", `{"contentBlockIndex":0,"start":{"toolUse":{"toolUseId":"lookup-1","name":"lookup"}}}`)
		writeEvent(t, w, "contentBlockDelta", `{"contentBlockIndex":0,"delta":{"toolUse":{"input":"{\"id\":"}}}`)
		writeEvent(t, w, "contentBlockDelta", `{"contentBlockIndex":0,"delta":{"toolUse":{"input":"42}"}}}`)
		writeEvent(t, w, "contentBlockStop", `{"contentBlockIndex":0}`)
		writeEvent(t, w, "messageStop", `{"stopReason":"tool_use"}`)
		writeEvent(t, w, "metadata", `{"usage":{"inputTokens":8,"outputTokens":2,"totalTokens":10},"metrics":{"latencyMs":10}}`)
	}))
	defer server.Close()
	client := bedrockFixtureClient(t, server.URL)
	request := llm.TurnRequest{
		Turns: []llm.Turn{{Role: llm.RoleUser, Parts: []llm.Part{{Text: "Look up a receipt"}, {MIME: "image/png", Data: []byte("image")}, {MIME: "application/pdf", Data: []byte("pdf")}}}},
		Tools: []llm.Tool{{Name: "lookup", Schema: []byte(`{"type":"object","properties":{"id":{"type":"integer"}},"required":["id"]}`)}},
	}
	check := func(result llm.TurnResult, err error) {
		t.Helper()
		if err != nil || len(result.Calls) != 1 || result.Calls[0].Name != "lookup" || result.Usage == nil || result.Usage.TotalTokens != 10 {
			t.Fatal(result, err)
		}
	}
	check(client.CompleteTurn(t.Context(), request))
	fragments := 0
	check(client.StreamTurn(t.Context(), request, func(llm.Fragment) error { fragments++; return nil }))
	if fragments != 3 {
		t.Fatal(fragments)
	}
}
