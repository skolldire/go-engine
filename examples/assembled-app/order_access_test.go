package main

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	sdk "github.com/aws/aws-sdk-go-v2/service/verifiedpermissions"
	vptypes "github.com/aws/aws-sdk-go-v2/service/verifiedpermissions/types"
	tokenjwt "github.com/golang-jwt/jwt/v5"
	"github.com/skolldire/go-engine/aws/core"
)

const testOrderIssuer = "https://orders.example.com"
const testOrderAudience = "assembled-orders"

func provisionOrderPermissions(t *testing.T, ctx context.Context, session *core.Session) string {
	t.Helper()
	service := sdk.NewFromConfig(session.Raw())
	store, err := service.CreatePolicyStore(ctx, &sdk.CreatePolicyStoreInput{ValidationSettings: &vptypes.ValidationSettings{Mode: vptypes.ValidationModeOff}})
	if err != nil {
		t.Fatal(err)
	}
	deliveryCleanup(t, func(ctx context.Context) error {
		_, err := service.DeletePolicyStore(ctx, &sdk.DeletePolicyStoreInput{PolicyStoreId: store.PolicyStoreId})
		return err
	})
	_, err = service.CreatePolicy(ctx, &sdk.CreatePolicyInput{PolicyStoreId: store.PolicyStoreId, Definition: &vptypes.PolicyDefinitionMemberStatic{Value: vptypes.StaticPolicyDefinition{Statement: aws.String(`permit(principal is User, action == Action::"ReadOrder", resource is Order)
 when { resource.owner == principal.subject && resource.organization == principal.organization };`)}}})
	if err != nil {
		t.Fatal(err)
	}
	return aws.ToString(store.PolicyStoreId)
}

func orderJWTFixture(t *testing.T) (jwks, owner, external, nonowner string) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	const kid = "orders-fixture"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]string{{
			"kid": kid, "kty": "RSA", "alg": "RS256",
			"n": base64.RawURLEncoding.EncodeToString(key.N.Bytes()),
			"e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes()),
		}}})
	}))
	t.Cleanup(server.Close)
	sign := func(subject, org string) string {
		t.Helper()
		token := tokenjwt.NewWithClaims(tokenjwt.SigningMethodRS256, tokenjwt.MapClaims{
			"sub": subject, "organization": org, "iss": testOrderIssuer, "aud": testOrderAudience, "exp": time.Now().Add(10 * time.Minute).Unix(),
		})
		token.Header["kid"] = kid
		value, err := token.SignedString(key)
		if err != nil {
			t.Fatal(err)
		}
		return value
	}
	return server.URL, sign("ana", "shop"), sign("bruno", "external"), sign("carla", "shop")
}

func checkOrderAccess(t *testing.T, request func(token, method, path, payload string) (int, http.Header, string), owner, external, nonowner string) {
	t.Helper()
	const path = "/orders/42"
	const order = `{"sku":"book","quantity":2}`
	for _, tc := range []struct {
		name, token string
		status      int
	}{
		{"owner", owner, http.StatusOK},
		{"other organization", external, http.StatusForbidden},
		{"same organization without ownership", nonowner, http.StatusForbidden},
		{"missing token", "", http.StatusUnauthorized},
		{"invalid signature", owner + "a", http.StatusUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, _, body := request(tc.token, http.MethodGet, path, "")
			if got != tc.status {
				t.Fatalf("GET order: HTTP %d, want %d", got, tc.status)
			}
			if got == http.StatusOK && body != order {
				t.Fatalf("unexpected order body %s", body)
			}
		})
	}
	if code, _, _ := request(external, http.MethodPut, path, `{"sku":"attempted-change","quantity":2}`); code != http.StatusForbidden {
		t.Fatalf("cross-organization overwrite: HTTP %d", code)
	}
	if code, _, body := request(external, http.MethodGet, "/orders/search?q=book", ""); code != http.StatusOK || body != "[]\n" {
		t.Fatalf("cross-organization search: HTTP %d, %s", code, body)
	}
}
