package main

import (
	"fmt"
	"github.com/skolldire/go-engine/aws/durable"
)

func main() { _, err := durable.New(nil); fmt.Println(err) }
