package main

import "github.com/skolldire/go-engine/aws/verifiedpermissions"

func main() {
	if err := (verifiedpermissions.Config{PolicyStoreID: "example"}).Validate(); err != nil {
		panic(err)
	}
}
