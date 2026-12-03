package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	sdk "github.com/aws/aws-sdk-go-v2/service/firehose"
	"github.com/aws/aws-sdk-go-v2/service/firehose/types"
	"github.com/aws/aws-sdk-go-v2/service/iam"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/storage"
)

const archivePrefix = "orders/"

func provisionOrderArchive(t *testing.T, ctx context.Context, session *core.Session, name string) *storage.Client {
	t.Helper()
	bucket := name + "-data"
	archive := provisionUploadBucket(t, ctx, session, bucket, archivePrefix)
	roles := iam.NewFromConfig(session.Raw())
	role, err := roles.CreateRole(ctx, &iam.CreateRoleInput{RoleName: aws.String(name),
		AssumeRolePolicyDocument: aws.String(`{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Principal":{"Service":"firehose.amazonaws.com"},"Action":"sts:AssumeRole"}]}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	deliveryCleanup(t, func(ctx context.Context) error {
		_, err := roles.DeleteRole(ctx, &iam.DeleteRoleInput{RoleName: aws.String(name)})
		return err
	})
	bucketARN := "arn:aws:s3:::" + bucket
	policy := fmt.Sprintf(`{"Version":"2012-10-17","Statement":[
  {"Effect":"Allow","Action":["s3:GetBucketLocation","s3:ListBucket"],"Resource":%q},
  {"Effect":"Allow","Action":"s3:PutObject","Resource":%q}]}`, bucketARN, bucketARN+"/"+archivePrefix+"*")
	if _, err := roles.PutRolePolicy(ctx, &iam.PutRolePolicyInput{RoleName: aws.String(name), PolicyName: aws.String("ArchiveOrders"), PolicyDocument: aws.String(policy)}); err != nil {
		t.Fatal(err)
	}
	deliveryCleanup(t, func(ctx context.Context) error {
		_, err := roles.DeleteRolePolicy(ctx, &iam.DeleteRolePolicyInput{RoleName: aws.String(name), PolicyName: aws.String("ArchiveOrders")})
		return err
	})
	native := sdk.NewFromConfig(session.Raw())
	if _, err := native.CreateDeliveryStream(ctx, &sdk.CreateDeliveryStreamInput{
		DeliveryStreamName: aws.String(name), DeliveryStreamType: types.DeliveryStreamTypeDirectPut,
		ExtendedS3DestinationConfiguration: &types.ExtendedS3DestinationConfiguration{
			BucketARN: aws.String(bucketARN), RoleARN: role.Role.Arn, Prefix: aws.String(archivePrefix),
			CompressionFormat: types.CompressionFormatUncompressed,
			BufferingHints:    &types.BufferingHints{SizeInMBs: aws.Int32(1), IntervalInSeconds: aws.Int32(0)},
		},
	}); err != nil {
		t.Fatal(err)
	}
	deliveryCleanup(t, func(ctx context.Context) error {
		_, err := native.DeleteDeliveryStream(ctx, &sdk.DeleteDeliveryStreamInput{DeliveryStreamName: aws.String(name)})
		return err
	})
	wait, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	ticker := time.NewTicker(150 * time.Millisecond)
	defer ticker.Stop()
	for {
		state, err := native.DescribeDeliveryStream(wait, &sdk.DescribeDeliveryStreamInput{DeliveryStreamName: aws.String(name)})
		if err != nil {
			t.Fatal(err)
		}
		status := state.DeliveryStreamDescription.DeliveryStreamStatus
		if status == types.DeliveryStreamStatusActive {
			return archive
		}
		select {
		case <-wait.Done():
			t.Fatalf("Firehose stream remained %s: %v", status, wait.Err())
		case <-ticker.C:
		}
	}
}

func checkArchivedOrder(t *testing.T, ctx context.Context, archive *storage.Client, want orderSaved) {
	t.Helper()
	deadline, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	for {
		for item, err := range archive.List(deadline, archivePrefix) {
			if err != nil {
				t.Fatal(err)
			}
			body, err := archive.Get(deadline, item.Key)
			if err != nil {
				t.Fatal(err)
			}
			lines := bytes.Split(bytes.TrimSpace(body), []byte("\n"))
			if len(lines) != 1 {
				t.Fatalf("expected one NDJSON order record, got %d", len(lines))
			}
			var got orderSavedEnvelope
			if err := json.Unmarshal(lines[0], &got); err != nil || !reflect.DeepEqual(got, orderSavedEnvelope{Type: orderSavedType, Detail: want}) {
				t.Fatalf("archived order: %+v, expected %+v, error %v", got, want, err)
			}
			return
		}
		select {
		case <-deadline.Done():
			t.Fatalf("archived order did not reach S3: %v", deadline.Err())
		case <-ticker.C:
		}
	}
}
