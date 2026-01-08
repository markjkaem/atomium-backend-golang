package utils

import (
	"context"
	"fmt"
	"hokuspokusai/helpers"
	"io"
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
	openai "github.com/sashabaranov/go-openai"
)

func GetOpenAiClient() (*openai.Client, error) {
	loadEnvironment()
	env := os.Getenv("GO_ENV")
	if env != "production" {
		if err := godotenv.Load(); err != nil {
			log.Println("Warning: Error loading .env file, continuing with system environment variables")
		}
	}
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("OPENAI_API_KEY is not set in .env file")
	}
	client := openai.NewClient(apiKey)
	if client == nil {
		return nil, fmt.Errorf("cannot connect with OpenAI")
	}
	return client, nil
}

func GenerateGPT4o(prompt string, client *openai.Client) (string, error) {
	resp, err := client.CreateChatCompletion(
		context.Background(),
		openai.ChatCompletionRequest{
			Model: openai.GPT4o,
			Messages: []openai.ChatCompletionMessage{
				{
					Role:    openai.ChatMessageRoleUser,
					Content: prompt,
				},
			},
		},
	)

	if err != nil {
		return "", fmt.Errorf("ChatCompletion error: %v", err)
	}

	return resp.Choices[0].Message.Content, nil
}

func GenerateClipVoiceover(txtPath string, client *openai.Client) (string, error) {
	// Read the entire file contents
	bytes, err := os.ReadFile(txtPath)
	if err != nil {
		fmt.Println("Error reading file:", err)
		return "", nil
	}

	// Convert bytes to string
	text := string(bytes)
	prompt := "From my text, create a text of 15-40 seconds, don't ask follow up questions, just give the text, and make it sound so listeners won't stop listening, my text:" + text
	newText, err := GenerateGPT4o(prompt, client)
	if err != nil {
		log.Fatal(err)
	}

	res, err := client.CreateSpeech(
		context.Background(),
		openai.CreateSpeechRequest{
			Model:          openai.TTSModel1,
			Voice:          openai.VoiceOnyx,
			ResponseFormat: openai.SpeechResponseFormatMp3,
			Input:          newText,
		},
	)
	if err != nil {
		return "", fmt.Errorf("CreateSpeech error: %v", err)
	}
	defer res.Close() // Close the response body after reading

	// Read the audio content from the response body
	audioContent, err := io.ReadAll(res)
	if err != nil {
		return "", fmt.Errorf("error reading audio content: %v", err)
	}

	// Generate a unique filename for the MP3 file
	mp3FilePath := strings.TrimSuffix(txtPath, ".txt") + ".mp3"

	// Write the audio content to a file
	err = os.WriteFile(mp3FilePath, audioContent, 0644)
	if err != nil {
		return "", fmt.Errorf("error writing MP3 file: %v", err)
	}

	return mp3FilePath, nil
}
func GetTitle(file string) string {
	prompt := "Create a short title without emotes for a YouTube video from the following srt text, only give the title:\n" + file

	client, err := GetOpenAiClient()
	if err != nil {
		log.Fatal("Cannot connect with openai")
	}

	title, err := GenerateGPT4o(prompt, client)
	if err != nil {
		fmt.Println("Error generating title with GPT-4:", err)
		return ""
	}
	sanitized := helpers.SanitizeAndFormatString(title)

	return sanitized
}
