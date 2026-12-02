package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/opensearch"
)

func provisionOrderSearch(t *testing.T, ctx context.Context, session *core.Session, domain string) string {
	t.Helper()
	cfg := session.Raw()
	signer := v4.NewSigner()
	request := func(ctx context.Context, method, endpoint, body string) ([]byte, error) {
		req, err := http.NewRequestWithContext(ctx, method, endpoint, strings.NewReader(body))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json")
		credentials, err := cfg.Credentials.Retrieve(ctx)
		if err != nil {
			return nil, err
		}
		digest := sha256.Sum256([]byte(body))
		if err := signer.SignHTTP(ctx, credentials, req, hex.EncodeToString(digest[:]), "es", cfg.Region, time.Now()); err != nil {
			return nil, err
		}
		resp, err := cfg.HTTPClient.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return nil, fmt.Errorf("OpenSearch fixture %s %s: HTTP %d: %s", method, endpoint, resp.StatusCode, data)
		}
		return data, err
	}
	control := session.Endpoint() + "/2021-01-01/opensearch/domain"
	_, err := request(ctx, http.MethodPost, control, fmt.Sprintf(`{"DomainName":%q,"EngineVersion":"OpenSearch_2.11","ClusterConfig":{"InstanceType":"t3.small.search","InstanceCount":1},"EBSOptions":{"EBSEnabled":true,"VolumeType":"gp3","VolumeSize":10},"DomainEndpointOptions":{"EnforceHTTPS":true}}`, domain))
	if err != nil {
		t.Fatal(err)
	}
	deliveryCleanup(t, func(ctx context.Context) error {
		_, err := request(ctx, http.MethodDelete, control+"/"+domain, "")
		return err
	})
	wait, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		data, err := request(wait, http.MethodGet, control+"/"+domain, "")
		if err != nil {
			t.Fatal(err)
		}
		var state struct {
			DomainStatus struct {
				Endpoint   string
				Processing bool
			}
		}
		if err := json.Unmarshal(data, &state); err != nil {
			t.Fatal(err)
		}
		if state.DomainStatus.Endpoint != "" && !state.DomainStatus.Processing {
			endpoint := "https://" + state.DomainStatus.Endpoint
			_, err := request(wait, http.MethodPut, endpoint+"/orders", `{"mappings":{"properties":{"sku":{"type":"text"},"status":{"type":"keyword"}}}}`)
			if err != nil {
				t.Fatal(err)
			}
			return endpoint
		}
		select {
		case <-wait.Done():
			t.Fatal(wait.Err())
		case <-ticker.C:
		}
	}
}

func checkOrderSearch(t *testing.T, ctx context.Context, request func(method, path, payload string) (int, http.Header, string)) {
	t.Helper()
	put := func(id, sku, status string) {
		t.Helper()
		code, _, body := request(http.MethodPut, "/orders/"+id, fmt.Sprintf(`{"sku":%q,"quantity":2,"status":%q}`, sku, status))
		if code != http.StatusNoContent {
			t.Fatalf("save order %s: HTTP %d %s", id, code, body)
		}
	}
	search := func(query string) []opensearch.Hit[searchableOrder] {
		t.Helper()
		code, _, body := request(http.MethodGet, "/orders/search?"+query, "")
		var hits []opensearch.Hit[searchableOrder]
		if err := json.Unmarshal([]byte(body), &hits); code != http.StatusOK || err != nil || hits == nil {
			t.Fatalf("search %s: HTTP %d %s (%v)", query, code, body, err)
		}
		return hits
	}
	waitFor := func(query string, accept func([]opensearch.Hit[searchableOrder]) bool) {
		t.Helper()
		deadline, cancel := context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
		tick := time.NewTicker(100 * time.Millisecond)
		defer tick.Stop()
		for {
			hits := search(query)
			if accept(hits) {
				return
			}
			select {
			case <-deadline.Done():
				t.Fatalf("search %s: unexpected hits %+v", query, hits)
			case <-tick.C:
			}
		}
	}
	put("search-paid", "cafetera italiana", "paid")
	put("search-pending", "cafetera roja", "pending")
	put("search-other", "molinillo manual", "paid")
	waitFor("q=cafetera", func(hits []opensearch.Hit[searchableOrder]) bool { return len(hits) == 2 })
	waitFor("status=paid", func(hits []opensearch.Hit[searchableOrder]) bool { return len(hits) == 2 })
	hits := search("q=cafetera&status=paid")
	expected := opensearch.Hit[searchableOrder]{ID: "search-paid", Document: searchableOrder{SKU: "cafetera italiana", Quantity: 2, Status: "paid"}}
	if len(hits) != 1 || hits[0] != expected {
		t.Fatalf("combined filters: %+v", hits)
	}
	put("search-paid", "cafetera italiana", "cancelled")
	waitFor("q=cafetera&status=cancelled", func(hits []opensearch.Hit[searchableOrder]) bool {
		return len(hits) == 1 && hits[0].ID == expected.ID && hits[0].Document.Status == "cancelled"
	})
	if hits := search("q=cafetera&status=paid"); len(hits) != 0 {
		t.Fatalf("previous document survived reindexing: %+v", hits)
	}
	if code, _, _ := request(http.MethodGet, "/orders/search", ""); code != http.StatusBadRequest {
		t.Fatalf("empty query: HTTP %d", code)
	}
}
