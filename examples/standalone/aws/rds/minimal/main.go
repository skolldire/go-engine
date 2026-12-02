package main

import "github.com/skolldire/go-engine/aws/rds"

func main() {
	cfg := rds.DefaultConfig()
	cfg.Host, cfg.Username = "orders.example.us-east-1.rds.amazonaws.com", "app_user"
	if err := cfg.Validate(); err != nil {
		panic(err)
	}
}
