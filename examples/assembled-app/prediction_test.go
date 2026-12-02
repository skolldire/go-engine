package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/iam"
	sdk "github.com/aws/aws-sdk-go-v2/service/sagemaker"
	"github.com/aws/aws-sdk-go-v2/service/sagemaker/types"
	"github.com/skolldire/go-engine/aws/core"
)

//go:embed testdata/prediction.py
var predictionScript string

func modelArchive(t *testing.T) []byte {
	t.Helper()
	var archive bytes.Buffer
	gz := gzip.NewWriter(&archive)
	tw := tar.NewWriter(gz)
	for _, file := range []struct{ name, contents string }{
		{"code/inference.py", predictionScript},
		{"parameters.json", `{"intercept":1.0,"wait_weight":2.0,"reopen_weight":5.0}`},
	} {
		if err := tw.WriteHeader(&tar.Header{Name: file.name, Mode: 0o644, Size: int64(len(file.contents))}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(file.contents)); err != nil {
			t.Fatal(err)
		}
	}
	if err := errors.Join(tw.Close(), gz.Close()); err != nil {
		t.Fatal(err)
	}
	return archive.Bytes()
}

func provisionPredictionEndpoint(t *testing.T, ctx context.Context, session *core.Session, endpoint string) {
	t.Helper()
	bucket := endpoint + "-data"
	models := provisionUploadBucket(t, ctx, session, bucket, "models/")
	const key = "models/prediction.tar.gz"
	if err := models.Put(ctx, key, bytes.NewReader(modelArchive(t))); err != nil {
		t.Fatal(err)
	}

	roles := iam.NewFromConfig(session.Raw())
	role, err := roles.CreateRole(ctx, &iam.CreateRoleInput{RoleName: aws.String(endpoint),
		AssumeRolePolicyDocument: aws.String(`{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Principal":{"Service":"sagemaker.amazonaws.com"},"Action":"sts:AssumeRole"}]}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	deliveryCleanup(t, func(ctx context.Context) error {
		_, err := roles.DeleteRole(ctx, &iam.DeleteRoleInput{RoleName: aws.String(endpoint)})
		return err
	})
	policy := fmt.Sprintf(`{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Action":"s3:GetObject","Resource":"arn:aws:s3:::%s/%s"}]}`, bucket, key)
	if _, err := roles.PutRolePolicy(ctx, &iam.PutRolePolicyInput{RoleName: aws.String(endpoint), PolicyName: aws.String("ReadModel"), PolicyDocument: aws.String(policy)}); err != nil {
		t.Fatal(err)
	}
	deliveryCleanup(t, func(ctx context.Context) error {
		_, err := roles.DeleteRolePolicy(ctx, &iam.DeleteRolePolicyInput{RoleName: aws.String(endpoint), PolicyName: aws.String("ReadModel")})
		return err
	})
	arn := aws.ToString(role.Role.Arn)
	parts := strings.SplitN(arn, ":", 6)
	if len(parts) != 6 {
		t.Fatalf("unexpected execution role ARN %q", arn)
	}
	image := fmt.Sprintf("%s.dkr.ecr.%s.amazonaws.com/serving:1", parts[4], session.Region())
	native := sdk.NewFromConfig(session.Raw())
	if _, err := native.CreateModel(ctx, &sdk.CreateModelInput{
		ModelName: aws.String(endpoint), ExecutionRoleArn: role.Role.Arn,
		PrimaryContainer: &types.ContainerDefinition{Image: aws.String(image), ModelDataUrl: aws.String("s3://" + bucket + "/" + key)},
	}); err != nil {
		t.Fatal(err)
	}
	deliveryCleanup(t, func(ctx context.Context) error {
		_, err := native.DeleteModel(ctx, &sdk.DeleteModelInput{ModelName: aws.String(endpoint)})
		return err
	})
	if _, err := native.CreateEndpointConfig(ctx, &sdk.CreateEndpointConfigInput{
		EndpointConfigName: aws.String(endpoint),
		ProductionVariants: []types.ProductionVariant{{
			ModelName: aws.String(endpoint), VariantName: aws.String("AllTraffic"),
			InstanceType: types.ProductionVariantInstanceTypeMlM5Large, InitialInstanceCount: aws.Int32(1),
		}},
	}); err != nil {
		t.Fatal(err)
	}
	deliveryCleanup(t, func(ctx context.Context) error {
		_, err := native.DeleteEndpointConfig(ctx, &sdk.DeleteEndpointConfigInput{EndpointConfigName: aws.String(endpoint)})
		return err
	})
	if _, err := native.CreateEndpoint(ctx, &sdk.CreateEndpointInput{EndpointName: aws.String(endpoint), EndpointConfigName: aws.String(endpoint)}); err != nil {
		t.Fatal(err)
	}
	describe := &sdk.DescribeEndpointInput{EndpointName: aws.String(endpoint)}
	deliveryCleanup(t, func(ctx context.Context) error {
		if _, err := native.DeleteEndpoint(ctx, &sdk.DeleteEndpointInput{EndpointName: aws.String(endpoint)}); err != nil {
			return err
		}
		deleted := sdk.NewEndpointDeletedWaiter(native, func(options *sdk.EndpointDeletedWaiterOptions) {
			options.MinDelay, options.MaxDelay = 100*time.Millisecond, 500*time.Millisecond
		})
		return deleted.Wait(ctx, describe, 4*time.Second)
	})
	ready := sdk.NewEndpointInServiceWaiter(native, func(options *sdk.EndpointInServiceWaiterOptions) {
		options.MinDelay, options.MaxDelay = 100*time.Millisecond, 500*time.Millisecond
	})
	if err := ready.Wait(ctx, describe, 30*time.Second); err != nil {
		state, describeErr := native.DescribeEndpoint(ctx, describe)
		if describeErr == nil {
			t.Fatalf("SageMaker endpoint %s: %s (%v)", state.EndpointStatus, aws.ToString(state.FailureReason), err)
		}
		t.Fatal(err)
	}
}

func checkSupportPrediction(t *testing.T, request func(method, path, payload string) (int, http.Header, string)) {
	t.Helper()
	const path = "/support/predict"
	if status, _, _ := request(http.MethodPost, path, `{"wait_minutes":-1,"reopen_count":2}`); status != http.StatusBadRequest {
		t.Fatalf("invalid prediction input: HTTP %d", status)
	}
	for _, sample := range []struct {
		input string
		score float64
	}{
		{`{"wait_minutes":3,"reopen_count":2}`, 17},
		{`{"wait_minutes":7,"reopen_count":0}`, 15},
	} {
		status, _, body := request(http.MethodPost, path, sample.input)
		var prediction predictionResult
		if err := json.Unmarshal([]byte(body), &prediction); err != nil || status != http.StatusOK || prediction.Score == nil || *prediction.Score != sample.score {
			t.Fatalf("prediction: HTTP %d, want %v, body %s, error %v", status, sample.score, body, err)
		}
	}
}
