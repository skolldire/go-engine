package main

import "github.com/skolldire/go-engine/aws/textract"

func main() {
	cfg := textract.DefaultConfig()
	cfg.Bucket = "assembled-app-invoices"
	if err := cfg.Validate(); err != nil {
		panic(err)
	}
}
