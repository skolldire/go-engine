package main

import (
	"fmt"
	"github.com/skolldire/go-engine/vector"
)

func main() { fmt.Println((vector.Query{Values: []float32{1, 0}}).Validate(2)) }
