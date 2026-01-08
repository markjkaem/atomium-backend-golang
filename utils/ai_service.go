package utils

import (
	"errors"
	"os"

	openai "github.com/sashabaranov/go-openai"
)

// AIService is an interface for AI operations
type AIService interface {
	GetOpenAiClient() (*openai.Client, error)
}

type aiService struct{}

func NewAIService() AIService {
	return &aiService{}
}

func (s *aiService) GetOpenAiClient() (*openai.Client, error) {
	apiKey := getOpenAIAPIKey()
	if apiKey == "" {
		return nil, errors.New("OpenAI API key is not set")
	}

	client := openai.NewClient(apiKey)
	return client, nil
}

func getOpenAIAPIKey() string {
	loadEnvironment()
	return os.Getenv("OPENAI_API_KEY")
}
