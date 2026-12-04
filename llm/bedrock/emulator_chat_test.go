package bedrock_test

import (
	"os"
	"strings"
	"testing"

	awsbedrock "github.com/skolldire/go-engine/aws/bedrock"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/llm"
	"github.com/skolldire/go-engine/llm/bedrock"
)

func TestChatAWSEmulator(t *testing.T) {
	endpoint := os.Getenv("GO_ENGINE_AWS_EMULATOR_ENDPOINT")
	if endpoint == "" {
		t.Skip("requires AWS Emulator")
	}
	session, err := core.Load(t.Context(), core.Config{Region: "us-east-1", Endpoint: endpoint})
	if err != nil {
		t.Fatal(err)
	}
	native, err := awsbedrock.New(session, awsbedrock.Config{ModelID: "amazon.nova-lite-v1:0"})
	if err != nil {
		t.Fatal(err)
	}
	provider, err := bedrock.New(native)
	if err != nil {
		t.Fatal(err)
	}
	input := llm.ChatRequest{Messages: []llm.Message{
		{Role: llm.RoleUser, Text: "Hello"}, {Role: llm.RoleAssistant, Text: "Hi"},
		{Role: llm.RoleUser, Text: "Say hello again"},
	}}
	reply, err := provider.Chat(t.Context(), input)
	if err != nil || reply.Text == "" || reply.Usage == nil {
		t.Fatalf("chat = %+v, err = %v", reply, err)
	}
	var output strings.Builder
	summary, err := provider.Stream(t.Context(), input, func(delta string) error {
		_, _ = output.WriteString(delta)
		return nil
	})
	if err != nil || output.Len() == 0 || summary.Usage == nil {
		t.Fatalf("stream = %s, summary = %+v, err = %v", output.String(), summary, err)
	}
}
