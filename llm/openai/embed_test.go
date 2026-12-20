package openai

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/skolldire/go-engine/llm"
	"github.com/skolldire/go-engine/llm/llmtest"
)

func TestEmbeddingsBatch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Model string
			Input []string
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil || r.URL.Path != "/openai/v1/embeddings" ||
			request.Model != "embedding-deployment" || !slices.Equal(request.Input, []string{"first", "second"}) {
			t.Errorf("request = %+v, err = %v", request, err)
		}
		_, _ = io.WriteString(w, `{"model":"embeddings","data":[{"index":1,"embedding":[2,3]},{"index":0,"embedding":[1,2]}],"usage":{"prompt_tokens":4,"total_tokens":4}}`)
	}))
	defer server.Close()
	cfg := DefaultConfig()
	cfg.EmbeddingModel = "embedding-deployment"
	cfg.EmbeddingEndpoint = server.URL + "/openai/v1/embeddings"
	client, err := New(cfg, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	result, err := client.Embed(t.Context(), llm.EmbeddingRequest{Texts: []string{"first", "second"}})
	if err != nil || len(result.Vectors) != 2 || !slices.Equal(result.Vectors[0], []float32{1, 2}) ||
		!slices.Equal(result.Vectors[1], []float32{2, 3}) || result.Model != "embeddings" ||
		result.Usage == nil || result.Usage.TotalTokens != 4 {
		t.Fatal(result, err)
	}
	llmtest.CheckEmbeddings(t, client, llm.EmbeddingRequest{Texts: []string{"first", "second"}}, result.Vectors)
}

func TestRejectMalformedEmbeddingBatch(t *testing.T) {
	for _, payload := range []string{
		`{"data":[{"index":0,"embedding":[1]},{"index":0,"embedding":[2]}]}`,
		`{"data":[{"embedding":[1]},{"index":1,"embedding":[2]}]}`,
		`{"data":[{"index":0,"embedding":[null]},{"index":1,"embedding":[2]}]}`,
		`{"data":[{"index":0,"embedding":[1]},{"index":1,"embedding":[2,3]}]}`,
	} {
		if _, err := readEmbeddings(strings.NewReader(payload), "model", 2); !errors.Is(err, llm.ErrInvalidResponse) {
			t.Fatal(err)
		}
	}
}
