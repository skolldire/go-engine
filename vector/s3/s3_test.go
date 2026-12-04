package vectors3

import (
	"fmt"
	"testing"

	"github.com/skolldire/go-engine/vector"
)

func FuzzQueryInput(f *testing.F) {
	f.Add(float32(1), 3)
	f.Fuzz(func(t *testing.T, value float32, limit int) {
		_, _ = (vector.Query{Values: []float32{value}, Limit: limit}).Validate(1)
	})
}

func ExampleNewCosine() {
	_, err := NewCosine(nil)
	fmt.Println(err)
	// Output: vector: invalid input
}
