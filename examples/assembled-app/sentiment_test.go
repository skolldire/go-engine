package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/skolldire/go-engine/aws/comprehend"
)

func checkSupportSentiment(t *testing.T, request func(method, path, payload string) (int, http.Header, string)) {
	t.Helper()
	const path = "/support/sentiment"
	for _, payload := range []string{`{"message":" "}`, `{"message":"` + strings.Repeat("é", comprehend.MaxTextBytes/2+1) + `"}`} {
		if code, _, _ := request(http.MethodPost, path, payload); code != http.StatusBadRequest {
			t.Fatalf("invalid sentiment request: HTTP %d", code)
		}
	}
	for _, sample := range []struct {
		message string
		want    comprehend.Sentiment
	}{
		{"Thank you for your excellent support. I am happy and grateful!", comprehend.Positive},
		{"The service is awful. I am angry and frustrated.", comprehend.Negative},
	} {
		code, _, body := request(http.MethodPost, path, `{"message":"`+sample.message+`"}`)
		var result comprehend.Result
		if err := json.Unmarshal([]byte(body), &result); err != nil || code != http.StatusOK || result.Sentiment != sample.want {
			t.Fatalf("support sentiment: HTTP %d, expected %s, body %s, decoding error %v", code, sample.want, body, err)
		}
		scores := result.Scores
		peak := max(scores.Positive, scores.Negative, scores.Neutral, scores.Mixed)
		sum := scores.Positive + scores.Negative + scores.Neutral + scores.Mixed
		if peak <= 0 || sum < 0.99 || sum > 1.01 ||
			(sample.want == comprehend.Positive && scores.Positive != peak) || (sample.want == comprehend.Negative && scores.Negative != peak) {
			t.Fatalf("inconsistent score distribution: %+v", scores)
		}
	}
}
