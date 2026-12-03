package main

import (
	"fmt"

	"github.com/skolldire/go-engine/database/gorm"
)

func main() {
	cfg := gorm.DefaultConfig()
	if err := cfg.Validate(); err != nil {
		panic(err)
	}
	fmt.Println("GORM pool options are valid")
}
