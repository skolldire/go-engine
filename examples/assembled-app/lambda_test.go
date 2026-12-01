package main

import (
	"archive/zip"
	"bytes"
	"context"
	_ "embed"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/iam"
	"github.com/aws/aws-sdk-go-v2/service/lambda"
	"github.com/aws/aws-sdk-go-v2/service/lambda/types"
	"github.com/skolldire/go-engine/aws/core"
)

//go:embed testdata/quote.py
var quoteSource []byte

func provisionQuote(t *testing.T, ctx context.Context, session *core.Session, name string) {
	t.Helper()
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
	var data bytes.Buffer
	archive := zip.NewWriter(&data)
	source, err := archive.Create("quote.py")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := source.Write(quoteSource); err != nil {
		t.Fatal(err)
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	service := lambda.NewFromConfig(session.Raw())
	if _, err := service.CreateFunction(ctx, &lambda.CreateFunctionInput{
		FunctionName: aws.String(name),
		Role:         role.Role.Arn,
		Runtime:      types.RuntimePython313,
		Handler:      aws.String("quote.handler"),
		Code:         &types.FunctionCode{ZipFile: data.Bytes()},
	}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if _, err := service.DeleteFunction(ctx, &lambda.DeleteFunctionInput{FunctionName: aws.String(name)}); err != nil {
			t.Error(err)
		}
	})
	waiter := lambda.NewFunctionActiveV2Waiter(service, func(options *lambda.FunctionActiveV2WaiterOptions) {
		options.MinDelay = time.Second
		options.MaxDelay = 3 * time.Second
	})
	if err := waiter.Wait(ctx, &lambda.GetFunctionInput{FunctionName: aws.String(name)}, 30*time.Second); err != nil {
		t.Fatal(err)
	}
}
