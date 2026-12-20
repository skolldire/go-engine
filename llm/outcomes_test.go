package llm

import (
	"context"
	"errors"
	"slices"
	"testing"
)

type embedFunc func(context.Context, EmbeddingRequest) (EmbeddingResponse, error)

func (f embedFunc) Embed(ctx context.Context, r EmbeddingRequest) (EmbeddingResponse, error) {
	return f(ctx, r)
}
func TestIndependentEmbeddings(t *testing.T) {
	var seen []string
	f := embedFunc(func(_ context.Context, r EmbeddingRequest) (EmbeddingResponse, error) {
		seen = append(seen, r.Texts[0])
		if len(seen) == 2 {
			return EmbeddingResponse{}, ErrThrottled
		}
		return EmbeddingResponse{Vectors: [][]float32{{1}}}, nil
	})
	r := EmbeddingRequest{Texts: []string{"a", "b", "c"}}
	items, err := EmbedIndividually(t.Context(), f, r)
	if err != nil || len(items) != 3 || items[0].Vector[0] != 1 || items[2].Vector[0] != 1 || items[1].Index != 1 || !errors.Is(items[1].Err, ErrThrottled) {
		t.Fatal(items, err)
	}
	retry, err := EmbedIndividually(t.Context(), f, EmbeddingRequest{Texts: []string{r.Texts[items[1].Index]}})
	if err != nil || retry[0].Err != nil || !slices.Equal(seen, []string{"a", "b", "c", "b"}) {
		t.Fatal(seen, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	items, err = EmbedIndividually(ctx, f, r)
	if !errors.Is(err, context.Canceled) || len(seen) != 4 || !errors.Is(items[2].Err, context.Canceled) {
		t.Fatal(items, err)
	}
}
func TestCorrectableResponse(t *testing.T) {
	if !IsCorrectableResponse(ErrInvalidResponse) {
		t.Fatal("invalid response")
	}
	for _, err := range []error{ErrRefused, ErrFiltered, ErrTruncated, ErrUnsupported, ErrInvalidInput, ErrTimeout, ErrThrottled, context.Canceled, context.DeadlineExceeded} {
		if IsCorrectableResponse(errors.Join(ErrInvalidResponse, err)) {
			t.Fatal(err)
		}
	}
}

func TestDecodeToolArguments(t *testing.T) {
	type query struct{ ID int }
	tool := Tool{Name: "lookup", Schema: []byte(`{"type":"object","required":["ID"],"properties":{"ID":{"type":"integer","minimum":1}}}`)}
	call := ToolCall{ID: "call-1", Name: "lookup", Arguments: []byte(`{"ID":7}`)}
	request := TurnRequest{Tools: []Tool{tool}}
	if err := request.ValidateToolCalls([]ToolCall{call, call}); !errors.Is(err, ErrInvalidResponse) {
		t.Fatal("accepted duplicate tool call")
	}
	if q, err := DecodeToolArguments[query](tool, call); err != nil || q.ID != 7 {
		t.Fatal(q, err)
	}
	for _, raw := range []string{`{"ID":0}`, `{"ID":7,"unknown":true}`, `{"ID":`, `null`} {
		call.Arguments = []byte(raw)
		if _, err := DecodeToolArguments[query](tool, call); !errors.Is(err, ErrInvalidResponse) {
			t.Fatal(err)
		}
	}
}
