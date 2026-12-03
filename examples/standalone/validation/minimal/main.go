package main

import (
	"fmt"

	"github.com/skolldire/go-engine/validation"
)

func main() {
	fmt.Println(validation.Errors{{Path: "email", Rule: "required"}})
}
