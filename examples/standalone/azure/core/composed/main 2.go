package main

import (
	"context"
	"log"
	"os"

	azure "github.com/skolldire/go-engine/azure/core"
	"github.com/skolldire/go-engine/llm"
	"github.com/skolldire/go-engine/llm/openai"
)

func main() {
	endpoint, deployment := os.Getenv("AZURE_OPENAI_ENDPOINT"), os.Getenv("AZURE_OPENAI_DEPLOYMENT")
	if endpoint == "" || deployment == "" {
		return
	}
	cfg := azure.DefaultConfig()
	cfg.Mode = azure.ManagedIdentity
	cfg.ClientID = os.Getenv("AZURE_CLIENT_ID")
	session, err := azure.New(cfg, azure.Dependencies{})
	if err != nil {
		log.Fatal(err)
	}
	client, err := openChat(session, endpoint, deployment, openai.Dependencies{})
	if err != nil {
		log.Fatal(err)
	}
	reply, err := client.Chat(context.Background(), llm.ChatRequest{
		Messages: []llm.Message{{Role: llm.RoleUser, Text: "Reply with a short greeting."}},
	})
	if err != nil {
		log.Fatal(err)
	}
	log.Print(reply.Text)
}

func openChat(session *azure.Session, endpoint, model string, deps openai.Dependencies) (*openai.Client, error) {
	tokens, err := session.TokenSource(azure.CognitiveServicesScope)
	if err != nil {
		return nil, err
	}
	cfg := openai.DefaultConfig()
	cfg.Endpoint, cfg.Model = endpoint, model
	deps.Credentials = tokens
	return openai.New(cfg, deps)
}
