package main

import (
	"context"
	"log"
	"os"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/textract"
)

func main() {
	bucket := os.Getenv("TEXTRACT_BUCKET")
	if bucket == "" {
		return
	}
	ctx := context.Background()
	session, err := core.Load(ctx, core.Config{Endpoint: os.Getenv("GO_ENGINE_AWS_EMULATOR_ENDPOINT")})
	if err != nil {
		log.Fatal(err)
	}
	reader, err := textract.New(session, textract.Config{Bucket: bucket})
	if err != nil {
		log.Fatal(err)
	}
	invoices, err := reader.AnalyzeExpense(ctx, os.Getenv("TEXTRACT_OBJECT_KEY"))
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("detected %d invoices", len(invoices))
}
