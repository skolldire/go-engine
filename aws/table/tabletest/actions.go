package tabletest

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"maps"
	"math/big"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/table"
)

// TransactionConditional applies conditional typed writes atomically.
func (s *Store[T]) TransactionConditional(ctx context.Context, token string, entries ...table.ConditionalWrite[T]) error {
	actions := make([]table.Action, 0, len(entries))
	for _, entry := range entries {
		if (entry.Put == nil) == (entry.Delete == nil) {
			return core.ErrInvalidInput
		}
		if entry.Delete != nil {
			actions = append(actions, table.Action{Key: *entry.Delete, Delete: true, Condition: entry.Condition})
			continue
		}
		data, err := json.Marshal(entry.Put)
		if err != nil {
			return err
		}
		row, err := fields(data)
		if err != nil {
			return err
		}
		pk, sk := keyFields[T]()
		delete(row, pk)
		delete(row, sk)
		actions = append(actions, table.Action{Key: s.key(*entry.Put), Put: row, Condition: entry.Condition})
	}
	return s.Transact(ctx, token, actions...)
}

func fields(data []byte) (map[string]any, error) {
	row := make(map[string]any)
	if len(data) == 0 {
		return row, nil
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	return row, decoder.Decode(&row)
}

func keyFields[T any]() (string, string) {
	pk, sk := "PK", "SK"
	t := reflect.TypeFor[T]()
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return pk, sk
	}
	for i := range t.NumField() {
		f := t.Field(i)
		name := strings.Split(f.Tag.Get("json"), ",")[0]
		if name == "" {
			name = f.Name
		}
		switch f.Tag.Get("dynamo") {
		case "pk":
			pk = name
		case "sk":
			sk = name
		}
	}
	return pk, sk
}

type transactionToken struct {
	fingerprint [32]byte
	expires     time.Time
}

// Transact applies mixed writes under one lock.
func (s *Store[T]) Transact(ctx context.Context, token string, actions ...table.Action) error {
	if err := check(ctx); err != nil {
		return err
	}
	if len(actions) > 100 {
		return table.ErrTransactionLimit
	}
	if len(actions) == 0 || len(token) > 36 {
		return core.ErrInvalidInput
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var fingerprint [32]byte
	if token != "" {
		data, err := json.Marshal(actions)
		if err != nil {
			return err
		}
		fingerprint = sha256.Sum256(data)
		now := time.Now()
		for key, old := range s.tokens {
			if now.After(old.expires) {
				delete(s.tokens, key)
			}
		}
		if previous, ok := s.tokens[token]; ok {
			if previous.fingerprint != fingerprint {
				return core.ErrInvalidInput
			}
			return nil
		}
	}
	next := maps.Clone(s.values)
	seen := make(map[string]bool)
	var failures []int
	total := 0
	pk, sk := keyFields[T]()
	for i, a := range actions {
		id, err := encode(a.Key)
		if err != nil {
			return err
		}
		update := len(a.Update)+len(a.Add) > 0
		if a.Key.PK == nil || seen[id] || (a.Put != nil && (a.Delete || update)) || (a.Delete && update) || (a.Put == nil && !a.Delete && !update) {
			return core.ErrInvalidInput
		}
		seen[id] = true
		row, err := fields(s.values[id])
		if err != nil {
			return err
		}
		c := a.Condition
		if c.Attribute == "" && (c.Absent || c.Equals != nil) || c.Absent && c.Equals != nil {
			return core.ErrInvalidInput
		}
		if c.Attribute != "" {
			old, ok := row[c.Attribute]
			if c.Absent && ok || !c.Absent && (!ok || !equal(old, c.Equals)) {
				failures = append(failures, i)
			}
		}
		if a.Delete {
			delete(next, id)
			continue
		}
		if a.Put != nil {
			row = make(map[string]any)
		}
		for _, patch := range []map[string]any{a.Put, a.Update} {
			for k, v := range patch {
				if k == "" || k == pk || k == sk {
					return core.ErrInvalidInput
				}
				row[k] = v
			}
		}
		for k, v := range a.Add {
			if _, ok := a.Update[k]; ok || k == "" || k == pk || k == sk {
				return core.ErrInvalidInput
			}
			current := new(big.Int)
			if prev, ok := row[k]; ok {
				number, ok := prev.(json.Number)
				if !ok {
					return core.ErrInvalidInput
				}
				if _, ok := current.SetString(number.String(), 10); !ok {
					return core.ErrInvalidInput
				}
			}
			row[k] = json.Number(current.Add(current, big.NewInt(v)).String())
		}
		row[pk] = a.Key.PK
		if a.Key.SK != nil {
			row[sk] = a.Key.SK
		}
		b, err := json.Marshal(row)
		if err != nil {
			return err
		}
		total += len(b)
		if len(b) > 400<<10 || total > 4<<20 {
			return table.ErrTransactionLimit
		}
		next[id] = b
	}
	if len(failures) > 0 {
		return &table.TransactionError{FailedActions: failures}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	s.values = next
	if token != "" {
		s.tokens[token] = transactionToken{fingerprint, time.Now().Add(10 * time.Minute)}
	}
	return nil
}

func equal(a, b any) bool {
	left, _ := json.Marshal(a)
	right, _ := json.Marshal(b)
	return bytes.Equal(left, right)
}

// QueryPage returns one ordered page.
func (s *Store[T]) QueryPage(ctx context.Context, pk any, opts table.PageOptions) (table.Page[T], error) {
	return s.page(ctx, pk, opts, nil)
}

// QueryPageWithSort returns one page with a sort-key condition.
func (s *Store[T]) QueryPageWithSort(ctx context.Context, pk any, opts table.PageOptions, sort table.SortCondition) (table.Page[T], error) {
	return s.page(ctx, pk, opts, &sort)
}

func (s *Store[T]) page(ctx context.Context, pk any, opts table.PageOptions, sort *table.SortCondition) (table.Page[T], error) {
	var out table.Page[T]
	if err := check(ctx); err != nil {
		return out, err
	}
	bad := &table.ConfigError{Field: "Query", Reason: "invalid options, sort condition or cursor"}
	if opts.PageSize < 0 || opts.PageSize > 1000 || sort != nil && opts.SortPrefix != "" || pk == nil {
		return out, bad
	}
	if opts.Index != nil && (len(opts.Index.Name) < 3 || opts.Index.PartitionKey == "" || opts.Index.PartitionKey == opts.Index.SortKey) {
		return out, bad
	}
	if sort != nil {
		if _, err := matches(sort.Value, *sort); err != nil {
			return out, err
		}
	}
	cursor := opts.Cursor
	opts.Cursor = ""
	scope, err := json.Marshal([]any{pk, opts, sort})
	if err != nil {
		return out, err
	}
	type cursorData struct {
		Scope string
		ID    string
	}
	var after cursorData
	if cursor != "" {
		data, err := base64.RawURLEncoding.DecodeString(cursor)
		if len(cursor) > 32<<10 || err != nil || json.Unmarshal(data, &after) != nil || after.Scope != string(scope) || after.ID == "" {
			return out, bad
		}
	}
	s.mu.RLock()
	rows := maps.Clone(s.values)
	s.mu.RUnlock()
	type row struct {
		id    string
		sort  any
		value T
	}
	var result []row
	for id, data := range rows {
		if err := ctx.Err(); err != nil {
			return out, err
		}
		var value T
		if err := json.Unmarshal(data, &value); err != nil {
			return out, err
		}
		key := s.key(value)
		if opts.Index != nil {
			attrs, err := fields(data)
			if err != nil {
				return out, err
			}
			key = table.Key{PK: attrs[opts.Index.PartitionKey], SK: attrs[opts.Index.SortKey]}
			if opts.Index.SortKey != "" && key.SK == nil {
				continue
			}
		}
		if !equal(key.PK, pk) {
			continue
		}
		if opts.SortPrefix != "" && !strings.HasPrefix(textKey(key.SK), opts.SortPrefix) {
			continue
		}
		if sort != nil {
			ok, err := matches(key.SK, *sort)
			if err != nil {
				return out, err
			}
			if !ok {
				continue
			}
		}
		result = append(result, row{id, key.SK, value})
	}
	slices.SortFunc(result, func(a, b row) int {
		ordered := compare(a.sort, b.sort)
		if ordered == 0 {
			ordered = strings.Compare(a.id, b.id)
		}
		if opts.Descending {
			return -ordered
		}
		return ordered
	})
	start := 0
	if after.ID != "" {
		at := slices.IndexFunc(result, func(v row) bool { return v.id == after.ID })
		if at < 0 {
			return out, bad
		}
		start = at + 1
	}
	end := len(result)
	if opts.PageSize > 0 {
		end = min(end, start+opts.PageSize)
	}
	out.Items = make([]T, 0, end-start)
	for _, row := range result[start:end] {
		out.Items = append(out.Items, row.value)
	}
	if end < len(result) {
		data, err := json.Marshal(cursorData{string(scope), result[end-1].id})
		if err != nil {
			return out, err
		}
		out.Next = base64.RawURLEncoding.EncodeToString(data)
	}
	return out, nil
}

func textKey(v any) string { s, _ := v.(string); return s }

func compare(a, b any) int {
	if binary, ok := a.([]byte); ok {
		other, _ := b.([]byte)
		return bytes.Compare(binary, other)
	}
	as, ok := a.(string)
	if ok {
		return strings.Compare(as, textKey(b))
	}
	left, lok := new(big.Rat).SetString(numberText(a))
	right, rok := new(big.Rat).SetString(numberText(b))
	if lok && rok {
		return left.Cmp(right)
	}
	return 0
}

func numberText(v any) string { raw, _ := json.Marshal(v); return string(raw) }

func matches(key any, s table.SortCondition) (bool, error) {
	bad := &table.ConfigError{Field: "SortCondition", Reason: "invalid operator or operand"}
	if s.Value == nil || (s.Operator == table.SortBetween) != (s.End != nil) {
		return false, bad
	}
	n := compare(key, s.Value)
	switch s.Operator {
	case table.SortEqual:
		return equal(key, s.Value), nil
	case table.SortLess:
		return n < 0, nil
	case table.SortLessOrEqual:
		return n <= 0, nil
	case table.SortGreater:
		return n > 0, nil
	case table.SortGreaterOrEqual:
		return n >= 0, nil
	case table.SortBetween:
		return n >= 0 && compare(key, s.End) <= 0, nil
	case table.SortBeginsWith:
		switch v := s.Value.(type) {
		case string:
			if v != "" {
				return strings.HasPrefix(textKey(key), v), nil
			}
		case []byte:
			if k, ok := key.([]byte); ok && len(v) > 0 {
				return bytes.HasPrefix(k, v), nil
			}
		}
		return false, bad
	default:
		return false, bad
	}
}
