package main

import "github.com/skolldire/go-engine/aws/sts"

func main() {
	cfg := sts.Config{RoleARN: "arn:aws:iam::123456789012:role/orders-uploads"}
	if err := cfg.Validate(); err != nil {
		panic(err)
	}
}
