package bedrock

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"

	sdktypes "github.com/aws/aws-sdk-go-v2/service/bedrockruntime/types"
	"github.com/skolldire/go-engine/aws/core"
)

func TestAWSEmulatorEmbed(t *testing.T) {
	endpoint := os.Getenv("GO_ENGINE_AWS_EMULATOR_ENDPOINT")
	if endpoint == "" {
		t.Skip("requires AWS Emulator Bedrock Runtime")
	}
	ctx := t.Context()
	session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: endpoint})
	if err != nil {
		t.Fatal(err)
	}
	client, err := New(session, Config{ModelID: TitanTextEmbeddingsV2, EmbeddingDimensions: 256})
	if err != nil {
		t.Fatal(err)
	}
	first, err := client.Embed(ctx, "A duplicate payment appeared on my invoice")
	if err != nil {
		var modelError *sdktypes.ModelErrorException
		if errors.As(err, &modelError) && strings.Contains(modelError.ErrorMessage(), "serves no embedding inference") {
			t.Skip(modelError.ErrorMessage())
		}
		t.Fatalf("%v (cause: %v)", err, errors.Unwrap(err))
	}
	same, err := client.Embed(ctx, "A duplicate payment appeared on my invoice")
	if err != nil || len(first) != 256 || !slices.Equal(first, same) {
		t.Fatalf("repeat embedding: dimensions %d and %d, error %v", len(first), len(same), err)
	}
	different, err := client.Embed(ctx, "The shipment tracking link does not work")
	if err != nil || len(different) != 256 || slices.Equal(first, different) {
		t.Fatalf("distinct embedding: dimensions %d, error %v", len(different), err)
	}
}

func TestEmbedInvokeModel(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "testing")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "testing")
	t.Setenv("AWS_SESSION_TOKEN", "")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Text       string `json:"inputText"`
			Dimensions int    `json:"dimensions"`
			Normalize  bool   `json:"normalize"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil ||
			r.Method != http.MethodPost || r.URL.Path != "/model/"+TitanTextEmbeddingsV2+"/invoke" ||
			input.Text != "my invoice" || input.Dimensions != 256 || !input.Normalize {
			t.Errorf("unexpected InvokeModel request: %s %s %+v (%v)", r.Method, r.URL.Path, input, err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		vector := make([]float32, 256)
		vector[0] = 1
		if err := json.NewEncoder(w).Encode(map[string]any{"embedding": vector}); err != nil {
			t.Error(err)
		}
	}))
	defer server.Close()
	session, err := core.Load(t.Context(), core.Config{Region: "us-east-1", Endpoint: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	client, err := New(session, Config{ModelID: TitanTextEmbeddingsV2, EmbeddingDimensions: 256})
	if err != nil {
		t.Fatal(err)
	}
	if vector, err := client.Embed(t.Context(), "my invoice"); err != nil || len(vector) != 256 || vector[0] != 1 {
		t.Fatalf("Embed result: %v, %v", vector, err)
	}
	if _, err := client.Embed(t.Context(), "  "); !errors.Is(err, core.ErrInvalidInput) {
		t.Fatalf("blank text: %v", err)
	}
}

func TestDecodeEmbedding(t *testing.T) {
	for _, body := range []string{`{}`, `{"embedding":[null,2]}`, `{"embedding":[1]}`, `{"embedding":[1,2]} {}`, `{"embedding":[1e100,2]}`} {
		if _, err := decodeEmbedding([]byte(body), 2); !errors.Is(err, ErrInvalidResponse) {
			t.Fatalf("accepted %s: %v", body, err)
		}
	}
	result, err := decodeEmbedding([]byte(`{"embedding":[0.5,-0.25],"inputTextTokenCount":3}`), 2)
	if err != nil || !slices.Equal(result.Vector, []float32{0.5, -0.25}) || result.InputTokens == nil || *result.InputTokens != 3 {
		t.Fatalf("embedding = %v, %v", result, err)
	}
}
