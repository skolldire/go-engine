package auth

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	sdk "github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"
	"github.com/skolldire/go-engine/aws/core"
)

func TestCognitoIntegration(t *testing.T) {
	endpoint := os.Getenv("GO_ENGINE_AWS_EMULATOR_ENDPOINT")
	if endpoint == "" {
		t.Skip("set GO_ENGINE_AWS_EMULATOR_ENDPOINT to a disposable Cognito emulator")
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: endpoint})
	if err != nil {
		t.Fatal(err)
	}
	name := fmt.Sprintf("orders-%d", time.Now().UnixNano())
	client, err := New(session, Config{Pool: name, App: "test-client"}, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	pool, err := client.Raw().CreateUserPool(ctx, &sdk.CreateUserPoolInput{PoolName: aws.String(name)})
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()
		if _, err := client.Raw().DeleteUserPool(cleanup, &sdk.DeleteUserPoolInput{UserPoolId: pool.UserPool.Id}); err != nil {
			t.Error(err)
		}
	}()
	if _, err = client.Raw().CreateUserPoolClient(ctx, &sdk.CreateUserPoolClientInput{
		UserPoolId: pool.UserPool.Id, ClientName: aws.String("test-client"),
		ExplicitAuthFlows: []types.ExplicitAuthFlowsType{types.ExplicitAuthFlowsTypeAllowUserPasswordAuth, types.ExplicitAuthFlowsTypeAllowRefreshTokenAuth},
	}); err != nil {
		t.Fatal(err)
	}
	password := strings.Repeat("aA9!", 4)
	if subject, err := client.SignUp(ctx, "order-user", password, nil); err != nil || subject == "" {
		t.Fatal("sign-up did not return a subject", err)
	}
	if _, err = client.Raw().AdminConfirmSignUp(ctx, &sdk.AdminConfirmSignUpInput{UserPoolId: pool.UserPool.Id, Username: aws.String("order-user")}); err != nil {
		t.Fatal(err)
	}
	got, err := client.SignIn(ctx, "order-user", password)
	if err != nil || got.Tokens == nil || got.Tokens.Access == "" {
		t.Fatal("no signed-in user", err)
	}

	if got.Tokens.ID == "" || got.Tokens.Refresh == "" {
		t.Fatal("sign-in did not return ID and refresh tokens")
	}
	if _, err := client.SignIn(ctx, "order-user", password+"wrong"); !errors.Is(err, core.ErrAccessDenied) {
		t.Fatalf("wrong password: want ErrAccessDenied, got %v", err)
	}
	refreshed, err := client.Refresh(ctx, got.Tokens.Refresh)
	if err != nil || refreshed.Access == "" || refreshed.ID == "" || refreshed.Refresh == "" {
		t.Fatal("refresh did not return tokens", err)
	}
}
