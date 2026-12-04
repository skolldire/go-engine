package lambdaevents

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
)

// Inbox accepts a delivery inside the same transaction as its business effect.
// An inbox.Store satisfies this interface.
type Inbox interface {
	Accept(ctx context.Context, consumerID, eventID, fingerprint string) (bool, error)
}

// DeduplicateWithInbox wraps a record with the application's transaction and inbox.
func DeduplicateWithInbox(consumerID string, store Inbox, transaction func(context.Context, func(context.Context) error) error) (func(context.Context, Delivery, func(context.Context) error) error, error) {
	if consumerID == "" || store == nil || transaction == nil {
		return nil, errors.New("lambda inbox requires a consumer, store and transaction")
	}
	return func(ctx context.Context, delivery Delivery, run func(context.Context) error) error {
		if delivery.ID == "" || delivery.Source == "" {
			return errors.New("lambda inbox requires a stable delivery identity")
		}
		key := sha256.Sum256([]byte(delivery.Source + "\x00" + delivery.ARN + "\x00" + delivery.ID))
		fingerprint := sha256.Sum256(delivery.Body)
		return transaction(ctx, func(ctx context.Context) error {
			fresh, err := store.Accept(ctx, consumerID, hex.EncodeToString(key[:]), hex.EncodeToString(fingerprint[:]))
			if err != nil || !fresh {
				return err
			}
			return run(ctx)
		})
	}, nil
}
