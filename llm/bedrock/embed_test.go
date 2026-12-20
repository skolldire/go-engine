package bedrock_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"
	"time"

	awsbedrock "github.com/skolldire/go-engine/aws/bedrock"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/llm"
	"github.com/skolldire/go-engine/llm/bedrock"
	"github.com/skolldire/go-engine/llm/llmtest"
)

func TestEmbeddingsBatch(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "testing")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "testing")
	t.Setenv("AWS_SESSION_TOKEN", "")
	var inputs []string
	var mu sync.Mutex
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct{ InputText string }
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		mu.Lock()
		inputs = append(inputs, request.InputText)
		mu.Unlock()
		vector := make([]float32, 256)
		vector[0] = float32(len(request.InputText))
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]any{"embedding": vector, "inputTextTokenCount": len(request.InputText)}); err != nil {
			t.Error(err)
		}
	}))
	defer server.Close()
	session, err := core.Load(t.Context(), core.Config{Region: "us-east-1", Endpoint: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	native, err := awsbedrock.New(session, awsbedrock.Config{ModelID: awsbedrock.TitanTextEmbeddingsV2, EmbeddingDimensions: 256})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(30, 0)
	client, err := bedrock.NewValidated(native, bedrock.Requirements{bedrock.Embed: {}}, []bedrock.Evidence{fact(native.ModelID(), bedrock.Embed, "InvokeModel", now)}, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	result, err := client.Embed(t.Context(), llm.EmbeddingRequest{Texts: []string{"a", "bb"}})
	mu.Lock()
	snapshot := slices.Clone(inputs)
	mu.Unlock()
	if err != nil || !slices.Equal(snapshot, []string{"a", "bb"}) || len(result.Vectors) != 2 || result.Vectors[0][0] != 1 ||
		result.Vectors[1][0] != 2 || result.Usage == nil || result.Usage.TotalTokens != 3 {
		t.Fatal(snapshot, result, err)
	}
	llmtest.CheckEmbeddings(t, client, llm.EmbeddingRequest{Texts: []string{"a", "bb"}}, result.Vectors)
}
