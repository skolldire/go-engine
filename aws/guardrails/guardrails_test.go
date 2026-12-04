package guardrails

import (
	"fmt"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	sdk "github.com/aws/aws-sdk-go-v2/service/bedrockruntime"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime/types"
)

func TestRedactionAndBlocking(t *testing.T) {
	out := &sdk.ApplyGuardrailOutput{Action: types.GuardrailActionGuardrailIntervened,
		Outputs: []types.GuardrailOutputContent{{Text: aws.String("Contact {EMAIL}")}},
		Assessments: []types.GuardrailAssessment{{SensitiveInformationPolicy: &types.GuardrailSensitiveInformationPolicyAssessment{
			PiiEntities: []types.GuardrailPiiEntityFilter{{Action: "ANONYMIZED", Type: "EMAIL", Match: aws.String("secret@example.test")}},
		}}},
	}
	result, err := evaluateResult(out)
	if err != nil || result.Decision != Redacted || result.Replacement != "Contact {EMAIL}" || len(result.Findings) != 1 || result.Findings[0].Category != "EMAIL" {
		t.Fatal(result, err)
	}
	out.Assessments[0].ContentPolicy = &types.GuardrailContentPolicyAssessment{Filters: []types.GuardrailContentFilter{{Action: "BLOCKED", Type: "VIOLENCE"}}}
	result, err = evaluateResult(out)
	if err != nil || result.Decision != Blocked || result.Replacement != "" {
		t.Fatal(result, err)
	}
}

func FuzzConfig(f *testing.F) {
	f.Add("test42", "1")
	f.Fuzz(func(t *testing.T, id, version string) { _ = (Config{ID: id, Version: version}).Validate() })
}

func ExampleConfig() {
	fmt.Println((Config{ID: "example", Version: "1"}).Validate())
	// Output: <nil>
}
