package main

import (
	"fmt"
	"github.com/skolldire/go-engine/vector/s3"
)

func main() { _, err := vectors3.NewCosine(nil); fmt.Println(err) }
