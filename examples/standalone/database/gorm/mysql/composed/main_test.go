package main

import "testing"

func TestExample(t *testing.T) {
	if err := run(t.Context()); err != nil {
		t.Fatal(err)
	}
}
