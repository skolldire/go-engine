package main

import (
	"context"
	_ "embed"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/iam"
	"github.com/aws/aws-sdk-go-v2/service/sfn"
	"github.com/aws/aws-sdk-go-v2/service/sfn/types"
	"github.com/skolldire/go-engine/aws/core"
)

//go:embed testdata/order-approval.asl.json
var approvalDefinition string

func provisionApproval(t *testing.T, ctx context.Context, session *core.Session, name string) string {
	t.Helper()
	roles := iam.NewFromConfig(session.Raw())
	role, err := roles.CreateRole(ctx, &iam.CreateRoleInput{
		RoleName:                 aws.String(name),
		AssumeRolePolicyDocument: aws.String(`{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Principal":{"Service":"states.amazonaws.com"},"Action":"sts:AssumeRole"}]}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := roles.DeleteRole(ctx, &iam.DeleteRoleInput{RoleName: aws.String(name)}); err != nil {
			t.Error(err)
		}
	})
	machines := sfn.NewFromConfig(session.Raw())
	machine, err := machines.CreateStateMachine(ctx, &sfn.CreateStateMachineInput{
		Name: aws.String(name), RoleArn: role.Role.Arn, Type: types.StateMachineTypeStandard,
		Definition: aws.String(approvalDefinition),
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := machines.DeleteStateMachine(ctx, &sfn.DeleteStateMachineInput{StateMachineArn: machine.StateMachineArn}); err != nil {
			t.Error(err)
		}
	})
	return aws.ToString(machine.StateMachineArn)
}
