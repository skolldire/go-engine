package main

import (
	"bytes"
	"io"
	"testing"
)

func TestAWSShape(t *testing.T) {
	input := []byte("aws:\n  region: us-east-1\nsqs_clients:\n  - pedidos:\n      name: orders\n")
	want := []byte("aws:\n  session:\n    region: us-east-1\n  queue:\n    instances:\n      pedidos:\n        name: orders\n")
	got, changed, err := convert(input, io.Discard)
	if err != nil || !changed || !bytes.Equal(got, want) {
		t.Fatalf("got %s, changed %t, err %v", got, changed, err)
	}
	again, changed, err := convert(got, io.Discard)
	if err != nil || changed || !bytes.Equal(got, again) {
		t.Fatalf("second conversion got %s, changed %t, err %v", again, changed, err)
	}
}

func TestAWSShapeCollision(t *testing.T) {
	input := []byte("aws:\n  queue:\n    instances: {}\nsqs_clients:\n  - pedidos:\n      name: orders\n")
	if _, _, err := convert(input, io.Discard); err == nil {
		t.Fatal("expected collision between the legacy and new queue sections")
	}
}
