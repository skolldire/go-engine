package table

import (
	"context"
	"errors"
	"maps"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// ErrConditionFailed indicates that a transaction precondition was false.
var ErrConditionFailed = errors.New("DynamoDB condition failed")

// Condition checks equality or absence of one top-level attribute. The zero value has no condition.
type Condition struct {
	Attribute string
	Equals    any
	Absent    bool
}

// ConditionalWrite attaches a precondition to a transaction Put or Delete.
type ConditionalWrite[T any] struct {
	Write[T]
	Condition Condition
}

// TransactionConditional atomically applies the writes and checks their conditions.
// An optional client token makes retries of an identical transaction idempotent.
func (c *Client[T]) TransactionConditional(ctx context.Context, token string, entries ...ConditionalWrite[T]) error {
	if len(token) > 36 || len(entries) > 100 {
		return &ConfigError{Field: "Transaction", Reason: "requires at most 100 writes and a client token up to 36 bytes"}
	}
	writes := make([]Write[T], len(entries))
	conditions := make([]Condition, len(entries))
	for i, entry := range entries {
		writes[i], conditions[i] = entry.Write, entry.Condition
	}
	return c.transaction(ctx, writes, conditions, token)
}

func applyCondition(action *types.TransactWriteItem, c Condition) error {
	if c.Attribute == "" {
		if c.Absent || c.Equals != nil {
			return &ConfigError{Field: "Condition", Reason: "requires an attribute name"}
		}
		return nil
	}
	names := map[string]string{"#attribute": c.Attribute}
	var values map[string]types.AttributeValue
	expression := "attribute_not_exists(#attribute)"
	if !c.Absent {
		av, err := attributevalue.Marshal(c.Equals)
		if err != nil {
			return &ConfigError{Field: "Condition", Reason: "invalid expected value"}
		}
		values = map[string]types.AttributeValue{":value": av}
		expression = "#attribute = :value"
	} else if c.Equals != nil {
		return &ConfigError{Field: "Condition", Reason: "absence and equality are mutually exclusive"}
	}
	if action.Put != nil {
		action.Put.ConditionExpression, action.Put.ExpressionAttributeNames, action.Put.ExpressionAttributeValues = aws.String(expression), names, values
	} else if action.Update != nil {
		action.Update.ConditionExpression = aws.String(expression)
		maps.Copy(action.Update.ExpressionAttributeNames, names)
		maps.Copy(action.Update.ExpressionAttributeValues, values)
	} else {
		action.Delete.ConditionExpression, action.Delete.ExpressionAttributeNames, action.Delete.ExpressionAttributeValues = aws.String(expression), names, values
	}
	return nil
}

func classifyCondition(err error) error {
	var canceled *types.TransactionCanceledException
	if errors.As(err, &canceled) {
		var failures []int
		for i, reason := range canceled.CancellationReasons {
			switch aws.ToString(reason.Code) {
			case "ConditionalCheckFailed":
				failures = append(failures, i)
			case "ItemCollectionSizeLimitExceeded":
				return errors.Join(ErrTransactionLimit, err)
			case "ValidationError":
				if strings.Contains(strings.ToLower(aws.ToString(reason.Message)), "size") {
					return errors.Join(ErrTransactionLimit, err)
				}
			}
		}
		if len(failures) > 0 {
			return &TransactionError{FailedActions: failures, cause: err}
		}
	}
	return err
}
