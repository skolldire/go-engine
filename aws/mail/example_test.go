package mail_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/mail"
	"github.com/skolldire/go-engine/aws/mail/mailtest"
)

func handle(err error) {
	if err != nil {
		panic(err)
	}
}

func Example() {
	ctx := context.Background()
	sender := mailtest.New()
	_, err := sender.Send(ctx, mail.Email{To: []string{"buyer@example.com"}, Subject: "Ready", Text: "Order ready"})
	handle(err)
	fmt.Println(len(sender.Messages()))
	// Output: 1
}

func FuzzConfig(f *testing.F) {
	f.Add("orders")
	f.Add("")
	f.Fuzz(func(t *testing.T, value string) {
		cfg := mail.Config{From: "orders@example.com"}
		cfg.From = value
		if err := cfg.Validate(); err != nil && !errors.Is(err, core.ErrInvalidInput) {
			t.Fatal(err)
		}
	})
}
