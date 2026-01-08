package utils

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	openai "github.com/sashabaranov/go-openai"
)

func GenerateSRT(filepath string, client *openai.Client, format openai.TranscriptionTimestampGranularity, outputType openai.AudioResponseFormat) (string, error) {

	fmt.Println("Generating srt file")
	fmt.Println(filepath)
	file, err := os.Open(filepath)
	fmt.Println(file)
	if err != nil {
		return "", fmt.Errorf("failed to open file: %v", err)
	}
	defer file.Close()

	resp, err := client.CreateTranscription(
		context.Background(),
		openai.AudioRequest{
			FilePath:               filepath,
			Model:                  openai.Whisper1,
			TimestampGranularities: []openai.TranscriptionTimestampGranularity{format},
			Format:                 outputType,
		},
	)
	if err != nil {
		return "", fmt.Errorf("transcription error: %v", err)
	}

	filepath = strings.TrimSuffix(filepath, ".mp3")
	filepath = strings.TrimSuffix(filepath, ".mp4")
	outputFilePath := filepath + ".srt"
	fmt.Println(outputFilePath)
	err = os.WriteFile(outputFilePath, []byte(resp.Text), 0644)
	if err != nil {
		return "", fmt.Errorf("failed to write SRT file: %v", err)
	}

	return outputFilePath, nil
}

func GenerateJSON(filepath string, client *openai.Client, format openai.TranscriptionTimestampGranularity) (string, error) {
	fmt.Println("Generating JSON file")
	fmt.Println(filepath)
	file, err := os.Open(filepath)
	if err != nil {
		return "", fmt.Errorf("failed to open file: %v", err)
	}
	defer file.Close()

	resp, err := client.CreateTranscription(
		context.Background(),
		openai.AudioRequest{
			FilePath:               filepath,
			Model:                  openai.Whisper1,
			TimestampGranularities: []openai.TranscriptionTimestampGranularity{format},
			Format:                 "verbose_json",
		},
	)
	if err != nil {
		return "", fmt.Errorf("transcription error: %v", err)
	}

	filepath = strings.TrimSuffix(filepath, ".mp3")
	filepath = strings.TrimSuffix(filepath, ".mp4")
	outputFilePath := filepath + ".json"
	fmt.Println(outputFilePath)

	// Serialize the response to JSON format
	jsonData, err := json.MarshalIndent(resp, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal response to JSON: %v", err)
	}

	// Write the JSON data to the file
	err = os.WriteFile(outputFilePath, jsonData, 0644)
	if err != nil {
		return "", fmt.Errorf("failed to write JSON file: %v", err)
	}

	return outputFilePath, nil
}
