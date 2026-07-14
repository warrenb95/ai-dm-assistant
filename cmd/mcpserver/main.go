package main

import (
	"context"
	"log"

	"github.com/warrenb95/ai-dm-assistant/mcpserver"
)

func main() {
	// client := anthropic.NewClient()
	ctx := context.Background()

	if err := mcpserver.RunServer(ctx); err != nil {
		log.Fatal(err)
	}
}
