package rekognition

import (
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/rekognition/types"
)

func TestMapLabels(t *testing.T) {
	labels, err := mapLabels([]types.Label{{Name: aws.String("Pattern"), Confidence: aws.Float32(79.25)}})
	if err != nil || len(labels) != 1 || labels[0] != (Label{Name: "Pattern", Confidence: 79.25}) {
		t.Fatalf("labels: %v, %v", labels, err)
	}
	if _, err := mapLabels([]types.Label{{Name: aws.String("Pattern")}}); !errors.Is(err, ErrInvalidResponse) {
		t.Fatal(err)
	}
}

func FuzzMapLabels(f *testing.F) {
	f.Add("Pattern", float32(79.25))
	f.Add("", float32(-1))
	f.Fuzz(func(t *testing.T, name string, confidence float32) {
		labels, err := mapLabels([]types.Label{{Name: &name, Confidence: &confidence}})
		if err == nil && (len(labels) != 1 || labels[0].Name != name || labels[0].Confidence != confidence) {
			t.Fatalf("changed label: %v", labels)
		}
	})
}

func TestModerationUsesServiceTaxonomy(t *testing.T) {
	data := []types.ModerationLabel{{Name: aws.String("Category"), ParentName: aws.String("Parent"), Confidence: aws.Float32(92), TaxonomyLevel: aws.Int32(2)}}
	result, err := mapModeration(data)
	if err != nil || len(result) != 1 || result[0].Parent != "Parent" || result[0].Confidence != 92 || result[0].Level == nil || *result[0].Level != 2 {
		t.Fatal(result, err)
	}
	data[0].Confidence = aws.Float32(101)
	if _, err := mapModeration(data); !errors.Is(err, ErrInvalidResponse) {
		t.Fatal(err)
	}
}
