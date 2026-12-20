package llmtest

import (
	"errors"
	"testing"

	"github.com/skolldire/go-engine/llm"
)

func TestProviderRecordsIndependentRequests(t *testing.T) {
	fake := New(Replies{JSON: []byte(`{"ok":true}`), Chat: llm.ChatResponse{Text: "hello", Summary: llm.Summary{
		Usage: &llm.Usage{TotalTokens: 7},
	}}, Chunks: []string{"he", "llo"}})
	ctx := t.Context()
	in := llm.Input{Prompt: "extract", Schema: []byte(`{"type":"object"}`)}
	if _, err := fake.Converse(ctx, in); err != nil {
		t.Fatal(err)
	}
	in.Schema[0] = '!'
	temp := 0.0
	req := llm.ChatRequest{Messages: []llm.Message{{Role: llm.RoleUser, Text: "hello"}}, Temperature: &temp}
	reply, err := fake.Chat(ctx, req)
	if err != nil || reply.Text != "hello" || reply.Usage.TotalTokens != 7 {
		t.Fatal(reply, err)
	}
	reply.Usage.TotalTokens = 99
	stop := errors.New("stop")
	var fragments int
	if _, err := fake.Stream(ctx, req, func(string) error { fragments++; return stop }); err != stop || fragments != 1 {
		t.Fatal(fragments, err)
	}
	req.Messages[0].Text = "changed"
	temp = 1
	calls := fake.Calls()
	if string(calls.Structured[0].Schema) != `{"type":"object"}` || calls.Chat[0].Messages[0].Text != "hello" ||
		*calls.Stream[0].Temperature != 0 {
		t.Fatal(calls)
	}
	calls.Chat[0].Messages[0].Text = "changed again"
	if fake.Calls().Chat[0].Messages[0].Text != "hello" {
		t.Fatal("history was mutated")
	}
}

func TestChatContract(t *testing.T) {
	p := New(Replies{Chat: llm.ChatResponse{Text: "hello"}, Chunks: []string{"he", "llo"}})
	CheckChat(t, p, llm.ChatRequest{Messages: []llm.Message{{Role: llm.RoleUser, Text: "say hello"}}}, "hello")
}
