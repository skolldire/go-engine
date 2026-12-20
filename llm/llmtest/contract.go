package llmtest

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/skolldire/go-engine/llm"
)

// CheckChat exercises a deterministic fixture that returns the same nonempty
// text for Chat and Stream. It also checks early exit and cancellation.
// Use only with a local test provider. This makes multiple requests.
func CheckChat(t testContext, p llm.ChatProvider, req llm.ChatRequest, want string) {
	t.Helper()
	reply, err := p.Chat(t.Context(), req)
	if err != nil || reply.Text != want || want == "" {
		t.Fatal("chat fixture did not return expected text")
	}
	var text strings.Builder
	_, err = p.Stream(t.Context(), req, func(delta string) error {
		if delta == "" {
			return errors.New("empty fragment")
		}
		text.WriteString(delta)
		return nil
	})
	if err != nil || text.String() != want {
		t.Fatal("stream did not match fixture")
	}
	stop := errors.New("stop")
	count := 0
	_, err = p.Stream(t.Context(), req, func(string) error { count++; return stop })
	if count != 1 || !errors.Is(err, stop) {
		t.Fatal("callback cancellation not preserved")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err = p.Chat(ctx, req); !errors.Is(err, context.Canceled) {
		t.Fatal("chat ignored cancellation")
	}
}

type testContext interface {
	Helper()
	Context() context.Context
	Fatal(...any)
}

// CheckEmbeddings verifies a deterministic local batch against expected vectors
// in input order and checks cancellation without printing sensitive values.
func CheckEmbeddings(t testContext, p llm.Embedder, req llm.EmbeddingRequest, want [][]float32) {
	t.Helper()
	if req.Validate() != nil || len(want) != len(req.Texts) {
		t.Fatal("invalid embedding fixture")
	}
	out, err := p.Embed(t.Context(), req)
	if err != nil || len(out.Vectors) != len(want) {
		t.Fatal("unexpected embedding batch")
	}
	for i, v := range want {
		if len(v) == 0 || len(v) != len(want[0]) || !slices.Equal(v, out.Vectors[i]) {
			t.Fatal("unexpected embedding at index", i)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err = p.Embed(ctx, req); !errors.Is(err, context.Canceled) {
		t.Fatal("embedding ignored cancellation")
	}
}

// CheckStructured checks a local provider against the application's typed
// contract. The fixture must pass req.Validate. A second request verifies
// local rejection. A third verifies cancellation. No payload is printed.
// The returned summary allows endpoint-specific assertions about optional usage.
func CheckStructured[T any](t testContext, p llm.StructuredProvider, req llm.Request[T], opts llm.GenerationOptions) llm.Summary {
	t.Helper()
	result, err := llm.ConverseJSONWithUsage(t.Context(), p, req, opts)
	if err != nil {
		t.Fatal("structured fixture failed validation")
	}
	reject := errors.New("test validator rejection")
	invalid := req
	invalid.Validate = func(T) error { return reject }
	if _, err := llm.ConverseJSONWithUsage(t.Context(), p, invalid, opts); !errors.Is(err, reject) || !errors.Is(err, llm.ErrInvalidResponse) {
		t.Fatal("validator error lost")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := llm.ConverseJSONWithUsage(ctx, p, req, opts); !errors.Is(err, context.Canceled) {
		t.Fatal("structured generation ignored cancellation")
	}
	return result.Summary
}

// CheckStructuredFailure checks both structured ports against a deterministic
// failing fixture, including cancellation and an already expired deadline.
func CheckStructuredFailure(t testContext, p interface {
	llm.Provider
	llm.StructuredProvider
}, want error) {
	t.Helper()
	in := llm.Input{Prompt: "test", Schema: []byte(`{"type":"object"}`)}
	ctx := t.Context()
	raw, err := p.Converse(ctx, in)
	if len(raw) != 0 || !errors.Is(err, want) || llm.IsCorrectableResponse(err) {
		t.Fatal("unexpected structured failure")
	}
	raw, _, err = p.ConverseStructured(ctx, in, llm.GenerationOptions{})
	if len(raw) != 0 || !errors.Is(err, want) || llm.IsCorrectableResponse(err) {
		t.Fatal("unexpected structured failure with usage")
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err = p.Converse(canceled, in); !errors.Is(err, context.Canceled) {
		t.Fatal("cancellation lost")
	}
	expired, stop := context.WithDeadline(ctx, time.Unix(1, 0))
	defer stop()
	if _, err = p.Converse(expired, in); !errors.Is(err, context.DeadlineExceeded) || !errors.Is(err, llm.ErrTimeout) {
		t.Fatal("deadline lost")
	}
}
