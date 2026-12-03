package function

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/iam"
	"github.com/aws/aws-sdk-go-v2/service/lambda"
	"github.com/aws/aws-sdk-go-v2/service/lambda/types"
	"github.com/skolldire/go-engine/aws/core"
)

func TestAWSEmulatorInvoke(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	session, client := emulatorClient(t, ctx)
	name := fmt.Sprintf("go-engine-add-%d", time.Now().UnixNano())
	roles := iam.NewFromConfig(session.Raw())
	role, err := roles.CreateRole(ctx, &iam.CreateRoleInput{
		RoleName:                 aws.String(name),
		AssumeRolePolicyDocument: aws.String(`{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Principal":{"Service":"lambda.amazonaws.com"},"Action":"sts:AssumeRole"}]}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if _, err := roles.DeleteRole(ctx, &iam.DeleteRoleInput{RoleName: aws.String(name)}); err != nil {
			t.Error(err)
		}
	})
	input := &lambda.CreateFunctionInput{
		FunctionName: aws.String(name),
		Role:         role.Role.Arn,
		Runtime:      types.RuntimePython313,
		Handler:      aws.String("calculate.handler"),
		Code:         &types.FunctionCode{ZipFile: calculatorZIP(t)},
	}
	if _, err := client.Raw().CreateFunction(ctx, input); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if _, err := client.Raw().DeleteFunction(ctx, &lambda.DeleteFunctionInput{FunctionName: input.FunctionName}); err != nil {
			t.Error(err)
		}
	})
	waiter := lambda.NewFunctionActiveV2Waiter(client.Raw(), func(options *lambda.FunctionActiveV2WaiterOptions) {
		options.MinDelay = time.Second
		options.MaxDelay = 3 * time.Second
	})
	if err := waiter.Wait(ctx, &lambda.GetFunctionInput{FunctionName: input.FunctionName}, 30*time.Second); err != nil {
		t.Fatal(err)
	}
	type request struct {
		Amount int `json:"amount"`
		Fee    int `json:"fee"`
	}
	type response struct {
		Total int `json:"total"`
	}
	value, err := Invoke[request, response](ctx, client, name, request{Amount: 37, Fee: 5})
	if err != nil {
		t.Fatalf("invoke %q: %v (cause: %v)", name, err, errors.Unwrap(err))
	}
	if value != (response{Total: 42}) {
		t.Fatalf("got %+v, want total 42", value)
	}
}

func TestAWSEmulatorFunctionNotFound(t *testing.T) {
	ctx := t.Context()
	_, client := emulatorClient(t, ctx)
	if _, err := Invoke[int, int](ctx, client, "go-engine-nonexistent-function", 42); !errors.Is(err, core.ErrNotFound) {
		t.Fatal(err)
	}
}

func emulatorClient(t *testing.T, ctx context.Context) (*core.Session, *Client) {
	t.Helper()
	endpoint := os.Getenv("GO_ENGINE_AWS_EMULATOR_ENDPOINT")
	if endpoint == "" {
		t.Skip("requires AWS Emulator Lambda")
	}
	session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: endpoint})
	if err != nil {
		t.Fatal(err)
	}
	client, err := New(session, DefaultConfig(), Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	return session, client
}

func calculatorZIP(t *testing.T) []byte {
	t.Helper()
	var data bytes.Buffer
	archive := zip.NewWriter(&data)
	source, err := archive.Create("calculate.py")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := source.Write([]byte("def handler(event, context):\n    return {'total': event['amount'] + event['fee']}\n")); err != nil {
		t.Fatal(err)
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	return data.Bytes()
}
