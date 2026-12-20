package bedrock

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"slices"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	sdk "github.com/aws/aws-sdk-go-v2/service/bedrockruntime"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime/document"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime/types"
	smithydocument "github.com/aws/smithy-go/document"
	awsbedrock "github.com/skolldire/go-engine/aws/bedrock"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/llm"
)

var _ llm.TurnProvider = (*Client)(nil)

func (c *Client) turnInput(op Operation, in llm.TurnRequest) (sdk.ConverseInput, error) {
	var out sdk.ConverseInput
	if err := in.Validate(); err != nil {
		return out, err
	}
	if err := c.checkTurn(op, in); err != nil {
		return out, err
	}
	out.ModelId = aws.String(c.aws.ModelID())
	maxTokens := in.Options.MaxTokens
	if maxTokens == nil {
		maxTokens = aws.Int32(c.aws.MaxTokens())
	} else if *maxTokens == 0 {
		return out, llm.ErrUnsupported
	}
	out.InferenceConfig = &types.InferenceConfiguration{MaxTokens: maxTokens}
	if in.Options.Temperature != nil {
		out.InferenceConfig.Temperature = aws.Float32(float32(*in.Options.Temperature))
	}
	if len(in.Tools) > 0 {
		out.ToolConfig = &types.ToolConfiguration{}
	}
	for _, tool := range in.Tools {
		schema, err := toDocument(tool.Schema)
		if err != nil {
			return out, err
		}
		spec := types.ToolSpecification{Name: aws.String(tool.Name), InputSchema: &types.ToolInputSchemaMemberJson{Value: schema}}
		if tool.Description != "" {
			spec.Description = aws.String(tool.Description)
		}
		out.ToolConfig.Tools = append(out.ToolConfig.Tools, &types.ToolMemberToolSpec{Value: spec})
	}
	for _, turn := range in.Turns {
		if turn.Role == llm.RoleSystem {
			for _, part := range turn.Parts {
				out.System = append(out.System, &types.SystemContentBlockMemberText{Value: part.Text})
			}
			continue
		}
		message := types.Message{Role: types.ConversationRole(turn.Role)}
		if turn.Role == llm.RoleTool {
			message.Role = types.ConversationRoleUser
			result := types.ToolResultBlock{ToolUseId: aws.String(turn.ToolCallID)}
			for _, part := range turn.Parts {
				result.Content = append(result.Content, &types.ToolResultContentBlockMemberText{Value: part.Text})
			}
			message.Content = []types.ContentBlock{&types.ContentBlockMemberToolResult{Value: result}}
		} else {
			hasText, hasDocument := false, false
			for _, part := range turn.Parts {
				block, err := bedrockPart(part)
				if err != nil {
					return out, err
				}
				switch block.(type) {
				case *types.ContentBlockMemberText:
					hasText = true
				case *types.ContentBlockMemberDocument:
					hasDocument = true
				}
				message.Content = append(message.Content, block)
			}
			if hasDocument && !hasText {
				return out, &llm.ConfigError{Field: "document", Reason: "Bedrock requires a text part with a document"}
			}
			for _, call := range turn.Calls {
				arguments, err := toDocument(call.Arguments)
				if err != nil {
					return out, err
				}
				message.Content = append(message.Content, &types.ContentBlockMemberToolUse{Value: types.ToolUseBlock{
					ToolUseId: aws.String(call.ID), Name: aws.String(call.Name), Input: arguments,
				}})
			}
		}
		last := len(out.Messages) - 1
		if last >= 0 && out.Messages[last].Role == message.Role {
			out.Messages[last].Content = append(out.Messages[last].Content, message.Content...)
		} else {
			out.Messages = append(out.Messages, message)
		}
	}
	return out, nil
}

func toDocument(raw json.RawMessage) (document.Interface, error) {
	var value any
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(&value); err != nil {
		return nil, llm.ErrInvalidInput
	}
	return document.NewLazyDocument(documentNumbers(value)), nil
}

func documentNumbers(value any) any {
	switch x := value.(type) {
	case json.Number:
		return smithydocument.Number(x)
	case map[string]any:
		for key, entry := range x {
			x[key] = documentNumbers(entry)
		}
	case []any:
		for i, entry := range x {
			x[i] = documentNumbers(entry)
		}
	}
	return value
}

func bedrockPart(p llm.Part) (types.ContentBlock, error) {
	if p.MIME == "" {
		return &types.ContentBlockMemberText{Value: p.Text}, nil
	}
	if p.URI != "" {
		return nil, llm.ErrUnsupported
	}
	switch p.MIME {
	case "image/jpeg", "image/png", "image/gif", "image/webp":
		format := strings.TrimPrefix(p.MIME, "image/")
		if len(p.Data) > 3750*1024 {
			return nil, &llm.ConfigError{Field: "image", Reason: "exceeds the Bedrock image byte limit"}
		}
		return &types.ContentBlockMemberImage{Value: types.ImageBlock{Format: types.ImageFormat(format), Source: &types.ImageSourceMemberBytes{Value: p.Data}}}, nil
	case "application/pdf":
		if len(p.Data) > 4500*1024 {
			return nil, &llm.ConfigError{Field: "document", Reason: "exceeds the Bedrock document byte limit"}
		}
		return &types.ContentBlockMemberDocument{Value: types.DocumentBlock{
			Format: types.DocumentFormatPdf, Name: aws.String("Document"), Source: &types.DocumentSourceMemberBytes{Value: p.Data},
		}}, nil
	default:
		return nil, llm.ErrUnsupported
	}
}

func resultSummary(model string, reason types.StopReason, usage *types.TokenUsage) llm.Summary {
	out := summary(awsbedrock.TextResult{Model: model, StopReason: string(reason)})
	if usage != nil {
		out.Usage = &llm.Usage{InputTokens: int(aws.ToInt32(usage.InputTokens)), OutputTokens: int(aws.ToInt32(usage.OutputTokens)), TotalTokens: int(aws.ToInt32(usage.TotalTokens))}
	}
	return out
}

// CompleteTurn returns validated tool calls and text from Converse.
func (c *Client) CompleteTurn(ctx context.Context, in llm.TurnRequest) (llm.TurnResult, error) {
	if ctx == nil {
		return llm.TurnResult{}, &llm.ConfigError{Field: "context", Reason: "is required"}
	}
	input, err := c.turnInput(Turn, in)
	if err != nil {
		return llm.TurnResult{}, err
	}
	ctx, stop := context.WithTimeout(ctx, c.aws.RequestTimeout())
	defer stop()
	response, err := c.aws.Raw().Converse(ctx, &input)
	if err != nil {
		return llm.TurnResult{}, conversationError(core.OperationError("converse turn", c.aws.ModelID(), "", err))
	}
	out := llm.TurnResult{Summary: resultSummary(c.aws.ModelID(), response.StopReason, response.Usage)}
	message, ok := response.Output.(*types.ConverseOutputMemberMessage)
	if !ok || message.Value.Role != types.ConversationRoleAssistant {
		return out, llm.ErrInvalidResponse
	}
	var text strings.Builder
	for _, block := range message.Value.Content {
		switch block := block.(type) {
		case *types.ContentBlockMemberText:
			text.WriteString(block.Value)
		case *types.ContentBlockMemberToolUse:
			if len(out.Calls) == 64 || block.Value.Input == nil {
				out.Calls = nil
				return out, llm.ErrInvalidResponse
			}
			body, err := block.Value.Input.MarshalSmithyDocument()
			if err != nil {
				out.Calls = nil
				return out, llm.ErrInvalidResponse
			}
			out.Calls = append(out.Calls, llm.ToolCall{ID: aws.ToString(block.Value.ToolUseId), Name: aws.ToString(block.Value.Name), Arguments: body})
		}
	}
	out.Text = text.String()
	return finishTurn(in, out)
}

func finishTurn(in llm.TurnRequest, out llm.TurnResult) (llm.TurnResult, error) {
	switch out.FinishReason {
	case "length":
		out.Calls = nil
		return out, llm.ErrTruncated
	case "content_filter":
		out.Calls = nil
		return out, llm.ErrFiltered
	case "stop":
		if len(out.Calls) == 0 {
			return out, nil
		}
	case "tool_use":
		if len(out.Calls) > 0 && in.ValidateToolCalls(out.Calls) == nil {
			return out, nil
		}
	}
	out.Calls = nil
	return out, llm.ErrInvalidResponse
}

// StreamTurn delivers the text and tool deltas emitted by ConverseStream.
func (c *Client) StreamTurn(ctx context.Context, in llm.TurnRequest, yield func(llm.Fragment) error) (llm.TurnResult, error) {
	if ctx == nil || yield == nil {
		return llm.TurnResult{}, &llm.ConfigError{Field: "stream", Reason: "requires a context and callback"}
	}
	input, err := c.turnInput(StreamTurn, in)
	if err != nil {
		return llm.TurnResult{}, err
	}
	ctx, stop := context.WithTimeout(ctx, c.aws.RequestTimeout())
	defer stop()
	response, err := c.aws.Raw().ConverseStream(ctx, &sdk.ConverseStreamInput{ModelId: input.ModelId, Messages: input.Messages,
		System: input.System, InferenceConfig: input.InferenceConfig, ToolConfig: input.ToolConfig})
	if err != nil {
		return llm.TurnResult{}, conversationError(core.OperationError("converse turn", c.aws.ModelID(), "", err))
	}
	stream := response.GetStream()
	if stream == nil {
		return llm.TurnResult{}, llm.ErrInvalidResponse
	}
	defer func() { _ = stream.Close() }()
	return collectTurn(ctx, stream.Events(), stream.Err, c.aws.ModelID(), in, yield)
}

func collectTurn(ctx context.Context, events <-chan types.ConverseStreamOutput, streamErr func() error, model string, in llm.TurnRequest, yield func(llm.Fragment) error) (llm.TurnResult, error) {
	out := llm.TurnResult{Summary: llm.Summary{Model: model}}
	calls := make(map[int]llm.ToolCall)
	var indices []int
	var text strings.Builder
	var reason types.StopReason
	var usage *types.TokenUsage
	remaining := 1 << 20
	for {
		select {
		case <-ctx.Done():
			return out, ctx.Err()
		case event, ok := <-events:
			if !ok {
				if err := streamErr(); err != nil {
					return out, conversationError(err)
				}
				if err := ctx.Err(); err != nil {
					return out, err
				}
				if reason == "" {
					return out, errors.Join(llm.ErrInvalidResponse, io.ErrUnexpectedEOF)
				}
				out.Summary = resultSummary(model, reason, usage)
				out.Text = text.String()
				slices.Sort(indices)
				for _, i := range indices {
					out.Calls = append(out.Calls, calls[i])
				}
				return finishTurn(in, out)
			}
			var fragment llm.Fragment
			switch event := event.(type) {
			case *types.ConverseStreamOutputMemberContentBlockStart:
				if tool, ok := event.Value.Start.(*types.ContentBlockStartMemberToolUse); ok {
					idx := int(aws.ToInt32(event.Value.ContentBlockIndex))
					if _, duplicate := calls[idx]; duplicate || idx < 0 || len(calls) >= 64 {
						return out, llm.ErrInvalidResponse
					}
					call := llm.ToolCall{ID: aws.ToString(tool.Value.ToolUseId), Name: aws.ToString(tool.Value.Name)}
					calls[idx] = call
					indices = append(indices, idx)
					fragment = llm.Fragment{ToolIndex: &idx, ToolID: call.ID, ToolName: call.Name}
				}
			case *types.ConverseStreamOutputMemberContentBlockDelta:
				switch delta := event.Value.Delta.(type) {
				case *types.ContentBlockDeltaMemberText:
					fragment.Text = delta.Value
					text.WriteString(delta.Value)
				case *types.ContentBlockDeltaMemberToolUse:
					idx := int(aws.ToInt32(event.Value.ContentBlockIndex))
					call, found := calls[idx]
					if !found {
						return out, llm.ErrInvalidResponse
					}
					fragment = llm.Fragment{ToolIndex: &idx, Arguments: aws.ToString(delta.Value.Input)}
					call.Arguments = append(call.Arguments, fragment.Arguments...)
					if len(call.Arguments) > 64<<10 {
						return out, llm.ErrInvalidResponse
					}
					calls[idx] = call
				}
			case *types.ConverseStreamOutputMemberMessageStop:
				reason = event.Value.StopReason
			case *types.ConverseStreamOutputMemberMetadata:
				usage = event.Value.Usage
			}
			remaining -= len(fragment.Text) + len(fragment.Arguments)
			if remaining < 0 {
				return out, llm.ErrInvalidResponse
			}
			if fragment.Text != "" || fragment.ToolIndex != nil {
				if err := yield(fragment); err != nil {
					return out, err
				}
			}
		}
	}
}
