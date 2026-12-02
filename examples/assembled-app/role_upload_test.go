package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/iam"
	sdksts "github.com/aws/aws-sdk-go-v2/service/sts"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/storage"
)

func provisionUploadRole(t *testing.T, ctx context.Context, source *core.Session, name, bucket string) string {
	t.Helper()
	identity, err := sdksts.NewFromConfig(source.Raw()).GetCallerIdentity(ctx, &sdksts.GetCallerIdentityInput{})
	if err != nil {
		t.Fatal(err)
	}
	service := iam.NewFromConfig(source.Raw())
	role, err := service.CreateRole(ctx, &iam.CreateRoleInput{
		RoleName:                 aws.String(name),
		AssumeRolePolicyDocument: aws.String(fmt.Sprintf(`{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Principal":{"AWS":%q},"Action":"sts:AssumeRole"}]}`, aws.ToString(identity.Arn))),
	})
	if err != nil {
		t.Fatal(err)
	}
	deliveryCleanup(t, func(ctx context.Context) error {
		_, err := service.DeleteRole(ctx, &iam.DeleteRoleInput{RoleName: aws.String(name)})
		return err
	})
	const policyName = "scoped-uploads"
	_, err = service.PutRolePolicy(ctx, &iam.PutRolePolicyInput{
		RoleName: aws.String(name), PolicyName: aws.String(policyName),
		PolicyDocument: aws.String(fmt.Sprintf(`{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Action":"s3:PutObject","Resource":%q}]}`, "arn:aws:s3:::"+bucket+"/allowed/*")),
	})
	if err != nil {
		t.Fatal(err)
	}
	deliveryCleanup(t, func(ctx context.Context) error {
		_, err := service.DeleteRolePolicy(ctx, &iam.DeleteRolePolicyInput{RoleName: aws.String(name), PolicyName: aws.String(policyName)})
		return err
	})
	return aws.ToString(role.Role.Arn)
}

func checkRoleUpload(t *testing.T, ctx context.Context, archive *storage.Client, request func(method, path, payload string) (int, http.Header, string)) {
	t.Helper()
	const payload = "uploaded with an assumed role"
	if status, _, body := request(http.MethodPut, "/uploads?key=allowed/report.txt", payload); status != http.StatusCreated {
		t.Fatalf("allowed S3 upload: HTTP %d, %s", status, body)
	}
	stored, err := archive.Get(ctx, "allowed/report.txt")
	if err != nil || string(stored) != payload {
		t.Fatalf("read back allowed upload: %q, %v", stored, err)
	}
	if status, _, body := request(http.MethodPut, "/uploads?key=forbidden/report.txt", payload); status != http.StatusForbidden || strings.TrimSpace(body) != "AccessDenied" {
		t.Fatalf("S3 upload outside prefix: HTTP %d, %s", status, body)
	}
	if _, err := archive.Get(ctx, "forbidden/report.txt"); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("expected forbidden key to remain absent, got %v", err)
	}
}
