package main

import (
	"context"
	"fmt"

	"github.com/skolldire/go-engine/aws/mail"
	"github.com/skolldire/go-engine/aws/mail/mailtest"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	ctx := context.Background()
	sender := mailtest.New()
	_, err := sender.Send(ctx, mail.Email{To: []string{"buyer@example.com"}, Subject: "Ready", Text: "Order ready"})
	check(err)
	fmt.Println(len(sender.Messages()))
}
