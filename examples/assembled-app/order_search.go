package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/opensearch"
	"github.com/skolldire/go-engine/presets/httpapi"
)

type searchableOrder struct {
	SKU      string `json:"sku"`
	Quantity int    `json:"quantity"`
	Status   string `json:"status"`
}

func indexCurrentOrder(db *sql.DB, search *opensearch.Client[searchableOrder]) func(context.Context, string) error {
	if search == nil {
		return nil
	}
	return func(ctx context.Context, id string) error {
		// A retry of an older event projects the current canonical order.
		var body []byte
		if err := db.QueryRowContext(ctx, "SELECT body FROM orders WHERE id = ?", id).Scan(&body); err != nil {
			return err
		}
		var order searchableOrder
		if err := json.Unmarshal(body, &order); err != nil {
			return errors.Join(core.ErrInvalidInput, err)
		}
		if order.Status == "" {
			order.Status = "pending"
		}
		return search.Index(ctx, id, order)
	}
}

func orderSearchRoute(search *opensearch.Client[searchableOrder], db *sql.DB, access *orderAccess) httpapi.Route {
	var handler http.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		values := r.URL.Query()
		query := opensearch.Query{Text: values.Get("q"), Field: "sku"}
		if status := values.Get("status"); status != "" {
			query.Terms = map[string]string{"status": status}
		}
		hits, err := search.Search(r.Context(), query)
		if errors.Is(err, core.ErrInvalidInput) {
			http.Error(w, "invalid order search", http.StatusBadRequest)
			return
		}
		if err != nil {
			http.Error(w, "order search unavailable", http.StatusBadGateway)
			return
		}
		if access != nil {
			user, ok := actor(r.Context())
			if !ok {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			hits, err = visibleOrderHits(r.Context(), db, access, user, hits)
			if err != nil {
				http.Error(w, "order authorization unavailable", http.StatusServiceUnavailable)
				return
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(hits)
	})
	if access != nil {
		handler = access.authenticate(handler)
	}
	return httpapi.Route{Method: http.MethodGet, Pattern: "/orders/search", Handler: handler}
}

func visibleOrderHits(ctx context.Context, db *sql.DB, access *orderAccess, user orderIdentity, hits []opensearch.Hit[searchableOrder]) ([]opensearch.Hit[searchableOrder], error) {
	visible := hits[:0]
	for _, hit := range hits {
		var owner orderIdentity
		err := db.QueryRowContext(ctx, `SELECT subject,organization FROM order_owners WHERE order_id=?`, hit.ID).Scan(&owner.subject, &owner.organization)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return nil, err
		}
		allowed, err := access.canRead(ctx, user, owner, hit.ID)
		if err != nil {
			return nil, err
		}
		if allowed {
			visible = append(visible, hit)
		}
	}
	return visible, nil
}
