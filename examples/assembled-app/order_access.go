package main

import (
	"context"
	"database/sql"
	"errors"
	"net/http"

	"github.com/skolldire/go-engine/auth/jwt"
	jwthttp "github.com/skolldire/go-engine/auth/jwt/http"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/verifiedpermissions"
	"github.com/skolldire/go-engine/config"
	permissionsprovider "github.com/skolldire/go-engine/engine/providers/aws/verifiedpermissions"
)

type orderIdentity struct{ subject, organization string }

type orderAuthorizer interface {
	IsAuthorized(context.Context, verifiedpermissions.Request) (verifiedpermissions.Decision, error)
}

type orderAccess struct {
	authenticate func(http.Handler) http.Handler
	authorizer   orderAuthorizer
}

func openOrderAccess(ctx context.Context, snapshot *config.Snapshot, session *core.Session, profile string) (*orderAccess, error) {
	if profile == "" {
		return nil, nil
	}
	client, err := permissionsprovider.Open(ctx, snapshot, session, permissionsprovider.Config{Instance: profile}, verifiedpermissions.Dependencies{})
	if err != nil {
		return nil, err
	}
	cfg := jwt.DefaultConfig()
	if err := snapshot.Decode("order_authentication", &cfg); err != nil {
		return nil, err
	}
	verifier, err := jwt.NewVerifier(cfg, jwt.Dependencies{HTTPClient: &http.Client{}})
	if err != nil {
		return nil, err
	}
	authenticate, err := jwthttp.Middleware(jwthttp.DefaultConfig(), jwthttp.Dependencies{Verifier: verifier})
	if err != nil {
		return nil, err
	}
	return &orderAccess{authenticate: authenticate, authorizer: client}, nil
}

func actor(ctx context.Context) (orderIdentity, bool) {
	claims, ok := jwthttp.ClaimsFromContext(ctx)
	org, _ := claims.Custom["organization"].(string)
	return orderIdentity{claims.Subject, org}, ok && claims.Subject != "" && org != ""
}

var errOrderAccess = errors.New("order access denied")

func claimOrder(ctx context.Context, tx *sql.Tx, id string, user orderIdentity) error {
	// Existing orders without ownership metadata require an explicit backfill.
	_, err := tx.ExecContext(ctx, `INSERT INTO order_owners (order_id,subject,organization)
  SELECT ?,?,? WHERE NOT EXISTS (SELECT 1 FROM orders WHERE id = ?) ON CONFLICT(order_id) DO NOTHING`, id, user.subject, user.organization, id)
	if err != nil {
		return err
	}
	var owner orderIdentity
	err = tx.QueryRowContext(ctx, `SELECT subject,organization FROM order_owners WHERE order_id=?`, id).Scan(&owner.subject, &owner.organization)
	if errors.Is(err, sql.ErrNoRows) {
		return errOrderAccess
	}
	if err != nil {
		return err
	}
	if user != owner {
		return errOrderAccess
	}
	return nil
}

func (a *orderAccess) canRead(ctx context.Context, user, owner orderIdentity, id string) (bool, error) {
	if owner == (orderIdentity{}) {
		return false, nil
	}
	principal := verifiedpermissions.EntityID{Type: "User", ID: user.subject}
	resource := verifiedpermissions.EntityID{Type: "Order", ID: id}
	req := verifiedpermissions.Request{
		Principal: principal, Action: verifiedpermissions.EntityID{Type: "Action", ID: "ReadOrder"}, Resource: resource,
		Entities: []verifiedpermissions.Entity{
			{ID: principal, Attributes: map[string]string{"subject": user.subject, "organization": user.organization}},
			{ID: resource, Attributes: map[string]string{"owner": owner.subject, "organization": owner.organization}},
		},
	}
	decision, err := a.authorizer.IsAuthorized(ctx, req)
	return decision == verifiedpermissions.Allow, err
}
