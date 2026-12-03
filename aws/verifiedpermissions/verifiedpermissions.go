// Package verifiedpermissions evaluates Cedar authorization policies in an AWS policy store.
package verifiedpermissions

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/aws/aws-sdk-go-v2/aws"
	sdk "github.com/aws/aws-sdk-go-v2/service/verifiedpermissions"
	"github.com/aws/aws-sdk-go-v2/service/verifiedpermissions/types"
	"github.com/skolldire/go-engine/aws/core"
)

// ErrEvaluation reports an incomplete or failed policy evaluation. Treat it as denied.
var ErrEvaluation = errors.New("verified permissions policy evaluation failed")

// Config selects an existing policy store.
type Config struct {
	PolicyStoreID string `mapstructure:"policy_store_id"`
}

// ConfigError describes invalid settings or request input.
type ConfigError = core.ConfigError

// DefaultConfig leaves the policy store for the caller to select.
func DefaultConfig() Config { return Config{} }

var storeID = regexp.MustCompile(`^(?:policy-store-alias/)?[A-Za-z0-9_-]+$`)
var entityType = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*(?:::[A-Za-z_][A-Za-z0-9_]*)*$`)

// Validate checks the policy store ID.
func (c Config) Validate() error {
	if len(c.PolicyStoreID) > 200 || !storeID.MatchString(c.PolicyStoreID) {
		return &ConfigError{Field: "policy_store_id", Reason: "must be a policy store ID or a policy-store-alias/ name"}
	}
	return nil
}

// Dependencies supplies optional middleware for authorization requests.
type Dependencies struct{ Wrap core.Middleware }

// Client evaluates authorization against one existing policy store.
type Client struct {
	session *core.Session
	native  *sdk.Client
	store   string
	deps    Dependencies
}

// New configures the client without contacting AWS.
func New(session *core.Session, cfg Config, deps Dependencies) (*Client, error) {
	if session == nil {
		return nil, &ConfigError{Field: "session", Reason: "is required"}
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &Client{session: session, native: sdk.NewFromConfig(session.Raw()), store: cfg.PolicyStoreID, deps: deps}, nil
}

// Raw exposes the SDK client for administrative operations.
func (c *Client) Raw() *sdk.Client { return c.native }

// Decision is the result of policy evaluation.
type Decision string

const (
	// Allow permits the requested action.
	Allow Decision = "ALLOW"
	// Deny rejects the requested action.
	Deny Decision = "DENY"
)

// EntityID identifies a Cedar entity or action.
type EntityID struct{ Type, ID string }

const maxEntityID = 612
const maxActionID = 512

func (id EntityID) valid(maxID int) bool {
	return len(id.Type) <= 200 && entityType.MatchString(id.Type) && id.ID != "" &&
		utf8.ValidString(id.ID) && utf8.RuneCountInString(id.ID) <= maxID
}

func (id EntityID) native() types.EntityIdentifier {
	return types.EntityIdentifier{EntityType: aws.String(id.Type), EntityId: aws.String(id.ID)}
}

// Entity supplies trusted string attributes and parent links used by Cedar policies.
type Entity struct {
	ID         EntityID
	Attributes map[string]string
	Parents    []EntityID
}

// Request is a typed application authorization check with optional entities and string context.
type Request struct {
	Principal, Action, Resource EntityID
	Entities                    []Entity
	Context                     map[string]string
}

// IsAuthorized evaluates the request. Errors always return Deny; a Cedar DENY is a successful result.
func (c *Client) IsAuthorized(ctx context.Context, req Request) (Decision, error) {
	if !req.Principal.valid(maxEntityID) || !req.Resource.valid(maxEntityID) || !req.Action.valid(maxActionID) ||
		(req.Action.Type != "Action" && !strings.HasSuffix(req.Action.Type, "::Action")) {
		return Deny, &ConfigError{Field: "request", Reason: "principal, action and resource require a Cedar type and ID"}
	}
	principal, resource := req.Principal.native(), req.Resource.native()
	input := &sdk.IsAuthorizedInput{
		PolicyStoreId: aws.String(c.store),
		Principal:     &principal,
		Resource:      &resource,
		Action:        &types.ActionIdentifier{ActionType: aws.String(req.Action.Type), ActionId: aws.String(req.Action.ID)},
	}
	if len(req.Entities) > 0 {
		entities, err := nativeEntities(req.Entities)
		if err != nil {
			return Deny, err
		}
		input.Entities = &types.EntitiesDefinitionMemberEntityList{Value: entities}
	}
	if len(req.Context) > 0 {
		input.Context = &types.ContextDefinitionMemberContextMap{Value: stringAttributes(req.Context)}
	}
	result, err := core.Call(ctx, c.session, c.deps.Wrap, "authorize", c.store, func(ctx context.Context) (*sdk.IsAuthorizedOutput, error) {
		return c.native.IsAuthorized(ctx, input)
	})
	if err != nil {
		return Deny, err
	}
	if result == nil || len(result.Errors) != 0 {
		return Deny, ErrEvaluation
	}
	switch result.Decision {
	case types.DecisionAllow:
		return Allow, nil
	case types.DecisionDeny:
		return Deny, nil
	default:
		return Deny, ErrEvaluation
	}
}

func nativeEntities(entities []Entity) ([]types.EntityItem, error) {
	items := make([]types.EntityItem, 0, len(entities))
	seen := make(map[EntityID]struct{}, len(entities))
	for _, entity := range entities {
		if !entity.ID.valid(maxEntityID) {
			return nil, &ConfigError{Field: "entities", Reason: "each entity requires a Cedar type and ID"}
		}
		if _, ok := seen[entity.ID]; ok {
			return nil, &ConfigError{Field: "entities", Reason: "entity IDs must be unique"}
		}
		seen[entity.ID] = struct{}{}
		id := entity.ID.native()
		item := types.EntityItem{Identifier: &id, Attributes: stringAttributes(entity.Attributes)}
		for _, parent := range entity.Parents {
			if !parent.valid(maxEntityID) {
				return nil, &ConfigError{Field: "parents", Reason: "each parent requires a Cedar type and ID"}
			}
			item.Parents = append(item.Parents, parent.native())
		}
		items = append(items, item)
	}
	return items, nil
}

func stringAttributes(values map[string]string) map[string]types.AttributeValue {
	if len(values) == 0 {
		return nil
	}
	attributes := make(map[string]types.AttributeValue, len(values))
	for key, value := range values {
		attributes[key] = &types.AttributeValueMemberString{Value: value}
	}
	return attributes
}
