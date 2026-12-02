package main

import (
	"context"
	"log"
	"os"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/rekognition"
)

func main() {
	bucket := os.Getenv("REKOGNITION_BUCKET")
	if bucket == "" {
		return
	}
	ctx := context.Background()
	session, err := core.Load(ctx, core.Config{Endpoint: os.Getenv("GO_ENGINE_AWS_EMULATOR_ENDPOINT")})
	if err != nil {
		log.Fatal(err)
	}
	reader, err := rekognition.New(session, rekognition.Config{Bucket: bucket})
	if err != nil {
		log.Fatal(err)
	}
	labels, err := reader.DetectLabels(ctx, os.Getenv("REKOGNITION_OBJECT_KEY"))
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("detected %d labels", len(labels))
}
