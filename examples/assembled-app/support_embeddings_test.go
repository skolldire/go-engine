package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/skolldire/go-engine/aws/bedrock"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/s3vectors"
	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/config/viper"
	"github.com/skolldire/go-engine/engine"
	"github.com/skolldire/go-engine/presets/httpapi"
	"github.com/skolldire/go-engine/validation"
	"github.com/skolldire/go-engine/validation/playground"
)

func TestSupportTextSimilarity(t *testing.T) {
	endpoint := os.Getenv("GO_ENGINE_AWS_EMULATOR_ENDPOINT")
	if endpoint == "" {
		t.Skip("requires AWS Emulator S3 Vectors")
	}
	ctx := t.Context()
	session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: endpoint})
	if err != nil {
		t.Fatal(err)
	}
	const dimension = 256
	bucket := fmt.Sprintf("support-text-%d", time.Now().UnixNano())
	provisionSupportVectors(t, ctx, session, bucket, dimension)
	titan := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Text       string `json:"inputText"`
			Dimensions int    `json:"dimensions"`
			Normalize  bool   `json:"normalize"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil || r.Method != http.MethodPost ||
			r.URL.Path != "/model/"+bedrock.TitanTextEmbeddingsV2+"/invoke" || input.Dimensions != dimension || !input.Normalize {
			t.Errorf("unexpected Titan request %s %s, %+v: %v", r.Method, r.URL.Path, input, err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		vector := make([]float32, dimension)
		switch input.Text {
		case "Duplicate payment":
			vector[0] = 1
		case "Charged twice":
			vector[0], vector[1] = 0.8, 0.6
		case "Delayed delivery":
			vector[1] = 1
		default:
			t.Errorf("unexpected text %q", input.Text)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]any{"embedding": vector}); err != nil {
			t.Error(err)
		}
	}))
	defer titan.Close()
	embeddingSession, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: titan.URL})
	if err != nil {
		t.Fatal(err)
	}
	yaml := fmt.Sprintf(`
support_grouping:
  max_distance: 0.7
aws:
  bedrock:
    instances:
      support-embeddings:
        model_id: %s
        embedding_dimensions: %d
  s3vectors:
    instances:
      support-cases:
        bucket: %s
        index: %s
        dimension: %d
`, bedrock.TitanTextEmbeddingsV2, dimension, bucket, supportVectorIndex, dimension)
	file := viper.DefaultConfig()
	file.Files = []string{"application.yaml"}
	source, err := viper.New(file, viper.Dependencies{FS: fstest.MapFS{"application.yaml": {Data: []byte(yaml)}}})
	if err != nil {
		t.Fatal(err)
	}
	settings, err := engine.Load(ctx, engine.DefaultConfig(), engine.Dependencies{Sources: []config.Source{source}})
	if err != nil {
		t.Fatal(err)
	}
	validator, err := playground.New(validation.DefaultConfig(), validation.Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	routes, err := openSupportVectorRoutes(ctx, settings, session, embeddingSession, "support-cases", "support-embeddings", validator)
	if err != nil {
		t.Fatal(err)
	}
	settingsHTTP := httpapi.DefaultConfig()
	settingsHTTP.EnableOperations = false
	settingsHTTP.EnableRecovery = false
	settingsHTTP.Router.AllowedHosts = []string{"example.com"}
	settingsHTTP.Server.Listen = "127.0.0.1:8080"
	app, err := httpapi.New(settingsHTTP, httpapi.Dependencies{Routes: routes})
	if err != nil {
		t.Fatal(err)
	}
	request := func(method, path, body string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequestWithContext(ctx, method, path, strings.NewReader(body))
		response := httptest.NewRecorder()
		app.Handler().ServeHTTP(response, req)
		return response
	}
	for _, item := range []struct{ key, text, category string }{
		{"duplicate", "Duplicate payment", "billing"},
		{"charged", "Charged twice", "billing"},
		{"delivery", "Delayed delivery", "shipping"},
	} {
		body := fmt.Sprintf(`{"text":%q,"metadata":{"title":%q,"category":%q}}`, item.text, item.text, item.category)
		if res := request(http.MethodPut, "/support/cases/"+item.key+"/vector", body); res.Code != http.StatusNoContent {
			t.Fatalf("index %s: HTTP %d %s", item.key, res.Code, res.Body)
		}
	}
	search := func(body string) []s3vectors.Hit[supportCaseMetadata] {
		t.Helper()
		res := request(http.MethodPost, "/support/cases/search", body)
		var hits []s3vectors.Hit[supportCaseMetadata]
		if err := json.Unmarshal(res.Body.Bytes(), &hits); res.Code != http.StatusOK || err != nil {
			t.Fatalf("search: HTTP %d %s (%v)", res.Code, res.Body, err)
		}
		return hits
	}
	hits := search(`{"text":"Duplicate payment","top_k":3}`)
	if len(hits) != 3 || hits[0].Key != "duplicate" || hits[1].Key != "charged" || hits[2].Key != "delivery" ||
		hits[0].Distance != 0 || hits[1].Distance >= hits[2].Distance {
		t.Fatalf("unexpected order by similarity: %+v", hits)
	}
	filtered := search(`{"text":"Delayed delivery","category":"billing","top_k":3}`)
	if len(filtered) != 2 || filtered[0].Key != "charged" || filtered[1].Key != "duplicate" {
		t.Fatalf("unexpected filtered results: %+v", filtered)
	}
	if res := request(http.MethodPost, "/support/cases/search", `{"text":"Duplicate payment","values":[1]}`); res.Code != http.StatusBadRequest {
		t.Fatalf("ambiguous query returned %d", res.Code)
	}
	for _, grouping := range []struct {
		text, category    string
		similar, separate []string
	}{
		{"Duplicate payment", "", []string{"duplicate", "charged"}, []string{"delivery"}},
		{"Delayed delivery", "", []string{"delivery"}, []string{"charged", "duplicate"}},
		{"Duplicate payment", "billing", []string{"duplicate", "charged"}, nil},
	} {
		payload := fmt.Sprintf(`{"text":%q,"category":%q,"top_k":3}`, grouping.text, grouping.category)
		res := request(http.MethodPost, "/support/cases/group", payload)
		var result struct {
			Similar  []s3vectors.Hit[supportCaseMetadata] `json:"similar"`
			Separate []s3vectors.Hit[supportCaseMetadata] `json:"separate"`
		}
		if err := json.Unmarshal(res.Body.Bytes(), &result); res.Code != http.StatusOK || err != nil {
			t.Fatalf("grouping: HTTP %d %s (%v)", res.Code, res.Body, err)
		}
		keys := func(hits []s3vectors.Hit[supportCaseMetadata]) []string {
			var result []string
			for _, hit := range hits {
				result = append(result, hit.Key)
			}
			return result
		}
		if !slices.Equal(keys(result.Similar), grouping.similar) || !slices.Equal(keys(result.Separate), grouping.separate) {
			t.Fatalf("grouping for %q: similar=%v separate=%v", grouping.text, keys(result.Similar), keys(result.Separate))
		}
	}

}
