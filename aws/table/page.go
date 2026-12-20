package table

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"reflect"
	"regexp"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/skolldire/go-engine/aws/core"
)

var indexNamePattern = regexp.MustCompile(`^[a-zA-Z0-9_.-]{3,255}$`)

// Index identifies a secondary index and its DynamoDB key attribute names.
type Index struct{ Name, PartitionKey, SortKey string }

// PageOptions selects one query page and an optional secondary index.
type PageOptions struct {
	QueryOptions
	Index  *Index
	Cursor string
}

// Page contains one query response and its opaque continuation cursor.
type Page[T any] struct {
	Items []T
	Next  string
}

type pageCursor struct {
	Scope [32]byte        `json:"scope"`
	Key   json.RawMessage `json:"key"`
}

// QueryPage reads one page. Cursors are bound to the table, index, key and ordering.
// Treat cursors as untrusted input and enforce authorization on the query itself.
func (c *Client[T]) QueryPage(ctx context.Context, pk any, opts PageOptions) (Page[T], error) {
	return c.queryPage(ctx, pk, opts, nil)
}

// QueryPageWithSort reads a page with an explicit condition on the selected sort key.
func (c *Client[T]) QueryPageWithSort(ctx context.Context, pk any, opts PageOptions, sort SortCondition) (Page[T], error) {
	return c.queryPage(ctx, pk, opts, &sort)
}

func (c *Client[T]) queryPage(ctx context.Context, pk any, opts PageOptions, sort *SortCondition) (Page[T], error) {
	in, err := c.queryInput(pk, opts.QueryOptions, opts.Index)
	if err != nil {
		return Page[T]{}, err
	}
	if sort != nil {
		name := c.sk
		if opts.Index != nil {
			name = opts.Index.SortKey
		}
		if opts.SortPrefix != "" {
			return Page[T]{}, &ConfigError{Field: "SortCondition", Reason: "cannot combine with SortPrefix"}
		}
		if err := addSort(&in, name, *sort); err != nil {
			return Page[T]{}, err
		}
	}

	key, err := attributevalue.MarshalMapJSON(in.ExpressionAttributeValues)
	if err != nil {
		return Page[T]{}, err
	}
	var scopeKey map[string]json.RawMessage
	if err := json.Unmarshal(key, &scopeKey); err != nil {
		return Page[T]{}, err
	}
	scopeData, err := json.Marshal(struct {
		Table, Region string
		Index         *Index
		Options       QueryOptions
		Key           map[string]json.RawMessage
	}{c.name, c.session.Region(), opts.Index, opts.QueryOptions, scopeKey})
	if err != nil {
		return Page[T]{}, err
	}
	if sort != nil {
		scopeData = append(scopeData, sort.Operator...)
	}
	scope := sha256.Sum256(scopeData)
	if opts.Cursor != "" {
		bad := &ConfigError{Field: "Cursor", Reason: "invalid cursor or incompatible query"}
		if len(opts.Cursor) > 32<<10 {
			return Page[T]{}, bad
		}
		blob, err := base64.RawURLEncoding.DecodeString(opts.Cursor)
		var cursor pageCursor
		if err != nil || json.Unmarshal(blob, &cursor) != nil || cursor.Scope != scope {
			return Page[T]{}, bad
		}
		in.ExclusiveStartKey, err = attributevalue.UnmarshalMapJSON(cursor.Key)
		if err != nil || len(in.ExclusiveStartKey) == 0 {
			return Page[T]{}, bad
		}
	}
	out, err := c.query(ctx, in)
	if err != nil {
		return Page[T]{}, err
	}
	result := Page[T]{Items: make([]T, 0, len(out.Items))}
	for _, item := range out.Items {
		var value T
		if err := attributevalue.UnmarshalMap(item, &value); err != nil {
			return Page[T]{}, err
		}
		result.Items = append(result.Items, value)
	}
	if len(out.LastEvaluatedKey) > 0 {
		key, err := attributevalue.MarshalMapJSON(out.LastEvaluatedKey)
		if err != nil {
			return Page[T]{}, err
		}
		data, err := json.Marshal(pageCursor{Scope: scope, Key: key})
		if err != nil {
			return Page[T]{}, err
		}
		result.Next = base64.RawURLEncoding.EncodeToString(data)
	}
	return result, nil
}

func (c *Client[T]) queryInput(pk any, opts QueryOptions, index *Index) (dynamodb.QueryInput, error) {
	value, err := keyValue(pk)
	if err != nil {
		return dynamodb.QueryInput{}, err
	}
	pkName, skName := c.pk, c.sk
	var indexName *string
	if index != nil {
		if !indexNamePattern.MatchString(index.Name) || index.PartitionKey == "" || index.PartitionKey == index.SortKey {
			return dynamodb.QueryInput{}, &ConfigError{Field: "Index", Reason: "requires an index name and distinct key attributes"}
		}
		indexName = aws.String(index.Name)
		pkName, skName = index.PartitionKey, index.SortKey
	}
	if opts.PageSize < 0 || opts.PageSize > 1000 || opts.SortPrefix != "" && skName == "" {
		return dynamodb.QueryInput{}, &ConfigError{Field: "QueryOptions", Reason: "invalid page size or sort prefix"}
	}
	expression := "#pk = :pk"
	names := map[string]string{"#pk": pkName}
	values := map[string]types.AttributeValue{":pk": value}
	if opts.SortPrefix != "" {
		expression += " AND begins_with(#sk, :sk)"
		names["#sk"] = skName
		values[":sk"] = &types.AttributeValueMemberS{Value: opts.SortPrefix}
	}
	in := dynamodb.QueryInput{TableName: aws.String(c.name), IndexName: indexName, KeyConditionExpression: aws.String(expression),
		ExpressionAttributeNames: names, ExpressionAttributeValues: values, ScanIndexForward: aws.Bool(!opts.Descending)}
	if opts.PageSize > 0 {
		in.Limit = aws.Int32(int32(opts.PageSize))
	}
	return in, nil
}

func (c *Client[T]) query(ctx context.Context, in dynamodb.QueryInput) (*dynamodb.QueryOutput, error) {
	out, err := core.CallRead(ctx, c.session, c.wrap, "query table", c.name, func(ctx context.Context) (*dynamodb.QueryOutput, error) {
		return c.native.Query(ctx, &in)
	})
	// A partition key uniquely identifies a row only on a base table
	// without a sort key. A limit of one can still produce a continuation.
	if err == nil && c.sk == "" && in.IndexName == nil && len(out.Items) == 1 {
		out.LastEvaluatedKey = nil
	}
	return out, err
}

func addSort(in *dynamodb.QueryInput, name string, sort SortCondition) error {
	bad := &ConfigError{Field: "SortCondition", Reason: "invalid operator, operand or sort key"}
	if name == "" || (sort.Operator == SortBetween) != (sort.End != nil) {
		return bad
	}
	value, err := keyValue(sort.Value)
	if err != nil {
		return bad
	}
	var condition string
	switch sort.Operator {
	case SortEqual, SortLess, SortLessOrEqual, SortGreater, SortGreaterOrEqual:
		condition = "#sk " + sort.Operator + " :sk"
	case SortBeginsWith:
		switch value.(type) {
		case *types.AttributeValueMemberS, *types.AttributeValueMemberB:
		default:
			return bad
		}
		condition = "begins_with(#sk, :sk)"
	case SortBetween:
		end, err := keyValue(sort.End)
		if err != nil || reflect.TypeOf(end) != reflect.TypeOf(value) {
			return bad
		}
		in.ExpressionAttributeValues[":end"] = end
		condition = "#sk BETWEEN :sk AND :end"
	default:
		return bad
	}
	in.ExpressionAttributeNames["#sk"] = name
	in.ExpressionAttributeValues[":sk"] = value
	in.KeyConditionExpression = aws.String(aws.ToString(in.KeyConditionExpression) + " AND " + condition)
	return nil
}
