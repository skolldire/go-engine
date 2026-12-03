package auth

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/skolldire/go-engine/aws/core"
)

func TestCognitoProtocol(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "test")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "test")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var input map[string]any
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			t.Error(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		target := strings.TrimPrefix(r.Header.Get("X-Amz-Target"), "AWSCognitoIdentityProviderService.")
		var response string
		switch target {
		case "ListUserPools":
			response = `{"UserPools":[{"Id":"us-east-1_123","Name":"customers"}]}`
		case "ListUserPoolClients":
			if input["UserPoolId"] != "us-east-1_123" {
				t.Error("unexpected user pool")
			}
			response = `{"UserPoolClients":[{"ClientId":"exampleclient","ClientName":"web"}]}`
		case "SignUp":
			if input["ClientId"] != "exampleclient" || input["Username"] != "user" {
				t.Error("incorrect registration request")
			}
			response = `{"UserSub":"subject","UserConfirmed":false}`
		case "ConfirmSignUp":
			response = `{}`
		case "InitiateAuth":
			if input["AuthFlow"] != "USER_PASSWORD_AUTH" {
				t.Error("incorrect auth flow")
			}
			response = `{"ChallengeName":"SOFTWARE_TOKEN_MFA","Session":"mfa-session","ChallengeParameters":{"USERNAME":"user"}}`
		case "AssociateSoftwareToken":
			if input["Session"] != "setup-session" {
				t.Error("incorrect MFA setup session")
			}
			response = `{"SecretCode":"fixture-secret","Session":"enrollment-session"}`
		case "VerifySoftwareToken":
			if input["Session"] != "enrollment-session" || input["UserCode"] != "123456" {
				t.Error("incorrect MFA verification request")
			}
			response = `{"Status":"SUCCESS","Session":"verified-session"}`
		case "RespondToAuthChallenge":
			fields, _ := input["ChallengeResponses"].(map[string]any)
			if fields["USERNAME"] != "user" {
				t.Error("incorrect MFA username")
			}
			switch input["ChallengeName"] {
			case "SOFTWARE_TOKEN_MFA":
				if fields["SOFTWARE_TOKEN_MFA_CODE"] != "123456" || input["Session"] != "mfa-session" {
					t.Error("incorrect MFA code or session")
				}
			case "MFA_SETUP":
				if input["Session"] != "verified-session" {
					t.Error("did not use the verified enrollment session")
				}
			default:
				t.Error("unexpected MFA challenge")
			}
			response = `{"AuthenticationResult":{"AccessToken":"access","RefreshToken":"refresh","ExpiresIn":3600}}`
		case "GetTokensFromRefreshToken":
			if input["RefreshToken"] != "refresh" {
				t.Error("incorrect refresh token")
			}
			response = `{"AuthenticationResult":{"AccessToken":"next-access","ExpiresIn":3600}}`
		default:
			t.Errorf("unexpected Cognito operation %q", target)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/x-amz-json-1.1")
		if _, err := w.Write([]byte(response)); err != nil {
			t.Error(err)
		}
	}))
	defer server.Close()

	ctx := t.Context()
	session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	client, err := New(session, Config{Pool: "customers", App: "web"}, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	password := strings.Repeat("aA9!", 4)
	if subject, err := client.SignUp(ctx, "user", password, nil); err != nil || subject != "subject" {
		t.Fatal(err)
	}
	if err = client.ConfirmSignUp(ctx, "user", "123456"); err != nil {
		t.Fatal(err)
	}
	first, err := client.SignIn(ctx, "user", password)
	if err != nil || first.Challenge == nil || first.Tokens != nil {
		t.Fatal("expected MFA challenge", err)
	}
	second, err := client.RespondMFA(ctx, *first.Challenge, "123456")
	if err != nil || second.Tokens == nil {
		t.Fatal("expected tokens after MFA", err)
	}
	updated, err := client.Refresh(ctx, second.Tokens.Refresh)
	if err != nil || updated.Access != "next-access" || updated.Refresh != "refresh" {
		t.Fatal("expected refreshed token", err)
	}

	challenge := Challenge{Kind: "MFA_SETUP", Session: "setup-session", Username: "user"}
	enrollment, err := client.BeginMFA(ctx, challenge)
	if err != nil || enrollment.Secret == "" || enrollment.Session != "enrollment-session" {
		t.Fatal("expected MFA enrollment", err)
	}
	enrolled, err := client.FinishMFA(ctx, challenge, enrollment, "123456")
	if err != nil || enrolled.Tokens == nil {
		t.Fatal("expected tokens after MFA enrollment", err)
	}
}
