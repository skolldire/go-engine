package secrets

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ssm"
	"github.com/aws/aws-sdk-go-v2/service/ssm/types"
	"github.com/skolldire/go-engine/aws/core"
)

func TestAWSEmulator(t *testing.T) {
	endpoint := os.Getenv("GO_ENGINE_AWS_EMULATOR_ENDPOINT")
	if endpoint == "" {
		t.Skip("requires AWS Emulator SSM")
	}
	ctx := t.Context()
	session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: endpoint})
	if err != nil {
		t.Fatal(err)
	}
	client, err := New(session, DefaultConfig(), Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	name := aws.String(fmt.Sprintf("/orders/%d", time.Now().UnixNano()))
	input := &ssm.PutParameterInput{Name: name, Type: types.ParameterTypeSecureString, Value: aws.String("42")}
	if _, err = client.Raw().PutParameter(ctx, input); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if _, err := client.Raw().DeleteParameter(ctx, &ssm.DeleteParameterInput{Name: name}); err != nil {
			t.Error(err)
		}
	}()
	got, err := GetJSON[int](ctx, client, *name)
	if got != 42 || err != nil {
		t.Fatal(got, err)
	}
	input.Overwrite = aws.Bool(true)
	input.Value = aws.String("43")
	if _, err = client.Raw().PutParameter(ctx, input); err != nil {
		t.Fatal(err)
	}
	got, err = GetJSON[int](ctx, client, *name)
	if got != 42 || err != nil {
		t.Fatal(got, err)
	}
	uncached, err := New(session, Config{}, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	got, err = GetJSON[int](ctx, uncached, *name)
	if got != 43 || err != nil {
		t.Fatal(got, err)
	}
}
