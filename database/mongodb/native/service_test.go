package mongodb

import (
	"context"
	"os"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestMongoDBService(t *testing.T) {
	uri := os.Getenv("GO_ENGINE_TEST_MONGODB_URI")
	if uri == "" {
		t.Skip("GO_ENGINE_TEST_MONGODB_URI is unset")
	}
	cfg := DefaultConfig()
	cfg.URI, cfg.Database = uri, "go_engine_l14"
	c, err := Open(t.Context(), cfg, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = c.Disconnect(ctx)
	}()
	if err := c.Ping(t.Context()); err != nil {
		t.Fatal(err)
	}
	id := primitive.NewObjectID()
	row := bson.M{"_id": id, "status": "ready"}
	collection := c.Collection("qualification")
	if _, err := collection.InsertOne(t.Context(), row); err != nil {
		t.Fatal(err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, _ = collection.DeleteOne(ctx, bson.M{"_id": id})
	}()
	var got struct{ Status string }
	if err := collection.FindOne(t.Context(), bson.M{"_id": id}).Decode(&got); err != nil || got.Status != "ready" {
		t.Fatalf("unexpected MongoDB roundtrip: %v, %v", got, err)
	}
}
