// Package ai manages the connection to the Gemini LLM and handles embedding generation.
package ai

import (
	"context"
	"fmt"
	"os"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

type Service struct {
	client *genai.Client
	model  *genai.EmbeddingModel
}

func NewService(ctx context.Context) (*Service, error) {
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("GEMINI_API_KEY not set")
	}

	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return nil, err
	}

	model := client.EmbeddingModel("text-embedding-004")
	return &Service{client: client, model: model}, nil
}

func (s *Service) EmbedString(ctx context.Context, text string) ([]float32, error) {
	res, err := s.model.EmbedContent(ctx, genai.Text(text))
	if err != nil {
		return nil, err
	}

	if res.Embedding == nil || len(res.Embedding.Values) == 0 {
		return nil, fmt.Errorf("no embedding returned")
	}

	return res.Embedding.Values, nil
}

func (s *Service) Close() {
	s.client.Close()
}
