package dynamodbstreams

import (
	"encoding/json"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
)

// DecodeEvent decodes one DynamoDB Streams record in the Lambda wire format.
// DynamoDB Lambda events do not include a shard identifier.
func DecodeEvent[T any](body []byte) (Change[T], error) {
	var wire struct {
		EventID   string
		EventName Operation
		DynamoDB  struct {
			SequenceNumber           string
			Keys, OldImage, NewImage json.RawMessage
		}
	}
	if err := json.Unmarshal(body, &wire); err != nil {
		return Change[T]{}, fmt.Errorf("%w: %w", ErrInvalidRecord, err)
	}
	out := Change[T]{ID: wire.EventID, Operation: wire.EventName, Sequence: wire.DynamoDB.SequenceNumber}
	if out.ID == "" || out.Sequence == "" || (out.Operation != Insert && out.Operation != Modify && out.Operation != Remove) {
		return Change[T]{}, ErrInvalidRecord
	}
	key, err := wireImage[T](wire.DynamoDB.Keys)
	if err != nil || key == nil {
		return Change[T]{}, fmt.Errorf("%w: invalid keys", ErrInvalidRecord)
	}
	out.Key = *key
	out.Old, err = wireImage[T](wire.DynamoDB.OldImage)
	if err != nil {
		return Change[T]{}, err
	}
	out.New, err = wireImage[T](wire.DynamoDB.NewImage)
	return out, err
}

func wireImage[T any](raw json.RawMessage) (*T, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	values, err := attributevalue.UnmarshalMapJSON(raw)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidRecord, err)
	}
	if len(values) == 0 {
		return nil, nil
	}
	out := new(T)
	if err := attributevalue.UnmarshalMap(values, out); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidRecord, err)
	}
	return out, nil
}
