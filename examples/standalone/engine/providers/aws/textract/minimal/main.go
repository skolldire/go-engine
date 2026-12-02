package main

import "github.com/skolldire/go-engine/engine/providers/aws/textract"

func main() {
	if err := textract.DefaultConfig().Validate(); err != nil {
		panic(err)
	}
}
