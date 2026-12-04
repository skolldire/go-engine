package lambdaevents_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/eventbridge"
	ebtypes "github.com/aws/aws-sdk-go-v2/service/eventbridge/types"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/aws-sdk-go-v2/service/sns"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	sqstypes "github.com/aws/aws-sdk-go-v2/service/sqs/types"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/queue"
)

func TestAWSEmulatorEnvelopes(t *testing.T) {
	endpoint := os.Getenv("GO_ENGINE_AWS_EMULATOR_ENDPOINT")
	if endpoint == "" {
		t.Skip("set GO_ENGINE_AWS_EMULATOR_ENDPOINT to verify notifications delivered to SQS")
	}
	for _, mode := range []queue.Envelope{queue.SNS, queue.EventBridge, queue.S3} {
		t.Run(string(mode), func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
			defer cancel()
			session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: endpoint})
			if err != nil {
				t.Fatal(err)
			}
			name := fmt.Sprintf("lambda-envelope-%s-%d", mode, time.Now().UnixNano())
			q, err := queue.New(session, queue.Config{Name: name}, queue.Dependencies{})
			if err != nil {
				t.Fatal(err)
			}
			created, err := q.Raw().CreateQueue(ctx, &sqs.CreateQueueInput{QueueName: &name})
			if err != nil {
				t.Fatal(err)
			}
			cleanup(t, func(ctx context.Context) error {
				_, err := q.Raw().DeleteQueue(ctx, &sqs.DeleteQueueInput{QueueUrl: created.QueueUrl})
				return err
			})
			output, err := q.Raw().GetQueueAttributes(ctx, &sqs.GetQueueAttributesInput{QueueUrl: created.QueueUrl, AttributeNames: []sqstypes.QueueAttributeName{sqstypes.QueueAttributeNameQueueArn}})
			if err != nil {
				t.Fatal(err)
			}
			arn := output.Attributes["QueueArn"]
			allow := func(service, source string) {
				policy := fmt.Sprintf(`{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Principal":{"Service":%q},"Action":"sqs:SendMessage","Resource":%q,"Condition":{"ArnEquals":{"aws:SourceArn":%q}}}]}`, service, arn, source)
				if _, err := q.Raw().SetQueueAttributes(ctx, &sqs.SetQueueAttributesInput{QueueUrl: created.QueueUrl, Attributes: map[string]string{"Policy": policy}}); err != nil {
					t.Fatal(err)
				}
			}
			switch mode {
			case queue.SNS:
				publishSNS(t, ctx, session, name, arn, allow)
			case queue.EventBridge:
				publishEventBridge(t, ctx, session, name, arn, allow)
			case queue.S3:
				publishS3(t, ctx, session, name, arn, allow)
			}
			receive, stop := context.WithCancel(ctx)
			defer stop()
			opts := queue.DefaultConsumeOptions()
			opts.Poll, opts.Envelope = time.Second, mode
			if mode == queue.S3 {
				type notification struct {
					Records []struct {
						S3 struct{ Object struct{ Key string } }
					}
				}
				err = queue.ConsumeJSON(receive, q, func(_ context.Context, msg queue.Message[notification]) error {
					defer stop()
					if len(msg.Body.Records) != 1 || msg.Body.Records[0].S3.Object.Key != "receipt" {
						t.Error(msg)
					}
					return nil
				}, opts)
			} else {
				err = queue.ConsumeJSON(receive, q, func(_ context.Context, msg queue.Message[struct{ ID int }]) error {
					defer stop()
					if msg.Body.ID != 42 {
						t.Error(msg)
					}
					return nil
				}, opts)
			}
			if !errors.Is(err, context.Canceled) {
				t.Fatal(err)
			}
		})
	}
}

func cleanup(t *testing.T, run func(context.Context) error) {
	t.Helper()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := run(ctx); err != nil {
			t.Error(err)
		}
	})
}

func publishSNS(t *testing.T, ctx context.Context, session *core.Session, name, arn string, allow func(string, string)) {
	t.Helper()
	sdk := sns.NewFromConfig(session.Raw())
	topic, err := sdk.CreateTopic(ctx, &sns.CreateTopicInput{Name: &name})
	if err != nil {
		t.Fatal(err)
	}
	cleanup(t, func(ctx context.Context) error {
		_, err := sdk.DeleteTopic(ctx, &sns.DeleteTopicInput{TopicArn: topic.TopicArn})
		return err
	})
	allow("sns.amazonaws.com", aws.ToString(topic.TopicArn))
	if _, err := sdk.Subscribe(ctx, &sns.SubscribeInput{TopicArn: topic.TopicArn, Protocol: aws.String("sqs"), Endpoint: &arn}); err != nil {
		t.Fatal(err)
	}
	if _, err := sdk.Publish(ctx, &sns.PublishInput{TopicArn: topic.TopicArn, Message: aws.String(`{"id":42}`)}); err != nil {
		t.Fatal(err)
	}
}

func publishEventBridge(t *testing.T, ctx context.Context, session *core.Session, name, arn string, allow func(string, string)) {
	t.Helper()
	sdk := eventbridge.NewFromConfig(session.Raw())
	if _, err := sdk.CreateEventBus(ctx, &eventbridge.CreateEventBusInput{Name: &name}); err != nil {
		t.Fatal(err)
	}
	cleanup(t, func(ctx context.Context) error {
		_, err := sdk.DeleteEventBus(ctx, &eventbridge.DeleteEventBusInput{Name: &name})
		return err
	})
	rule, err := sdk.PutRule(ctx, &eventbridge.PutRuleInput{Name: &name, EventBusName: &name, EventPattern: aws.String(`{"source":["receipts"]}`)})
	if err != nil {
		t.Fatal(err)
	}
	cleanup(t, func(ctx context.Context) error {
		_, err := sdk.DeleteRule(ctx, &eventbridge.DeleteRuleInput{Name: &name, EventBusName: &name})
		return err
	})
	allow("events.amazonaws.com", aws.ToString(rule.RuleArn))
	target, err := sdk.PutTargets(ctx, &eventbridge.PutTargetsInput{EventBusName: &name, Rule: &name, Targets: []ebtypes.Target{{Id: aws.String("queue"), Arn: &arn}}})
	if err != nil || target.FailedEntryCount != 0 {
		t.Fatal(target, err)
	}
	cleanup(t, func(ctx context.Context) error {
		_, err := sdk.RemoveTargets(ctx, &eventbridge.RemoveTargetsInput{EventBusName: &name, Rule: &name, Ids: []string{"queue"}})
		return err
	})
	out, err := sdk.PutEvents(ctx, &eventbridge.PutEventsInput{Entries: []ebtypes.PutEventsRequestEntry{{EventBusName: &name, Source: aws.String("receipts"), DetailType: aws.String("saved"), Detail: aws.String(`{"id":42}`)}}})
	if err != nil || out.FailedEntryCount != 0 {
		t.Fatal(out, err)
	}
}

func publishS3(t *testing.T, ctx context.Context, session *core.Session, name, arn string, allow func(string, string)) {
	t.Helper()
	sdk := s3.NewFromConfig(session.Raw(), func(opts *s3.Options) { opts.UsePathStyle = true })
	if _, err := sdk.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: &name}); err != nil {
		t.Fatal(err)
	}
	cleanup(t, func(ctx context.Context) error {
		_, err := sdk.DeleteBucket(ctx, &s3.DeleteBucketInput{Bucket: &name})
		return err
	})
	allow("s3.amazonaws.com", "arn:aws:s3:::"+name)
	if _, err := sdk.PutBucketNotificationConfiguration(ctx, &s3.PutBucketNotificationConfigurationInput{Bucket: &name, NotificationConfiguration: &s3types.NotificationConfiguration{
		QueueConfigurations: []s3types.QueueConfiguration{{QueueArn: &arn, Events: []s3types.Event{s3types.EventS3ObjectCreatedPut}}},
	}}); err != nil {
		t.Fatal(err)
	}
	key := "receipt"
	if _, err := sdk.PutObject(ctx, &s3.PutObjectInput{Bucket: &name, Key: &key, Body: strings.NewReader("example")}); err != nil {
		t.Fatal(err)
	}
	cleanup(t, func(ctx context.Context) error {
		_, err := sdk.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: &name, Key: &key})
		return err
	})
}
