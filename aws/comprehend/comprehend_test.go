package comprehend

import (
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	sdk "github.com/aws/aws-sdk-go-v2/service/comprehend"
	"github.com/aws/aws-sdk-go-v2/service/comprehend/types"
)

func TestDecodeSentiment(t *testing.T) {
	output := &sdk.DetectSentimentOutput{Sentiment: types.SentimentTypeNegative, SentimentScore: &types.SentimentScore{
		Positive: aws.Float32(0.02), Negative: aws.Float32(0.9), Neutral: aws.Float32(0.07), Mixed: aws.Float32(0.01),
	}}
	result, err := decode(output)
	if err != nil || result != (Result{Sentiment: Negative, Scores: Scores{Positive: 0.02, Negative: 0.9, Neutral: 0.07, Mixed: 0.01}}) {
		t.Fatalf("result: %+v %v", result, err)
	}
	output.SentimentScore.Mixed = nil
	if _, err := decode(output); !errors.Is(err, ErrInvalidResponse) {
		t.Fatal(err)
	}
}

func FuzzText(f *testing.F) {
	f.Add("No puedo entrar a mi cuenta")
	f.Add("")
	f.Fuzz(func(t *testing.T, s string) {
		if err := validateText(s); err == nil && (s == "" || len(s) > MaxTextBytes) {
			t.Fatalf("accepted invalid text length %d", len(s))
		}
	})
}
