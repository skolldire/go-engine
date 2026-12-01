package pubsub

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sns"
	"github.com/skolldire/go-engine/aws/core"
)

func TestLocalStack(t *testing.T) {
	endpoint := os.Getenv("L17_LOCALSTACK_ENDPOINT")
	if endpoint == "" {
		t.Skip("requires LocalStack SNS")
	}
	ctx := t.Context()
	session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: endpoint})
	if err != nil {
		t.Fatal(err)
	}
	client, err := New(session, DefaultConfig(), Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	name := fmt.Sprintf("orders-%d", time.Now().UnixNano())
	topic, err := client.Raw().CreateTopic(ctx, &sns.CreateTopicInput{Name: aws.String(name)})
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if _, err := client.Raw().DeleteTopic(ctx, &sns.DeleteTopicInput{TopicArn: topic.TopicArn}); err != nil {
			t.Error(err)
		}
	}()
	id, err := client.Publish(ctx, name, 42, map[string]string{"kind": "order"})
	if id == "" || err != nil {
		t.Fatal(id, err)
	}
}
