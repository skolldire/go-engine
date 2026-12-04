package bedrockagent

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/bedrockagentruntime/types"
)

func TestReturnControlAndResume(t *testing.T) {
	events := make(chan types.ResponseStream, 2)
	events <- &types.ResponseStreamMemberChunk{Value: types.PayloadPart{Bytes: []byte("checking")}}
	events <- &types.ResponseStreamMemberReturnControl{Value: types.ReturnControlPayload{InvocationId: aws.String("inv-1"), InvocationInputs: []types.InvocationInputMember{
		&types.InvocationInputMemberMemberFunctionInvocationInput{Value: types.FunctionInvocationInput{ActionGroup: aws.String("orders"), Function: aws.String("lookup")}},
	}}}
	close(events)
	result, err := collect(t.Context(), "session-1", events, func() error { return nil }, nil)
	if err != nil || result.Control == nil || result.Text != "checking" || len(result.Control.Actions) != 1 {
		t.Fatal(result, err)
	}
	client := Client{cfg: Config{AgentID: "ABCDEFGHIJ", AliasID: "TSTALIASID"}}
	resume, err := client.request(Request{SessionID: result.SessionID, Return: &ActionResults{InvocationID: result.Control.InvocationID, Results: []ActionResult{
		{Action: result.Control.Actions[0], Body: "found"},
	}}})
	if err != nil || resume.SessionState == nil || aws.ToString(resume.SessionState.InvocationId) != "inv-1" || len(resume.SessionState.ReturnControlInvocationResults) != 1 {
		t.Fatal(resume, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := collect(ctx, "session-1", make(chan types.ResponseStream), func() error { return nil }, nil); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func FuzzConfig(f *testing.F) {
	f.Add("ABCDEFGHIJ", "TSTALIASID")
	f.Fuzz(func(t *testing.T, id, alias string) { _ = (Config{AgentID: id, AliasID: alias}).Validate() })
}

func ExampleConfig() {
	fmt.Println((Config{AgentID: "ABCDEFGHIJ", AliasID: "TSTALIASID"}).Validate())
	// Output: <nil>
}
