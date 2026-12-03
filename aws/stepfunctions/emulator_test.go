package stepfunctions

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/iam"
	"github.com/aws/aws-sdk-go-v2/service/sfn"
	"github.com/aws/aws-sdk-go-v2/service/sfn/types"
	"github.com/skolldire/go-engine/aws/core"
)

type orderInput struct {
	ID    string `json:"id"`
	Units int    `json:"units"`
}

type orderResult struct {
	OrderID  string `json:"order_id"`
	Units    int    `json:"units"`
	Approved bool   `json:"approved"`
}

func TestWorkflowOnAWSEmulator(t *testing.T) {
	endpoint := os.Getenv("GO_ENGINE_AWS_EMULATOR_ENDPOINT")
	if endpoint == "" {
		t.Skip("requires AWS Emulator Step Functions")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
	defer cancel()
	session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: endpoint})
	if err != nil {
		t.Fatal(err)
	}
	name := fmt.Sprintf("go-engine-orders-%d", time.Now().UnixNano())
	roles := iam.NewFromConfig(session.Raw())
	role, err := roles.CreateRole(ctx, &iam.CreateRoleInput{
		RoleName:                 aws.String(name),
		AssumeRolePolicyDocument: aws.String(`{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Principal":{"Service":"states.amazonaws.com"},"Action":"sts:AssumeRole"}]}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	cleanup(t, func(ctx context.Context) error {
		_, err := roles.DeleteRole(ctx, &iam.DeleteRoleInput{RoleName: aws.String(name)})
		return err
	})
	native := sfn.NewFromConfig(session.Raw())
	machine, err := native.CreateStateMachine(ctx, &sfn.CreateStateMachineInput{
		Name: aws.String(name), RoleArn: role.Role.Arn, Type: types.StateMachineTypeStandard,
		Definition: aws.String(`{
		  "StartAt":"Check",
		  "States":{
		    "Check":{"Type":"Choice","Choices":[{"Variable":"$.units","NumericGreaterThan":0,"Next":"Approve"}],"Default":"Reject"},
		    "Approve":{"Type":"Pass","Parameters":{"order_id.$":"$.id","units.$":"$.units","approved":true},"End":true},
		    "Reject":{"Type":"Fail","Error":"InvalidOrder"}
		  }
		}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	cleanup(t, func(ctx context.Context) error {
		_, err := native.DeleteStateMachine(ctx, &sfn.DeleteStateMachineInput{StateMachineArn: machine.StateMachineArn})
		return err
	})
	client, err := New(session, Config{StateMachineARN: aws.ToString(machine.StateMachineArn)}, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	id, err := client.Start(ctx, "approval", orderInput{ID: "42", Units: 3})
	if err != nil {
		t.Fatal(err)
	}
	execution := waitForExecution(t, ctx, client, id)
	got, err := Result[orderResult](execution)
	want := orderResult{OrderID: "42", Units: 3, Approved: true}
	if execution.Status != Succeeded || err != nil || got != want {
		t.Fatalf("status %s, output %+v, error %v", execution.Status, got, err)
	}

	id, err = client.Start(ctx, "rejection", orderInput{ID: "43"})
	if err != nil {
		t.Fatal(err)
	}
	execution = waitForExecution(t, ctx, client, id)
	_, err = Result[orderResult](execution)
	var failed *ExecutionError
	if execution.Status != Failed || !errors.As(err, &failed) || failed.Code != "InvalidOrder" {
		t.Fatalf("status %s, error %v, code %q", execution.Status, err, execution.FailureCode)
	}

	missing := ExecutionID("arn:" + client.machine.Partition + ":states:" + client.machine.Region + ":" + client.machine.AccountID + ":execution:" + name + ":missing")
	if _, err := client.Describe(ctx, missing); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("missing execution: %v", err)
	}
}

func waitForExecution(t *testing.T, ctx context.Context, workflow Workflow, id ExecutionID) Execution {
	t.Helper()
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		execution, err := workflow.Describe(ctx, id)
		if err == nil && execution.Status != Running && execution.Status != PendingRedrive {
			return execution
		}
		if err != nil && !errors.Is(err, core.ErrNotFound) {
			t.Fatal(err)
		}
		select {
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-ticker.C:
		}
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
