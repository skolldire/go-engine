package dynamodbstreams

import (
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodbstreams/types"
)

type order struct {
	ID       string `dynamodbav:"id"`
	Quantity int    `dynamodbav:"quantity"`
}

func TestDecodeChange(t *testing.T) {
	key := map[string]types.AttributeValue{"id": &types.AttributeValueMemberS{Value: "42"}}
	image := func(n string) map[string]types.AttributeValue {
		return map[string]types.AttributeValue{
			"id": key["id"], "quantity": &types.AttributeValueMemberN{Value: n},
		}
	}
	raw := types.Record{EventID: aws.String("evt"), EventName: types.OperationTypeModify, Dynamodb: &types.StreamRecord{
		Keys: key, OldImage: image("2"), NewImage: image("5"), SequenceNumber: aws.String("123"),
	}}
	got, err := decode[order]("shard", raw)
	if err != nil || got.Operation != Modify || got.Key.ID != "42" || got.Old == nil || got.New == nil || got.Old.Quantity != 2 || got.New.Quantity != 5 || got.Sequence != "123" {
		t.Fatalf("change: %+v, %v", got, err)
	}
	raw.Dynamodb.NewImage = image("invalid")
	if _, err := decode[order]("shard", raw); !errors.Is(err, ErrInvalidRecord) {
		t.Fatal(err)
	}
}

func FuzzDecode(f *testing.F) {
	f.Add("2")
	f.Add("invalid")
	f.Fuzz(func(t *testing.T, number string) {
		_, _ = decode[order]("shard", types.Record{EventID: aws.String("evt"), EventName: types.OperationTypeInsert, Dynamodb: &types.StreamRecord{
			Keys:     map[string]types.AttributeValue{"id": &types.AttributeValueMemberS{Value: "42"}},
			NewImage: map[string]types.AttributeValue{"quantity": &types.AttributeValueMemberN{Value: number}}, SequenceNumber: aws.String("123"),
		}})
	})
}
