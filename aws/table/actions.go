package table

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/skolldire/go-engine/aws/core"
)

// ErrTransactionLimit indicates a DynamoDB transaction or item size limit.
var ErrTransactionLimit = errors.New("DynamoDB transaction limit exceeded")

// Action targets a key in the selected table. Set exactly one of Put,
// Update or Delete. Add can accompany Update, or be used on its own.
type Action struct {
	Key         Key
	Put, Update map[string]any
	Add         map[string]int64
	Delete      bool
	Condition   Condition
}

// TransactionError identifies condition failures by zero-based action index.
type TransactionError struct {
	FailedActions []int
	cause         error
}

func (e *TransactionError) Error() string {
	return fmt.Sprintf("DynamoDB conditions failed at actions %v", e.FailedActions)
}

// Is matches ErrConditionFailed.
func (e *TransactionError) Is(target error) bool { return target == ErrConditionFailed }

// Unwrap returns the underlying service error.
func (e *TransactionError) Unwrap() error { return e.cause }

// Transact atomically applies mixed actions to the selected table.
func (c *Client[T]) Transact(ctx context.Context, token string, actions ...Action) error {
	if len(actions) > 100 {
		return ErrTransactionLimit
	}
	if len(actions) == 0 || len(token) > 36 {
		return &ConfigError{Field: "Transaction", Reason: "requires actions and a token of at most 36 bytes"}
	}
	seen := make(map[string]bool, len(actions))
	input := &dynamodb.TransactWriteItemsInput{TransactItems: make([]types.TransactWriteItem, 0, len(actions))}
	if token != "" {
		input.ClientRequestToken = aws.String(token)
	}
	total := 0
	for _, entry := range actions {
		key, err := c.key(entry.Key)
		if err != nil {
			return err
		}
		encoded, err := attributevalue.MarshalMapJSON(key)
		if err != nil {
			return err
		}
		if seen[string(encoded)] {
			return &ConfigError{Field: "Transaction", Reason: "multiple actions target the same key"}
		}
		seen[string(encoded)] = true
		item, values, err := c.action(entry, key)
		if err != nil {
			return err
		}
		n := actionItemSize(values)
		if n > 400<<10 {
			return ErrTransactionLimit
		}
		total += n
		if total > 4<<20 {
			return ErrTransactionLimit
		}
		if err := applyCondition(&item, entry.Condition); err != nil {
			return err
		}
		input.TransactItems = append(input.TransactItems, item)
	}
	_, err := core.Call(ctx, c.session, c.wrap, "write transaction", c.name, func(ctx context.Context) (*dynamodb.TransactWriteItemsOutput, error) {
		return c.native.TransactWriteItems(ctx, input)
	})
	return classifyCondition(err)
}

func (c *Client[T]) action(entry Action, key map[string]types.AttributeValue) (types.TransactWriteItem, map[string]types.AttributeValue, error) {
	var item types.TransactWriteItem
	bad := &ConfigError{Field: "Action", Reason: "requires one operation and non-key attributes"}
	update := len(entry.Update)+len(entry.Add) > 0
	if (entry.Put != nil && (entry.Delete || update)) || (entry.Delete && update) || (entry.Put == nil && !entry.Delete && !update) {
		return item, nil, bad
	}
	name := aws.String(c.name)
	switch {
	case entry.Delete:
		item.Delete = &types.Delete{TableName: name, Key: key}
		return item, key, nil
	case entry.Put != nil:
		values, err := attributevalue.MarshalMap(entry.Put)
		if err != nil {
			return item, nil, err
		}
		for attr := range key {
			if _, exists := values[attr]; exists {
				return item, nil, bad
			}
		}
		maps.Copy(values, key)
		item.Put = &types.Put{TableName: name, Item: values}
		return item, values, nil
	default:
		names := make(map[string]string)
		values := make(map[string]types.AttributeValue)
		set, add := []string{}, []string{}
		for _, attr := range slices.Sorted(maps.Keys(entry.Update)) {
			if attr == "" || attr == c.pk || attr == c.sk {
				return item, nil, bad
			}
			v, err := attributevalue.Marshal(entry.Update[attr])
			if err != nil {
				return item, nil, err
			}
			i := fmt.Sprint(len(names))
			names["#a"+i], values[":v"+i] = attr, v
			set = append(set, "#a"+i+" = :v"+i)
		}
		for _, attr := range slices.Sorted(maps.Keys(entry.Add)) {
			if _, exists := entry.Update[attr]; exists || attr == "" || attr == c.pk || attr == c.sk {
				return item, nil, bad
			}
			i := fmt.Sprint(len(names))
			names["#a"+i] = attr
			values[":v"+i] = &types.AttributeValueMemberN{Value: fmt.Sprint(entry.Add[attr])}
			add = append(add, "#a"+i+" :v"+i)
		}
		var clauses []string
		if len(set) > 0 {
			clauses = append(clauses, "SET "+strings.Join(set, ", "))
		}
		if len(add) > 0 {
			clauses = append(clauses, "ADD "+strings.Join(add, ", "))
		}
		item.Update = &types.Update{TableName: name, Key: key, UpdateExpression: aws.String(strings.Join(clauses, " ")), ExpressionAttributeNames: names, ExpressionAttributeValues: values}
		size := maps.Clone(key)
		for placeholder, attribute := range names {
			size[attribute] = values[":v"+strings.TrimPrefix(placeholder, "#a")]
		}
		return item, size, nil
	}
}

// Sizes use DynamoDB attribute bytes rather than the JSON wire encoding.
func actionItemSize(attrs map[string]types.AttributeValue) int {
	size := 0
	for name, value := range attrs {
		size += len(name) + attributeSize(value)
	}
	return size
}

func attributeSize(value types.AttributeValue) int {
	switch v := value.(type) {
	case *types.AttributeValueMemberS:
		return len(v.Value)
	case *types.AttributeValueMemberB:
		return len(v.Value)
	case *types.AttributeValueMemberN:
		// Count significant decimal digits. Round up the storage estimate.
		number, _, _ := strings.Cut(v.Value, "e")
		number, _, _ = strings.Cut(number, "E")
		number = strings.Trim(strings.ReplaceAll(strings.TrimPrefix(number, "-"), ".", ""), "0")
		return (len(number)+1)/2 + 2
	case *types.AttributeValueMemberBOOL, *types.AttributeValueMemberNULL:
		return 1
	case *types.AttributeValueMemberM:
		return 3 + len(v.Value) + actionItemSize(v.Value)
	case *types.AttributeValueMemberL:
		size := 3 + len(v.Value)
		for _, item := range v.Value {
			size += attributeSize(item)
		}
		return size
	case *types.AttributeValueMemberSS:
		size := 0
		for _, item := range v.Value {
			size += len(item)
		}
		return size
	case *types.AttributeValueMemberBS:
		size := 0
		for _, item := range v.Value {
			size += len(item)
		}
		return size
	case *types.AttributeValueMemberNS:
		size := 0
		for _, item := range v.Value {
			size += attributeSize(&types.AttributeValueMemberN{Value: item})
		}
		return size
	default:
		return 0
	}
}
