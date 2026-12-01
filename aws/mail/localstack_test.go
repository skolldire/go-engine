package mail

import (
	"os"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ses"
	"github.com/skolldire/go-engine/aws/core"
)

func TestLocalStack(t *testing.T) {
	endpoint := os.Getenv("L17_LOCALSTACK_ENDPOINT")
	if endpoint == "" {
		t.Skip("requires LocalStack SES")
	}
	ctx := t.Context()
	session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: endpoint})
	if err != nil {
		t.Fatal(err)
	}
	from := "sender@example.test"
	client, err := New(session, Config{From: from}, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = client.Raw().VerifyEmailIdentity(ctx, &ses.VerifyEmailIdentityInput{EmailAddress: aws.String(from)}); err != nil {
		t.Fatal(err)
	}
	id, err := client.Send(ctx, Email{To: []string{"recipient@example.test"}, Subject: "Order ready", Text: "Order 42", Attachments: []Attachment{{Name: "order.txt", Body: []byte("42")}}})
	if err != nil || id == "" {
		t.Fatal(id, err)
	}
}
