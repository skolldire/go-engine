// Package table stores typed Go items in a named DynamoDB table.
package table

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/skolldire/go-engine/aws/core"
)

// Config selects a DynamoDB table by name.
type Config struct {
	Name string `json:"name" mapstructure:"name"`
}

// ConfigError describes rejected configuration or request parameters.
type ConfigError = core.ConfigError

// DefaultConfig leaves the required name for the caller.
func DefaultConfig() Config { return Config{} }

// Validate checks the table name.
func (c Config) Validate() error {
	if len(c.Name) < 3 || len(c.Name) > 255 || strings.ContainsFunc(c.Name, func(r rune) bool {
		return (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') && r != '_' && r != '-' && r != '.'
	}) {
		return &ConfigError{Field: "Name", Reason: "must be a DynamoDB table name"}
	}
	return nil
}

// Key stores the partition key and the optional sort key as Go scalars.
type Key struct{ PK, SK any }

// QueryOptions controls ordering, page size and the optional text sort-key prefix.
type QueryOptions struct {
	Descending bool
	PageSize   int
	SortPrefix string
}

// Write is one Put or Delete in a table transaction. Exactly one field is required.
type Write[T any] struct {
	Put    *T
	Delete *Key
}

// Table is the neutral typed table port.
type Table[T any] interface {
	Get(context.Context, Key) (T, error)
	Put(context.Context, T) error
	Delete(context.Context, Key) error
	Update(context.Context, Key, map[string]any) error
	Query(context.Context, any, QueryOptions) iter.Seq2[T, error]
	Transaction(context.Context, ...Write[T]) error
}

// Dependencies supplies optional operation middleware.
type Dependencies struct{ Wrap core.Middleware }

// Client implements Table using DynamoDB.
type Client[T any] struct {
	session      *core.Session
	native       *dynamodb.Client
	wrap         core.Middleware
	name, pk, sk string
}

// New reads the partition and sort key mappings from T.
func New[T any](session *core.Session, cfg Config, deps Dependencies) (*Client[T], error) {
	if session == nil || session.Timeout() <= 0 {
		return nil, &ConfigError{Field: "Session", Reason: "a loaded session is required"}
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	pk, sk, err := keyNames[T]()
	if err != nil {
		return nil, err
	}
	return &Client[T]{session, dynamodb.NewFromConfig(session.Raw()), deps.Wrap, cfg.Name, pk, sk}, nil
}

// Raw returns the native client.
func (c *Client[T]) Raw() *dynamodb.Client { return c.native }

func keyNames[T any]() (pk, sk string, err error) {
	t := reflect.TypeFor[T]()
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return "", "", &ConfigError{Field: "Item", Reason: "must be a struct or pointer to a struct"}
	}
	for i := range t.NumField() {
		f := t.Field(i)
		key := f.Tag.Get("dynamo")
		if key != "pk" && key != "sk" {
			continue
		}
		name, _, _ := strings.Cut(f.Tag.Get("dynamodbav"), ",")
		if name == "" {
			name = f.Name
		}
		if !f.IsExported() || name == "-" || key == "pk" && pk != "" || key == "sk" && sk != "" {
			return "", "", &ConfigError{Field: "Item", Reason: "key tags must identify distinct exported attributes"}
		}
		if key == "pk" {
			pk = name
		} else {
			sk = name
		}
	}
	if pk == "" || pk == sk {
		return "", "", &ConfigError{Field: "Item", Reason: "requires one partition key and at most one distinct sort key"}
	}
	return pk, sk, nil
}

func keyValue(value any) (types.AttributeValue, error) {
	native, err := attributevalue.Marshal(value)
	if err != nil {
		return nil, errors.Join(core.ErrInvalidInput, err)
	}
	switch v := native.(type) {
	case *types.AttributeValueMemberS:
		if v.Value != "" {
			return v, nil
		}
	case *types.AttributeValueMemberB:
		if len(v.Value) > 0 {
			return v, nil
		}
	case *types.AttributeValueMemberN:
		return v, nil
	}
	return nil, &ConfigError{Field: "Key", Reason: "must be a nonempty string, bytes, or number"}
}

func (c *Client[T]) key(key Key) (map[string]types.AttributeValue, error) {
	pk, err := keyValue(key.PK)
	if err != nil {
		return nil, err
	}
	out := map[string]types.AttributeValue{c.pk: pk}
	if c.sk != "" {
		sk, err := keyValue(key.SK)
		if err != nil {
			return nil, err
		}
		out[c.sk] = sk
	} else if key.SK != nil {
		return nil, &ConfigError{Field: "SK", Reason: "table has no sort key"}
	}
	return out, nil
}

func (c *Client[T]) item(item T) (map[string]types.AttributeValue, int, error) {
	data, err := attributevalue.MarshalMap(item)
	if err != nil {
		return nil, 0, errors.Join(core.ErrInvalidInput, err)
	}
	for _, attribute := range []string{c.pk, c.sk} {
		if attribute == "" {
			continue
		}
		switch v := data[attribute].(type) {
		case *types.AttributeValueMemberS:
			if v.Value != "" {
				continue
			}
		case *types.AttributeValueMemberB:
			if len(v.Value) > 0 {
				continue
			}
		case *types.AttributeValueMemberN:
			continue
		}
		return nil, 0, &ConfigError{Field: "Item", Reason: "missing or invalid key attribute"}
	}
	size, err := itemSize(data)
	return data, size, err
}

func itemSize(item map[string]types.AttributeValue) (int, error) {
	data, err := attributevalue.MarshalMapJSON(item)
	if err != nil {
		return 0, errors.Join(core.ErrInvalidInput, err)
	}
	size := len(data)
	if size > 400<<10 {
		return 0, &ConfigError{Field: "Item", Reason: "encoded item exceeds the 400 KiB limit"}
	}
	return size, nil
}

// Get returns the matching item or ErrNotFound.
func (c *Client[T]) Get(ctx context.Context, key Key) (T, error) {
	var value T
	id, err := c.key(key)
	if err != nil {
		return value, err
	}
	return core.CallRead(ctx, c.session, c.wrap, "get item", c.name, func(ctx context.Context) (T, error) {
		out, err := c.native.GetItem(ctx, &dynamodb.GetItemInput{TableName: aws.String(c.name), Key: id, ConsistentRead: aws.Bool(true)})
		if err != nil {
			return value, err
		}
		if len(out.Item) == 0 {
			return value, core.ErrNotFound
		}
		err = attributevalue.UnmarshalMap(out.Item, &value)
		return value, err
	})
}

// Put creates or replaces one item.
func (c *Client[T]) Put(ctx context.Context, item T) error {
	data, _, err := c.item(item)
	if err != nil {
		return err
	}
	_, err = core.Call(ctx, c.session, c.wrap, "put item", c.name, func(ctx context.Context) (*dynamodb.PutItemOutput, error) {
		return c.native.PutItem(ctx, &dynamodb.PutItemInput{TableName: aws.String(c.name), Item: data})
	})
	return err
}

// Delete removes an item by key.
func (c *Client[T]) Delete(ctx context.Context, key Key) error {
	id, err := c.key(key)
	if err != nil {
		return err
	}
	_, err = core.Call(ctx, c.session, c.wrap, "delete item", c.name, func(ctx context.Context) (*dynamodb.DeleteItemOutput, error) {
		return c.native.DeleteItem(ctx, &dynamodb.DeleteItemInput{TableName: aws.String(c.name), Key: id})
	})
	return err
}

// Update sets the named non-key fields on an existing item.
func (c *Client[T]) Update(ctx context.Context, key Key, patch map[string]any) error {
	id, err := c.key(key)
	if err != nil {
		return err
	}
	if len(patch) == 0 || len(patch) > 100 {
		return &ConfigError{Field: "Patch", Reason: "requires between 1 and 100 fields"}
	}
	names := map[string]string{"#pk": c.pk}
	values := make(map[string]types.AttributeValue, len(patch))
	assignments := make([]string, 0, len(patch))
	for i, name := range slices.Sorted(maps.Keys(patch)) {
		if name == "" || name == c.pk || name == c.sk {
			return &ConfigError{Field: "Patch", Reason: "key fields cannot be updated"}
		}
		v, err := attributevalue.Marshal(patch[name])
		if err != nil {
			return errors.Join(core.ErrInvalidInput, err)
		}
		index := strconv.Itoa(i)
		names["#p"+index] = name
		values[":p"+index] = v
		assignments = append(assignments, "#p"+index+" = :p"+index)
	}
	if _, err := itemSize(values); err != nil {
		return err
	}
	_, err = core.Call(ctx, c.session, c.wrap, "update item", c.name, func(ctx context.Context) (*dynamodb.UpdateItemOutput, error) {
		out, err := c.native.UpdateItem(ctx, &dynamodb.UpdateItemInput{
			TableName: aws.String(c.name), Key: id, UpdateExpression: aws.String("SET " + strings.Join(assignments, ", ")),
			ConditionExpression: aws.String("attribute_exists(#pk)"), ExpressionAttributeNames: names, ExpressionAttributeValues: values,
		})
		var missing *types.ConditionalCheckFailedException
		if errors.As(err, &missing) {
			return nil, errors.Join(core.ErrNotFound, err)
		}
		return out, err
	})
	return err
}

// Query pages through items belonging to a partition.
func (c *Client[T]) Query(ctx context.Context, pk any, opts QueryOptions) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		var zero T
		value, err := keyValue(pk)
		if err != nil {
			yield(zero, err)
			return
		}
		if opts.PageSize < 0 || opts.PageSize > 1000 || opts.SortPrefix != "" && c.sk == "" {
			yield(zero, &ConfigError{Field: "QueryOptions", Reason: "invalid page size or sort prefix"})
			return
		}
		expression := "#pk = :pk"
		names := map[string]string{"#pk": c.pk}
		values := map[string]types.AttributeValue{":pk": value}
		if opts.SortPrefix != "" {
			expression += " AND begins_with(#sk, :sk)"
			names["#sk"] = c.sk
			values[":sk"] = &types.AttributeValueMemberS{Value: opts.SortPrefix}
		}
		in := dynamodb.QueryInput{TableName: aws.String(c.name), KeyConditionExpression: aws.String(expression),
			ExpressionAttributeNames: names, ExpressionAttributeValues: values, ScanIndexForward: aws.Bool(!opts.Descending)}
		if opts.PageSize > 0 {
			in.Limit = aws.Int32(int32(min(opts.PageSize, 1000)))
		}
		for {
			out, err := core.CallRead(ctx, c.session, c.wrap, "query table", c.name, func(ctx context.Context) (*dynamodb.QueryOutput, error) {
				return c.native.Query(ctx, &in)
			})
			if err != nil {
				yield(zero, err)
				return
			}
			for _, item := range out.Items {
				var v T
				if err := attributevalue.UnmarshalMap(item, &v); err != nil {
					yield(zero, err)
					return
				}
				if !yield(v, nil) {
					return
				}
			}
			if len(out.LastEvaluatedKey) == 0 {
				return
			}
			in.ExclusiveStartKey = out.LastEvaluatedKey
		}
	}
}

// Transaction atomically applies all writes on this table.
func (c *Client[T]) Transaction(ctx context.Context, writes ...Write[T]) error {
	if len(writes) == 0 || len(writes) > 100 {
		return &ConfigError{Field: "Writes", Reason: "requires 1 to 100 writes"}
	}
	actions := make([]types.TransactWriteItem, 0, len(writes))
	var total int
	for i, entry := range writes {
		if (entry.Put == nil) == (entry.Delete == nil) {
			return &ConfigError{Field: fmt.Sprintf("Writes[%d]", i), Reason: "select exactly one action"}
		}
		if entry.Put != nil {
			data, size, err := c.item(*entry.Put)
			if err != nil {
				return err
			}
			total += size
			if total > 4<<20 {
				return &ConfigError{Field: "Writes", Reason: "encoded items exceed the 4 MiB transaction limit"}
			}
			actions = append(actions, types.TransactWriteItem{Put: &types.Put{TableName: aws.String(c.name), Item: data}})
		} else {
			key, err := c.key(*entry.Delete)
			if err != nil {
				return err
			}
			actions = append(actions, types.TransactWriteItem{Delete: &types.Delete{TableName: aws.String(c.name), Key: key}})
		}
	}
	_, err := core.Call(ctx, c.session, c.wrap, "write transaction", c.name, func(ctx context.Context) (*dynamodb.TransactWriteItemsOutput, error) {
		return c.native.TransactWriteItems(ctx, &dynamodb.TransactWriteItemsInput{TransactItems: actions})
	})
	return err
}
