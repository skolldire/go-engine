package main

import (
	"github.com/skolldire/go-engine/llm/openai"
	"log"
)

func main() {
	cfg := openai.DefaultConfig()
	cfg.Model = "support-model"
	cfg.Endpoint = "http://127.0.0.1:11434/v1/chat/completions"
	_, err := openai.New(cfg, openai.Dependencies{})
	if err != nil {
		log.Fatal(err)
	}
}
