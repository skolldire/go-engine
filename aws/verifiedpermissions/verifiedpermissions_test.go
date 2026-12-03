package verifiedpermissions

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/skolldire/go-engine/aws/core"
)

func TestIsAuthorized(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "fixture")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "fixture-secret")
	t.Setenv("AWS_SESSION_TOKEN", "")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Amz-Target") != "VerifiedPermissions.IsAuthorized" {
			t.Error("wrong operation")
		}
		var body struct {
			PolicyStoreID string
			Principal     struct{ EntityID string }
			Entities      struct {
				EntityList []struct {
					Attributes map[string]struct{ String string }
				}
			}
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
			w.WriteHeader(400)
			return
		}
		if body.PolicyStoreID != "store" || len(body.Entities.EntityList) != 1 || body.Entities.EntityList[0].Attributes["organization"].String != "shop" {
			t.Errorf("unexpected request %+v", body)
		}
		w.Header().Set("Content-Type", "application/x-amz-json-1.0")
		switch body.Principal.EntityID {
		case "ana":
			fmt.Fprint(w, `{"decision":"ALLOW","determiningPolicies":[],"errors":[]}`)
		case "bruno":
			fmt.Fprint(w, `{"decision":"DENY","determiningPolicies":[],"errors":[]}`)
		default:
			fmt.Fprint(w, `{"decision":"ALLOW","determiningPolicies":[],"errors":[{"errorDescription":"private policy error"}]}`)
		}
	}))
	defer server.Close()
	ctx := t.Context()
	session, err := core.Load(ctx, core.Config{Region: "us-east-1", Endpoint: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	client, err := New(session, Config{PolicyStoreID: "store"}, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	req := Request{Principal: EntityID{Type: "User", ID: "ana"}, Action: EntityID{Type: "Action", ID: "ReadOrder"}, Resource: EntityID{Type: "Order", ID: "one"}}
	req.Entities = []Entity{{ID: req.Resource, Attributes: map[string]string{"organization": "shop"}}}
	for id, want := range map[string]Decision{"ana": Allow, "bruno": Deny, "error": Deny} {
		req.Principal.ID = id
		decision, err := client.IsAuthorized(ctx, req)
		if decision != want || (id == "error") != errors.Is(err, ErrEvaluation) {
			t.Fatalf("%s: %s %v", id, decision, err)
		}
	}
}

func TestIdentifierLimits(t *testing.T) {
	id := EntityID{Type: "Shop::Order", ID: strings.Repeat("界", maxEntityID)}
	if !id.valid(maxEntityID) || id.valid(maxActionID) {
		t.Fatal("entity and action IDs have different character limits")
	}
	id.ID += "界"
	if id.valid(maxEntityID) {
		t.Fatal("oversized entity ID was accepted")
	}
}

func FuzzConfig(f *testing.F) {
	f.Add("store")
	f.Add("")
	f.Fuzz(func(t *testing.T, id string) { _ = (Config{PolicyStoreID: id}).Validate() })
}
