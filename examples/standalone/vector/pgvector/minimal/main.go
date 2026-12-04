package main

import (
	"fmt"
	"github.com/skolldire/go-engine/vector/pgvector"
)

func main() { cfg := pgvector.DefaultConfig(); cfg.Dimension = 3; fmt.Println(cfg.Validate()) }
