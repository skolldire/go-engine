package main

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/eventbridge"
	eventtypes "github.com/aws/aws-sdk-go-v2/service/eventbridge/types"
	"github.com/aws/aws-sdk-go-v2/service/iam"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	sqstypes "github.com/aws/aws-sdk-go-v2/service/sqs/types"
	"github.com/skolldire/go-engine/aws/core"
)

func provisionDelivery(t *testing.T, ctx context.Context, session *core.Session, name, queueURL, inboxURL string) (string, string, string) {
	t.Helper()
	busName := name + "-bus"
	bus := eventbridge.NewFromConfig(session.Raw())
	if _, err := bus.CreateEventBus(ctx, &eventbridge.CreateEventBusInput{Name: aws.String(busName)}); err != nil {
		t.Fatal(err)
	}
	deliveryCleanup(t, func(ctx context.Context) error {
		_, err := bus.DeleteEventBus(ctx, &eventbridge.DeleteEventBusInput{Name: aws.String(busName)})
		return err
	})
	queueARN := provisionEventTarget(t, ctx, session, bus, busName, name, queueURL, orderEventType, orderSavedType)
	provisionEventTarget(t, ctx, session, bus, busName, name+"-inbox", inboxURL, orderSavedType)

	roles := iam.NewFromConfig(session.Raw())
	roleName := name + "-schedule"
	role, err := roles.CreateRole(ctx, &iam.CreateRoleInput{
		RoleName:                 aws.String(roleName),
		AssumeRolePolicyDocument: aws.String(`{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Principal":{"Service":"scheduler.amazonaws.com"},"Action":"sts:AssumeRole"}]}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	deliveryCleanup(t, func(ctx context.Context) error {
		_, err := roles.DeleteRole(ctx, &iam.DeleteRoleInput{RoleName: aws.String(roleName)})
		return err
	})
	if _, err := roles.PutRolePolicy(ctx, &iam.PutRolePolicyInput{
		RoleName: aws.String(roleName), PolicyName: aws.String("SendReminder"),
		PolicyDocument: aws.String(fmt.Sprintf(`{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Action":"sqs:SendMessage","Resource":%q}]}`, queueARN)),
	}); err != nil {
		t.Fatal(err)
	}
	deliveryCleanup(t, func(ctx context.Context) error {
		_, err := roles.DeleteRolePolicy(ctx, &iam.DeleteRolePolicyInput{RoleName: aws.String(roleName), PolicyName: aws.String("SendReminder")})
		return err
	})
	return busName, queueARN, aws.ToString(role.Role.Arn)
}

func provisionEventTarget(t *testing.T, ctx context.Context, session *core.Session, bus *eventbridge.Client, busName, name, queueURL string, detailTypes ...string) string {
	t.Helper()
	queues := sqs.NewFromConfig(session.Raw())
	attrs, err := queues.GetQueueAttributes(ctx, &sqs.GetQueueAttributesInput{
		QueueUrl: aws.String(queueURL), AttributeNames: []sqstypes.QueueAttributeName{sqstypes.QueueAttributeNameQueueArn},
	})
	if err != nil {
		t.Fatal(err)
	}
	queueARN := attrs.Attributes[string(sqstypes.QueueAttributeNameQueueArn)]
	pattern, err := json.Marshal(map[string][]string{"source": {"assembled-app.orders"}, "detail-type": detailTypes})
	if err != nil {
		t.Fatal(err)
	}
	rule, err := bus.PutRule(ctx, &eventbridge.PutRuleInput{
		Name: aws.String(name), EventBusName: aws.String(busName),
		EventPattern: aws.String(string(pattern)),
	})
	if err != nil {
		t.Fatal(err)
	}
	deliveryCleanup(t, func(ctx context.Context) error {
		_, err := bus.DeleteRule(ctx, &eventbridge.DeleteRuleInput{Name: aws.String(name), EventBusName: aws.String(busName)})
		return err
	})
	policy := fmt.Sprintf(`{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Principal":{"Service":"events.amazonaws.com"},"Action":"sqs:SendMessage","Resource":%q,"Condition":{"ArnEquals":{"aws:SourceArn":%q}}}]}`,
		queueARN, aws.ToString(rule.RuleArn))
	if _, err := queues.SetQueueAttributes(ctx, &sqs.SetQueueAttributesInput{
		QueueUrl: aws.String(queueURL), Attributes: map[string]string{string(sqstypes.QueueAttributeNamePolicy): policy},
	}); err != nil {
		t.Fatal(err)
	}
	targets, err := bus.PutTargets(ctx, &eventbridge.PutTargetsInput{
		Rule: aws.String(name), EventBusName: aws.String(busName),
		Targets: []eventtypes.Target{{Id: aws.String("queue"), Arn: aws.String(queueARN)}},
	})
	if err != nil || targets.FailedEntryCount != 0 {
		t.Fatalf("configure order event target: %v", err)
	}
	deliveryCleanup(t, func(ctx context.Context) error {
		_, err := bus.RemoveTargets(ctx, &eventbridge.RemoveTargetsInput{
			Rule: aws.String(name), EventBusName: aws.String(busName), Ids: []string{"queue"},
		})
		return err
	})
	return queueARN
}

func deliveryCleanup(t *testing.T, fn func(context.Context) error) {
	t.Helper()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := fn(ctx); err != nil {
			t.Error(err)
		}
	})
}
