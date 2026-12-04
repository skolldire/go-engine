package vector

import (
	"fmt"
	"testing"
)

func FuzzKey(f *testing.F) {
	f.Add("key")
	f.Fuzz(func(t *testing.T, key string) { _ = ValidateKey(key) })
}

func ExampleQuery_Validate() {
	fmt.Println((Query{Values: []float32{1, 0}}).Validate(2))
	// Output: 10 <nil>
}
