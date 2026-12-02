package main

import (
	"encoding/json"
	"net/http"
	"testing"
)

func checkSupportClassification(t *testing.T, request func(method, path, payload string) (int, http.Header, string)) {
	t.Helper()
	const path = "/support/classify"
	for _, payload := range []string{`{}`, `{"message":"   "}`, `{"message":"billing","model":"untrusted"}`} {
		if code, _, _ := request(http.MethodPost, path, payload); code != http.StatusBadRequest {
			t.Fatalf("invalid ticket: HTTP %d", code)
		}
	}
	code, _, body := request(http.MethodPost, path, `{"message":"I was charged twice and need a review."}`)
	var result supportClassification
	// AWS Emulator chooses the first enum values from the tool schema.
	if err := json.Unmarshal([]byte(body), &result); err != nil || code != http.StatusOK ||
		result != (supportClassification{Category: "billing", Priority: "low"}) {
		t.Fatalf("classification: HTTP %d, body %s, decoding error %v", code, body, err)
	}
}
