package bedrock

import (
	"errors"
	"fmt"
	"slices"
	"time"

	native "github.com/skolldire/go-engine/aws/bedrock"
	"github.com/skolldire/go-engine/llm"
)

// Operation selects a codec implemented by this adapter.
type Operation string

// Supported operations use distinct protocol and feature checks.
const (
	Chat       Operation = "chat"
	Stream     Operation = "stream"
	Structured Operation = "structured"
	Turn       Operation = "turn"
	StreamTurn Operation = "stream_turn"
	Embed      Operation = "embed"
)

// Evidence is a time-bounded assertion about one Bedrock model or profile.
// ModelID is the exact request identifier, including the profile when used.
// Features lists the complete confirmed set for this assertion.
type Evidence struct {
	ModelID   string    `json:"model_id"`
	Region    string    `json:"region"`
	Operation Operation `json:"operation"`
	Protocol  string    `json:"protocol"`
	Source    string    `json:"source"`
	Version   string    `json:"version"`
	Observed  time.Time `json:"observed"`
	Expires   time.Time `json:"expires"`
	Supported *bool     `json:"supported"`
	MaxTokens int32     `json:"max_tokens"`
	Features  []string  `json:"features"`
}

// Requirements belongs to the application. Each operation must be opted in.
// Features may include temperature, system, history, tools, native-json,
// forced-tool, or an exact media MIME type.
type Requirements map[Operation][]string

// ErrUnknownCapability indicates absent, stale or contradictory evidence.
var ErrUnknownCapability = errors.New("bedrock: insufficient capability evidence")

type validation struct {
	plans map[Operation]Evidence
	now   func() time.Time
}

// NewValidated checks a snapshot without network calls. Supply time.Now in
// production. Refresh by constructing a new client, never by mutating facts.
func NewValidated(client *native.Client, required Requirements, facts []Evidence, now func() time.Time) (*Client, error) {
	c, err := New(client)
	if err != nil {
		return nil, err
	}
	if len(required) == 0 || now == nil {
		return nil, &llm.ConfigError{Field: "requirements", Reason: "operations and clock required"}
	}
	v := &validation{make(map[Operation]Evidence), now}
	c.validation = v
	at := now()
	for op, features := range required {
		plan, err := resolve(client, op, facts, at)
		if err != nil {
			return nil, fmt.Errorf("bedrock %s: %w", op, err)
		}
		v.plans[op] = plan
		if err = c.check(op, 0, features...); err != nil {
			return nil, err
		}
		if op == Structured {
			c.nativeSchema = slices.Contains(plan.Features, "native-json") && !slices.Contains(features, "forced-tool")
			if !c.nativeSchema && (!slices.Contains(plan.Features, "forced-tool") || slices.Contains(features, "native-json")) {
				return nil, fmt.Errorf("structured strategy: %w", llm.ErrUnsupported)
			}
		}
	}
	return c, nil
}

func resolve(client *native.Client, op Operation, facts []Evidence, now time.Time) (Evidence, error) {
	protocol := "Converse"
	switch op {
	case Chat, Turn, Structured:
	case Stream, StreamTurn:
		protocol = "ConverseStream"
	case Embed:
		if client.ModelID() != native.TitanTextEmbeddingsV2 {
			return Evidence{}, llm.ErrUnsupported
		}
		protocol = "InvokeModel"
	default:
		return Evidence{}, llm.ErrUnsupported
	}
	var plan Evidence
	region := client.Raw().Options().Region
	if region == "" {
		return Evidence{}, ErrUnknownCapability
	}
	for _, f := range facts {
		if f.ModelID != client.ModelID() || f.Region != region || f.Operation != op || f.Protocol != protocol {
			continue
		}
		if f.Source == "" || f.Version == "" || f.Observed.IsZero() || f.Observed.After(now) || !now.Before(f.Expires) || f.Supported == nil {
			continue
		}
		f.Features = slices.Clone(f.Features)
		slices.Sort(f.Features)
		if plan.Supported != nil {
			if *plan.Supported != *f.Supported || plan.MaxTokens != f.MaxTokens || !slices.Equal(plan.Features, f.Features) {
				return Evidence{}, ErrUnknownCapability
			}
			if plan.Expires.Before(f.Expires) {
				continue
			}
		}
		plan = f
	}
	if plan.Supported == nil {
		return Evidence{}, ErrUnknownCapability
	}
	if !*plan.Supported {
		return Evidence{}, llm.ErrUnsupported
	}
	if op != Embed && plan.MaxTokens <= 0 {
		return Evidence{}, ErrUnknownCapability
	}
	return plan, nil
}

func (c *Client) check(op Operation, tokens int32, features ...string) error {
	if c.validation == nil {
		return nil
	}
	plan, ok := c.validation.plans[op]
	if !ok {
		return fmt.Errorf("%s: %w", op, llm.ErrUnsupported)
	}
	now := c.validation.now()
	if now.Before(plan.Observed) || !now.Before(plan.Expires) {
		return fmt.Errorf("%s: %w", op, ErrUnknownCapability)
	}
	if tokens == 0 {
		tokens = c.aws.MaxTokens()
	}
	if op != Embed && tokens > plan.MaxTokens {
		return fmt.Errorf("%s max_tokens: %w", op, llm.ErrUnsupported)
	}
	for _, feature := range features {
		switch feature {
		case "temperature", "system", "history":
			if op == Embed || (feature == "history" && op == Structured) {
				return llm.ErrUnsupported
			}
		case "tools", "image/jpeg", "image/png", "image/gif", "image/webp", "application/pdf":
			if op != Turn && op != StreamTurn {
				return llm.ErrUnsupported
			}
		case "forced-tool", "native-json":
			if op != Structured {
				return llm.ErrUnsupported
			}
		default:
			return fmt.Errorf("%s feature: %w", op, llm.ErrUnsupported)
		}
		if !slices.Contains(plan.Features, feature) {
			return fmt.Errorf("%s %s: %w", op, feature, llm.ErrUnsupported)
		}
	}
	return nil
}

func (c *Client) checkChat(op Operation, in llm.ChatRequest) error {
	if c.validation == nil {
		return nil
	}
	var features []string
	if in.Temperature != nil {
		features = append(features, "temperature")
	}
	for _, msg := range in.Messages {
		switch msg.Role {
		case llm.RoleSystem:
			features = append(features, "system")
		case llm.RoleAssistant:
			features = append(features, "history")
		}
	}
	return c.check(op, in.MaxTokens, features...)
}

func (c *Client) checkGeneration(op Operation, o llm.GenerationOptions, features ...string) error {
	if c.validation == nil {
		return nil
	}
	var tokens int32
	if o.MaxTokens != nil {
		tokens = *o.MaxTokens
		if tokens == 0 {
			return fmt.Errorf("%s max_tokens: %w", op, llm.ErrUnsupported)
		}
	}
	if o.Temperature != nil {
		features = append(features, "temperature")
	}
	return c.check(op, tokens, features...)
}

func (c *Client) checkTurn(op Operation, in llm.TurnRequest) error {
	if c.validation == nil {
		return nil
	}
	var features []string
	if len(in.Tools) > 0 {
		features = append(features, "tools")
	}
	for _, turn := range in.Turns {
		if turn.Role == llm.RoleSystem {
			features = append(features, "system")
		}
		if turn.Role == llm.RoleAssistant {
			features = append(features, "history")
		}
		if len(turn.Calls) > 0 || turn.Role == llm.RoleTool {
			features = append(features, "tools")
		}
		for _, p := range turn.Parts {
			if p.MIME != "" {
				features = append(features, p.MIME)
			}
		}
	}
	return c.checkGeneration(op, in.Options, features...)
}
