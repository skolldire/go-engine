package main

import (
	"bytes"
	"context"
	"log"
	"os"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/kms"
)

func main() {
	alias := os.Getenv("KMS_ALIAS")
	if alias == "" {
		return
	}
	ctx := context.Background()
	session, err := core.Load(ctx, core.Config{Endpoint: os.Getenv("GO_ENGINE_AWS_EMULATOR_ENDPOINT")})
	if err != nil {
		log.Fatal(err)
	}
	key, err := kms.New(session, kms.Config{Alias: alias})
	if err != nil {
		log.Fatal(err)
	}
	scope := map[string]string{"order_id": "42"}
	note := []byte("Delivery instructions")
	ciphertext, err := key.Encrypt(ctx, note, scope)
	if err != nil {
		log.Fatal(err)
	}
	opened, err := key.Decrypt(ctx, ciphertext, scope)
	if err != nil || !bytes.Equal(opened, note) {
		log.Fatal("could not open the order note")
	}
}
