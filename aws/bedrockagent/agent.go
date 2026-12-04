// Package bedrockagent invokes configured Amazon Bedrock Agents Classic aliases.
package bedrockagent

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/aws/aws-sdk-go-v2/aws"
	sdk "github.com/aws/aws-sdk-go-v2/service/bedrockagentruntime"
	"github.com/aws/aws-sdk-go-v2/service/bedrockagentruntime/types"
	"github.com/skolldire/go-engine/aws/core"
)

var (
	// ErrInvalidResponse indicates an unexpected service result.
	ErrInvalidResponse = errors.New("bedrock agent returned an invalid response")
	resourceID         = regexp.MustCompile(`^[a-zA-Z0-9]{1,10}$`)
	sessionID          = regexp.MustCompile(`^[a-zA-Z0-9._:-]{2,100}$`)
)

// Config selects an existing agent and alias.
type Config struct {
	AgentID string `mapstructure:"agent_id"`
	AliasID string `mapstructure:"alias_id"`
}

// DefaultConfig requires explicit agent and alias selection.
func DefaultConfig() Config { return Config{} }

// Validate checks the agent and alias IDs.
func (c Config) Validate() error {
	if !resourceID.MatchString(c.AgentID) || !resourceID.MatchString(c.AliasID) {
		return &core.ConfigError{Field: "agent", Reason: "requires valid agent and alias identifiers"}
	}
	return nil
}

// Client invokes the selected agent and borrows its AWS session.
type Client struct {
	session *core.Session
	native  *sdk.Client
	cfg     Config
}

// New configures a client without calling AWS.
func New(session *core.Session, cfg Config) (*Client, error) {
	if session == nil {
		return nil, &core.ConfigError{Field: "session", Reason: "is required"}
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &Client{session, sdk.NewFromConfig(session.Raw()), cfg}, nil
}

// Raw returns the native SDK client for advanced operations.
func (c *Client) Raw() *sdk.Client { return c.native }

// Request starts or continues an agent session. Supply either Text or Return.
type Request struct {
	SessionID, Text string
	EndSession      bool
	Return          *ActionResults
}

// Parameter describes an argument proposed by the agent.
type Parameter struct{ Name, Type, Value string }

// Action is an application-owned function or API request.
type Action struct {
	Group, AgentID, Function, Method, Path string
	Parameters                             []Parameter
	Body                                   map[string][]Parameter
}

// Control contains pending actions and the invocation ID needed to resume.
type Control struct {
	InvocationID string
	Actions      []Action
}

// ActionResult contains an application-provided action result.
type ActionResult struct {
	Action            Action
	Body, ContentType string
	StatusCode        int32
	Failed            bool
}

// ActionResults resumes an agent session after the caller processes pending actions.
type ActionResults struct {
	InvocationID string
	Results      []ActionResult
}

// Result contains text and any action requests that require caller approval.
type Result struct {
	SessionID, Text string
	Control         *Control
}

func (c *Client) request(r Request) (*sdk.InvokeAgentInput, error) {
	if !sessionID.MatchString(r.SessionID) || (strings.TrimSpace(r.Text) != "") == (r.Return != nil) || len(r.Text) > 64<<10 || !utf8.ValidString(r.Text) {
		return nil, &core.ConfigError{Field: "invocation", Reason: "requires a session with either text or action results"}
	}
	input := &sdk.InvokeAgentInput{AgentId: aws.String(c.cfg.AgentID), AgentAliasId: aws.String(c.cfg.AliasID), SessionId: aws.String(r.SessionID), EndSession: aws.Bool(r.EndSession)}
	if r.Return == nil {
		input.InputText = aws.String(r.Text)
		return input, nil
	}
	if r.Return.InvocationID == "" || len(r.Return.InvocationID) > 256 || len(r.Return.Results) < 1 || len(r.Return.Results) > 32 {
		return nil, &core.ConfigError{Field: "results", Reason: "requires an invocation ID and 1 to 32 action results"}
	}
	state := &types.SessionState{InvocationId: aws.String(r.Return.InvocationID)}
	for _, reply := range r.Return.Results {
		action := reply.Action
		if action.Group == "" || len(reply.Body) > 64<<10 || !utf8.ValidString(reply.Body) || (action.Function == "") == (action.Path == "") {
			return nil, &core.ConfigError{Field: "result", Reason: "invalid action or response"}
		}
		status := types.ResponseState("")
		if reply.Failed {
			status = types.ResponseStateFailure
		}
		media := reply.ContentType
		if media == "" {
			if action.Function != "" {
				media = "TEXT"
			} else {
				media = "application/json"
			}
		}
		body := map[string]types.ContentBody{media: {Body: aws.String(reply.Body)}}
		if action.Function != "" {
			result := types.FunctionResult{ActionGroup: aws.String(action.Group), Function: aws.String(action.Function), ResponseBody: body, ResponseState: status}
			if action.AgentID != "" {
				result.AgentId = aws.String(action.AgentID)
			}
			state.ReturnControlInvocationResults = append(state.ReturnControlInvocationResults, &types.InvocationResultMemberMemberFunctionResult{Value: result})
		} else {
			if action.Method == "" || reply.StatusCode < 100 || reply.StatusCode > 599 {
				return nil, &core.ConfigError{Field: "api_result", Reason: "requires a method and HTTP status"}
			}
			result := types.ApiResult{ActionGroup: aws.String(action.Group), ApiPath: aws.String(action.Path), HttpMethod: aws.String(action.Method), HttpStatusCode: aws.Int32(reply.StatusCode), ResponseBody: body, ResponseState: status}
			if action.AgentID != "" {
				result.AgentId = aws.String(action.AgentID)
			}
			state.ReturnControlInvocationResults = append(state.ReturnControlInvocationResults, &types.InvocationResultMemberMemberApiResult{Value: result})
		}
	}
	input.SessionState = state
	return input, nil
}

// Invoke sends one request and collects the emitted text.
func (c *Client) Invoke(ctx context.Context, request Request) (Result, error) {
	return c.run(ctx, request, nil)
}

// Stream emits provider byte fragments. Their boundaries can split UTF-8 code points.
func (c *Client) Stream(ctx context.Context, request Request, yield func([]byte) error) (Result, error) {
	if yield == nil {
		return Result{}, &core.ConfigError{Field: "yield", Reason: "is required"}
	}
	return c.run(ctx, request, yield)
}

func (c *Client) run(ctx context.Context, request Request, yield func([]byte) error) (Result, error) {
	input, err := c.request(request)
	if err != nil {
		return Result{}, err
	}
	if yield != nil {
		input.StreamingConfigurations = &types.StreamingConfigurations{StreamFinalResponse: true}
	}
	return core.Call(ctx, c.session, nil, "invoke agent", c.cfg.AgentID, func(ctx context.Context) (Result, error) {
		out, err := c.native.InvokeAgent(ctx, input)
		if err != nil {
			return Result{}, err
		}
		stream := out.GetStream()
		if stream == nil {
			return Result{}, ErrInvalidResponse
		}
		defer func() { _ = stream.Close() }()
		return collect(ctx, aws.ToString(out.SessionId), stream.Events(), stream.Err, yield)
	})
}

func collect(ctx context.Context, session string, events <-chan types.ResponseStream, streamErr func() error, yield func([]byte) error) (Result, error) {
	out := Result{SessionID: session}
	var text strings.Builder
	for {
		select {
		case <-ctx.Done():
			return Result{}, ctx.Err()
		case event, ok := <-events:
			if !ok {
				if err := streamErr(); err != nil {
					return Result{}, err
				}
				if err := ctx.Err(); err != nil {
					return Result{}, err
				}
				if out.Control == nil && text.Len() == 0 || !utf8.ValidString(text.String()) {
					return Result{}, ErrInvalidResponse
				}
				out.Text = text.String()
				return out, nil
			}
			switch part := event.(type) {
			case *types.ResponseStreamMemberChunk:
				if text.Len()+len(part.Value.Bytes) > 1<<20 {
					return Result{}, ErrInvalidResponse
				}
				text.Write(part.Value.Bytes)
				if yield != nil && len(part.Value.Bytes) > 0 {
					if err := yield(part.Value.Bytes); err != nil {
						return Result{}, err
					}
				}
			case *types.ResponseStreamMemberReturnControl:
				if out.Control != nil {
					return Result{}, ErrInvalidResponse
				}
				var err error
				out.Control, err = decodeControl(part.Value)
				if err != nil {
					return Result{}, err
				}
			}
		}
	}
}

func decodeControl(value types.ReturnControlPayload) (*Control, error) {
	out := &Control{InvocationID: aws.ToString(value.InvocationId)}
	if out.InvocationID == "" || len(value.InvocationInputs) == 0 || len(value.InvocationInputs) > 32 {
		return nil, ErrInvalidResponse
	}
	for _, input := range value.InvocationInputs {
		var action Action
		switch input := input.(type) {
		case *types.InvocationInputMemberMemberFunctionInvocationInput:
			value := input.Value
			action = Action{Group: aws.ToString(value.ActionGroup), AgentID: aws.ToString(value.AgentId), Function: aws.ToString(value.Function)}
			for _, arg := range value.Parameters {
				action.Parameters = append(action.Parameters, Parameter{aws.ToString(arg.Name), aws.ToString(arg.Type), aws.ToString(arg.Value)})
			}
		case *types.InvocationInputMemberMemberApiInvocationInput:
			value := input.Value
			action = Action{Group: aws.ToString(value.ActionGroup), AgentID: aws.ToString(value.AgentId), Path: aws.ToString(value.ApiPath), Method: aws.ToString(value.HttpMethod)}
			for _, arg := range value.Parameters {
				action.Parameters = append(action.Parameters, Parameter{aws.ToString(arg.Name), aws.ToString(arg.Type), aws.ToString(arg.Value)})
			}
			if value.RequestBody != nil {
				action.Body = make(map[string][]Parameter, len(value.RequestBody.Content))
				for media, body := range value.RequestBody.Content {
					for _, arg := range body.Properties {
						action.Body[media] = append(action.Body[media], Parameter{aws.ToString(arg.Name), aws.ToString(arg.Type), aws.ToString(arg.Value)})
					}
				}
			}
		default:
			return nil, ErrInvalidResponse
		}
		if action.Group == "" || (action.Function == "") == (action.Path == "") {
			return nil, ErrInvalidResponse
		}
		out.Actions = append(out.Actions, action)
	}
	return out, nil
}
