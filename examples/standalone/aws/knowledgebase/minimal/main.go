package main

import (
	"fmt"
	"github.com/skolldire/go-engine/aws/knowledgebase"
)

func main() { fmt.Println((knowledgebase.Config{ID: "ABCDEFGHIJ"}).Validate()) }
