package lambdaevents_test

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awshttp "github.com/aws/aws-sdk-go-v2/aws/transport/http"
	"github.com/aws/aws-sdk-go-v2/service/iam"
	lambdaSDK "github.com/aws/aws-sdk-go-v2/service/lambda"
	lambdaTypes "github.com/aws/aws-sdk-go-v2/service/lambda/types"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	sqsTypes "github.com/aws/aws-sdk-go-v2/service/sqs/types"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/lambdaevents"
)

func TestAWSEmulatorPartialMapping(t *testing.T) {
	endpoint := os.Getenv("GO_ENGINE_AWS_EMULATOR_ENDPOINT")
	if endpoint == "" {
		t.Skip("set GO_ENGINE_AWS_EMULATOR_ENDPOINT to verify Lambda event source mapping")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 40*time.Second)
	defer cancel()
	session, err := core.Load(ctx, core.Config{Endpoint: endpoint, Region: "us-east-1"})
	if err != nil {
		t.Fatal(err)
	}
	name := fmt.Sprintf("partial-mapping-%d", time.Now().UnixNano())
	queues := sqs.NewFromConfig(session.Raw())
	q, err := queues.CreateQueue(ctx, &sqs.CreateQueueInput{QueueName: &name, Attributes: map[string]string{"VisibilityTimeout": "3"}})
	if err != nil {
		t.Fatal(err)
	}
	cleanup(t, func(ctx context.Context) error {
		_, err := queues.DeleteQueue(ctx, &sqs.DeleteQueueInput{QueueUrl: q.QueueUrl})
		return err
	})
	attrs, err := queues.GetQueueAttributes(ctx, &sqs.GetQueueAttributesInput{QueueUrl: q.QueueUrl, AttributeNames: []sqsTypes.QueueAttributeName{sqsTypes.QueueAttributeNameQueueArn}})
	if err != nil {
		t.Fatal(err)
	}
	arn := attrs.Attributes["QueueArn"]
	role := mappingRole(t, ctx, session, name, arn)
	cfg := session.Raw()
	if client, ok := cfg.HTTPClient.(*awshttp.BuildableClient); ok {
		// Expire pooled connections before the emulator's idle cutoff during the visibility wait.
		cfg.HTTPClient = client.WithTransportOptions(func(transport *http.Transport) {
			transport.IdleConnTimeout = time.Second
		})
	}
	sdk := lambdaSDK.NewFromConfig(cfg)
	if _, err := sdk.CreateFunction(ctx, &lambdaSDK.CreateFunctionInput{
		FunctionName: &name, Role: &role, Runtime: lambdaTypes.RuntimePython313, Timeout: aws.Int32(2),
		Handler: aws.String("partial.handler"), Code: &lambdaTypes.FunctionCode{ZipFile: partialResponseFixture(t)},
	}); err != nil {
		t.Fatal(err)
	}
	cleanup(t, func(ctx context.Context) error {
		_, err := sdk.DeleteFunction(ctx, &lambdaSDK.DeleteFunctionInput{FunctionName: &name})
		return err
	})
	mapping, err := sdk.CreateEventSourceMapping(ctx, &lambdaSDK.CreateEventSourceMappingInput{
		EventSourceArn: &arn, FunctionName: &name, Enabled: aws.Bool(true), BatchSize: aws.Int32(2), MaximumBatchingWindowInSeconds: aws.Int32(1),
		FunctionResponseTypes: []lambdaTypes.FunctionResponseType{lambdaTypes.FunctionResponseTypeReportBatchItemFailures},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		if err := disableMapping(ctx, sdk, mapping.UUID); err != nil {
			t.Error(err)
			return
		}
		if err := pollMapping(ctx, "delete event source mapping", func() (bool, error) {
			_, err := sdk.DeleteEventSourceMapping(ctx, &lambdaSDK.DeleteEventSourceMappingInput{UUID: mapping.UUID})
			var busy *lambdaTypes.ResourceInUseException
			return !errors.As(err, &busy), err
		}); err != nil {
			t.Error(err)
		}
	})
	config := lambdaevents.DefaultConfig()
	config.Dependencies.MappingResponses = func(ctx context.Context) ([]string, error) {
		state, err := sdk.GetEventSourceMapping(ctx, &lambdaSDK.GetEventSourceMappingInput{UUID: mapping.UUID})
		if err != nil {
			return nil, err
		}
		var flags []string
		for _, flag := range state.FunctionResponseTypes {
			flags = append(flags, string(flag))
		}
		return flags, nil
	}
	if err := config.ValidateMapping(ctx); err != nil {
		t.Fatal(err)
	}
	sent, err := queues.SendMessageBatch(ctx, &sqs.SendMessageBatchInput{QueueUrl: q.QueueUrl, Entries: []sqsTypes.SendMessageBatchRequestEntry{
		{Id: aws.String("good"), MessageBody: aws.String("good")}, {Id: aws.String("retry"), MessageBody: aws.String("retry")},
	}})
	if err != nil || len(sent.Successful) != 2 {
		t.Fatal(sent, err)
	}
	// Leave the mapping running through multiple visibility windows before inspecting the queue.
	select {
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	case <-time.After(10 * time.Second):
	}
	if err := disableMapping(ctx, sdk, mapping.UUID); err != nil {
		t.Fatal(err)
	}
	output, err := queues.ReceiveMessage(ctx, &sqs.ReceiveMessageInput{
		QueueUrl: q.QueueUrl, WaitTimeSeconds: 8, MaxNumberOfMessages: 10,
		MessageSystemAttributeNames: []sqsTypes.MessageSystemAttributeName{sqsTypes.MessageSystemAttributeNameApproximateReceiveCount},
	})
	if err != nil || len(output.Messages) != 1 {
		t.Fatal(output, err)
	}
	msg := output.Messages[0]
	count, _ := strconv.Atoi(msg.Attributes["ApproximateReceiveCount"])
	if aws.ToString(msg.Body) != "retry" || count < 3 {
		t.Fatalf("expected the failed record after repeated attempts, got body %q and count %d", aws.ToString(msg.Body), count)
	}
}

func disableMapping(ctx context.Context, sdk *lambdaSDK.Client, id *string) error {
	return pollMapping(ctx, "disable event source mapping", func() (bool, error) {
		mapping, err := sdk.GetEventSourceMapping(ctx, &lambdaSDK.GetEventSourceMappingInput{UUID: id})
		if err != nil {
			return true, err
		}
		switch aws.ToString(mapping.State) {
		case "Disabled":
			return true, nil
		case "Enabled":
			_, err := sdk.UpdateEventSourceMapping(ctx, &lambdaSDK.UpdateEventSourceMappingInput{UUID: id, Enabled: aws.Bool(false)})
			var busy *lambdaTypes.ResourceInUseException
			return err != nil && !errors.As(err, &busy), err
		default:
			return false, nil
		}
	})
}

func pollMapping(ctx context.Context, operation string, check func() (bool, error)) error {
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	for {
		if done, err := check(); done {
			return err
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("%s: %w", operation, ctx.Err())
		case <-ticker.C:
		}
	}
}

func mappingRole(t *testing.T, ctx context.Context, session *core.Session, name, queueARN string) string {
	t.Helper()
	sdk := iam.NewFromConfig(session.Raw())
	role, err := sdk.CreateRole(ctx, &iam.CreateRoleInput{
		RoleName: &name, AssumeRolePolicyDocument: aws.String(`{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Principal":{"Service":"lambda.amazonaws.com"},"Action":"sts:AssumeRole"}]}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	cleanup(t, func(ctx context.Context) error {
		_, err := sdk.DeleteRole(ctx, &iam.DeleteRoleInput{RoleName: &name})
		return err
	})
	policyName := "consume"
	policy := fmt.Sprintf(`{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Action":["sqs:ReceiveMessage","sqs:DeleteMessage","sqs:GetQueueAttributes","sqs:ChangeMessageVisibility"],"Resource":%q}]}`, queueARN)
	if _, err := sdk.PutRolePolicy(ctx, &iam.PutRolePolicyInput{RoleName: &name, PolicyName: &policyName, PolicyDocument: &policy}); err != nil {
		t.Fatal(err)
	}
	cleanup(t, func(ctx context.Context) error {
		_, err := sdk.DeleteRolePolicy(ctx, &iam.DeleteRolePolicyInput{RoleName: &name, PolicyName: &policyName})
		return err
	})
	return aws.ToString(role.Role.Arn)
}

func partialResponseFixture(t *testing.T) []byte {
	t.Helper()
	var data bytes.Buffer
	archive := zip.NewWriter(&data)
	file, err := archive.Create("partial.py")
	if err != nil {
		t.Fatal(err)
	}
	_, err = file.Write([]byte("def handler(event, context):\n    return {'batchItemFailures': [{'itemIdentifier': r['messageId']} for r in event['Records'] if r['body'] == 'retry']}\n"))
	if err != nil {
		t.Fatal(err)
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	return data.Bytes()
}
