package main

import (
	"context"
	"fmt"
	"log"

	"github.com/mmarchesotti/docuchat/lib/ai"
	"github.com/mmarchesotti/docuchat/lib/store"
)

func main() {
	ctx := context.Background()

	aiService, err := ai.NewService(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer aiService.Close()

	vStore := store.NewVectorStore()

	// Simulate "Ingestion" (Adding Data)
	knowledgeBase := []string{
		"Go is a statically typed, compiled programming language designed at Google.",
		"React is a free and open-source front-end JavaScript library for building user interfaces.",
		"Arch Linux is an independently developed, x86-64 general-purpose Linux distribution.",
	}

	fmt.Println("--- Ingesting Documents ---")
	for i, text := range knowledgeBase {
		vec, err := aiService.EmbedString(ctx, text)
		if err != nil {
			log.Printf("Error embedding: %v", err)
			continue
		}
		vStore.Add(store.Document{
			ID:      fmt.Sprintf("doc-%d", i),
			Content: text,
			Vector:  vec,
		})
		fmt.Printf("Indexed: %s...\n", text[:20])
	}

	// Simulate "Retrieval" (Searching)
	query := "What is a good linux distro?"
	fmt.Printf("\n--- Query: %s ---\n", query)

	queryVec, _ := aiService.EmbedString(ctx, query)
	results := vStore.Search(queryVec, 1)

	if len(results) > 0 {
		fmt.Printf("Best Match: %s\n", results[0].Content)
	} else {
		fmt.Println("No match found.")
	}
}
