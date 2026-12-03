package mail

import (
	"errors"
	"os"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ses"
	"github.com/aws/aws-sdk-go-v2/service/ses/types"
	"github.com/skolldire/go-engine/aws/core"
)

func TestAWSEmulator(t *testing.T) {
	endpoint := os.Getenv("GO_ENGINE_AWS_EMULATOR_ENDPOINT")
	if endpoint == "" {
		t.Skip("requires AWS Emulator SES")
	}
	ctx := t.Context()
	session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: endpoint})
	if err != nil {
		t.Fatal(err)
	}
	from, recipient := "sender@example.test", "success@simulator.amazonses.com"
	client, err := New(session, Config{From: from}, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = client.Raw().VerifyEmailIdentity(ctx, &ses.VerifyEmailIdentityInput{EmailAddress: aws.String(from)}); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(30 * time.Second)
	for {
		out, err := client.Raw().GetIdentityVerificationAttributes(ctx, &ses.GetIdentityVerificationAttributesInput{Identities: []string{from}})
		if err != nil {
			t.Fatal(err)
		}
		if out.VerificationAttributes[from].VerificationStatus == types.VerificationStatusSuccess {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("AWS Emulator did not verify sender %q: %v", from, out.VerificationAttributes)
		}
		time.Sleep(200 * time.Millisecond)
	}
	id, err := client.Send(ctx, Email{To: []string{recipient}, Subject: "Order ready", Text: "Order 42", Attachments: []Attachment{{Name: "order.txt", Body: []byte("42")}}})
	if err != nil || id == "" {
		t.Fatalf("message ID %q, error %v, cause %v", id, err, errors.Unwrap(err))
	}
}
