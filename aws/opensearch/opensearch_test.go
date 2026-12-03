package opensearch

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/skolldire/go-engine/aws/core"
)

type document struct {
	SKU    string `json:"sku"`
	Status string `json:"status"`
}

func TestIndexAndSearch(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "fixture")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "fixture-secret")
	t.Setenv("AWS_SESSION_TOKEN", "")
	want := document{"cafetera italiana", "paid"}
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Authorization"), "/us-east-1/es/aws4_request") {
			t.Error("missing OpenSearch signature")
		}
		switch r.URL.EscapedPath() {
		case "/orders/_doc/a%2Fb":
			var got document
			if r.Method != "PUT" || json.NewDecoder(r.Body).Decode(&got) != nil || got != want {
				t.Errorf("unexpected index request: %s %+v", r.Method, got)
			}
			w.WriteHeader(201)
		case "/orders/_search":
			var got any
			if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
				t.Error(err)
			}
			body, _ := json.Marshal(got)
			if string(body) != `{"query":{"bool":{"filter":[{"term":{"status":"paid"}}],"must":[{"match":{"sku":"cafetera"}}]}},"size":20}` {
				t.Errorf("query: %s", body)
			}
			fmt.Fprint(w, `{"hits":{"hits":[{"_id":"a/b","_source":{"sku":"cafetera italiana","status":"paid"}}]}}`)
		default:
			t.Error("unexpected path", r.URL)
			w.WriteHeader(404)
		}
	}))
	defer server.Close()
	session, err := core.Load(t.Context(), core.Config{Region: "us-east-1"})
	if err != nil {
		t.Fatal(err)
	}
	client, err := New[document](session, Config{Endpoint: server.URL, Index: "orders"}, Dependencies{HTTP: server.Client()})
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Index(t.Context(), "a/b", want); err != nil {
		t.Fatal(err)
	}
	hits, err := client.Search(t.Context(), Query{Text: "cafetera", Field: "sku", Terms: map[string]string{"status": "paid"}})
	if err != nil || len(hits) != 1 || hits[0].ID != "a/b" || hits[0].Document != want {
		t.Fatalf("hits=%+v err=%v", hits, err)
	}
}
func FuzzConfig(f *testing.F) {
	f.Add("https://example.com", "orders")
	f.Fuzz(func(t *testing.T, endpoint, index string) { _ = (Config{Endpoint: endpoint, Index: index}).Validate() })
}
