package scheduler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/iam"
	sdk "github.com/aws/aws-sdk-go-v2/service/scheduler"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	sqstypes "github.com/aws/aws-sdk-go-v2/service/sqs/types"
	"github.com/skolldire/go-engine/aws/core"
)

type reminder struct {
	OrderID string `json:"order_id"`
	Attempt int    `json:"attempt"`
}

func TestScheduleToSQS(t *testing.T) {
	endpoint := os.Getenv("GO_ENGINE_AWS_EMULATOR_ENDPOINT")
	if endpoint == "" {
		t.Skip("requires AWS Emulator Scheduler and SQS")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()
	session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: endpoint})
	if err != nil {
		t.Fatal(err)
	}
	name := fmt.Sprintf("go-engine-reminders-%d", time.Now().UnixNano())
	queues := sqs.NewFromConfig(session.Raw())
	queue, err := queues.CreateQueue(ctx, &sqs.CreateQueueInput{QueueName: aws.String(name)})
	if err != nil {
		t.Fatal(err)
	}
	cleanup(t, func(ctx context.Context) error {
		_, err := queues.DeleteQueue(ctx, &sqs.DeleteQueueInput{QueueUrl: queue.QueueUrl})
		return err
	})
	attrs, err := queues.GetQueueAttributes(ctx, &sqs.GetQueueAttributesInput{
		QueueUrl: queue.QueueUrl, AttributeNames: []sqstypes.QueueAttributeName{sqstypes.QueueAttributeNameQueueArn},
	})
	if err != nil {
		t.Fatal(err)
	}
	queueARN := attrs.Attributes[string(sqstypes.QueueAttributeNameQueueArn)]
	roles := iam.NewFromConfig(session.Raw())
	role, err := roles.CreateRole(ctx, &iam.CreateRoleInput{
		RoleName:                 aws.String(name),
		AssumeRolePolicyDocument: aws.String(`{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Principal":{"Service":"scheduler.amazonaws.com"},"Action":"sts:AssumeRole"}]}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	cleanup(t, func(ctx context.Context) error {
		_, err := roles.DeleteRole(ctx, &iam.DeleteRoleInput{RoleName: aws.String(name)})
		return err
	})
	if _, err := roles.PutRolePolicy(ctx, &iam.PutRolePolicyInput{
		RoleName: aws.String(name), PolicyName: aws.String("SendReminder"),
		PolicyDocument: aws.String(fmt.Sprintf(`{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Action":"sqs:SendMessage","Resource":%q}]}`, queueARN)),
	}); err != nil {
		t.Fatal(err)
	}
	cleanup(t, func(ctx context.Context) error {
		_, err := roles.DeleteRolePolicy(ctx, &iam.DeleteRolePolicyInput{RoleName: aws.String(name), PolicyName: aws.String("SendReminder")})
		return err
	})
	client, err := New(session, Config{QueueARN: queueARN, RoleARN: aws.ToString(role.Role.Arn)}, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}

	due := time.Now().UTC().Truncate(time.Second).Add(8 * time.Second)
	want := reminder{OrderID: "42", Attempt: 3}
	id, err := client.Schedule(ctx, name, due, want)
	if err != nil || id != name {
		t.Fatalf("schedule result %q: %v", id, err)
	}
	cleanup(t, func(ctx context.Context) error { return client.Cancel(ctx, id) })
	toCancel := name + "-cancel"
	if _, err := client.Schedule(ctx, toCancel, due, reminder{OrderID: "canceled"}); err != nil {
		t.Fatal(err)
	}
	cleanup(t, func(ctx context.Context) error { return client.Cancel(ctx, toCancel) })
	for range 2 {
		if err := client.Cancel(ctx, toCancel); err != nil {
			t.Fatal(err)
		}
	}
	_, err = client.Raw().GetSchedule(ctx, &sdk.GetScheduleInput{Name: aws.String(toCancel), GroupName: aws.String("default")})
	if !errors.Is(core.OperationError("get schedule", "", session.Region(), err), core.ErrNotFound) {
		t.Fatalf("canceled schedule remains visible: %v", err)
	}

	input := &sqs.ReceiveMessageInput{
		QueueUrl: queue.QueueUrl, WaitTimeSeconds: 1, MaxNumberOfMessages: 10,
		MessageSystemAttributeNames: []sqstypes.MessageSystemAttributeName{sqstypes.MessageSystemAttributeNameSentTimestamp},
	}
	var received bool
	for !received && ctx.Err() == nil {
		out, err := queues.ReceiveMessage(ctx, input)
		if err != nil {
			t.Fatal(err)
		}
		for _, message := range out.Messages {
			var got reminder
			if err := json.Unmarshal([]byte(aws.ToString(message.Body)), &got); err != nil {
				t.Fatal(err)
			}
			if received || got != want {
				t.Fatalf("unexpected delivery: %+v", got)
			}
			sent, err := strconv.ParseInt(message.Attributes[string(sqstypes.MessageSystemAttributeNameSentTimestamp)], 10, 64)
			if err != nil || time.UnixMilli(sent).Before(due) {
				t.Fatalf("delivery timestamp %d precedes %s or is invalid: %v", sent, due, err)
			}
			if _, err := queues.DeleteMessage(ctx, &sqs.DeleteMessageInput{QueueUrl: queue.QueueUrl, ReceiptHandle: message.ReceiptHandle}); err != nil {
				t.Fatal(err)
			}
			received = true
		}
	}
	if !received {
		t.Fatal("scheduled payload did not reach SQS")
	}
	input.WaitTimeSeconds = 3
	out, err := queues.ReceiveMessage(ctx, input)
	if err != nil || len(out.Messages) != 0 {
		t.Fatalf("unexpected extra or canceled delivery: %v", err)
	}
}

func cleanup(t *testing.T, fn func(context.Context) error) {
	t.Helper()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := fn(ctx); err != nil {
			t.Error(err)
		}
	})
}
