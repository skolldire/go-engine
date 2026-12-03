package secretsmanager_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/skolldire/go-engine/aws/core"
	manager "github.com/skolldire/go-engine/aws/secretsmanager"
)

func TestAWSEmulator(t *testing.T) {
	endpoint := os.Getenv("GO_ENGINE_AWS_EMULATOR_ENDPOINT")
	if endpoint == "" {
		t.Skip("requires AWS Emulator Secrets Manager")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: endpoint})
	if err != nil {
		t.Fatal(err)
	}
	client, err := manager.New(session, manager.Config{Prefix: "go-engine/"}, manager.Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	name := fmt.Sprintf("go-engine/test-%d", time.Now().UnixNano())
	if _, err := client.Get(ctx, name); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("missing secret: %v", err)
	}
	if _, err := client.Resolve(ctx, "secret:another-app/token"); !errors.Is(err, core.ErrInvalidInput) {
		t.Fatalf("out-of-prefix reference: %v", err)
	}
	if _, err := client.Resolve(ctx, "env:token"); !errors.Is(err, core.ErrInvalidInput) {
		t.Fatalf("unsupported reference: %v", err)
	}
	value := "test-${literal}"
	if _, err := client.Raw().CreateSecret(ctx, &secretsmanager.CreateSecretInput{Name: aws.String(name), SecretString: aws.String(value)}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := client.Raw().DeleteSecret(ctx, &secretsmanager.DeleteSecretInput{SecretId: aws.String(name), ForceDeleteWithoutRecovery: aws.Bool(true)}); err != nil {
			t.Error(err)
		}
	})
	if got, err := client.Get(ctx, name); err != nil || got != value {
		t.Fatalf("secret read failed: %v", err)
	}
	if got, err := client.Resolve(ctx, "secret:"+name); err != nil || got != "test-$${literal}" {
		t.Fatalf("literal reference encoding failed: %v", err)
	}
}

func FuzzConfig(f *testing.F) {
	f.Add("orders/")
	f.Add("invalid:prefix")
	f.Fuzz(func(t *testing.T, prefix string) {
		err := (manager.Config{Prefix: prefix}).Validate()
		if err != nil && !errors.Is(err, core.ErrInvalidInput) {
			t.Fatal(err)
		}
	})
}
