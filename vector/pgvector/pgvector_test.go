package pgvector

import (
	"fmt"
	"testing"
)

func FuzzConfig(f *testing.F) {
	f.Add("embeddings", 3)
	f.Fuzz(func(t *testing.T, table string, dims int) { _ = (Config{Table: table, Dimension: dims}).Validate() })
}

func ExampleConfig() {
	fmt.Println((Config{Table: "embeddings", Dimension: 3}).Validate())
	// Output: <nil>
}
