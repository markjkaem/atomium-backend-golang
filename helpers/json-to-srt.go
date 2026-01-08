package helpers

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type Word struct {
	Word  string  `json:"word"`
	Start float64 `json:"start"`
	End   float64 `json:"end"`
}

type Transcription struct {
	Words []Word `json:"words"`
}

func formatTime(seconds float64) string {
	hours := int(seconds) / 3600
	minutes := (int(seconds) % 3600) / 60
	secs := int(seconds) % 60
	millis := int((seconds - float64(int(seconds))) * 1000)
	return fmt.Sprintf("%02d:%02d:%02d,%03d", hours, minutes, secs, millis)
}

func ConvertJSONToSRT(jsonPath string) (string, error) {
	jsonFile, err := os.Open(jsonPath)
	if err != nil {
		return "", fmt.Errorf("error opening JSON file: %v", err)
	}
	defer jsonFile.Close()

	var transcription Transcription
	decoder := json.NewDecoder(jsonFile)
	if err := decoder.Decode(&transcription); err != nil {
		return "", fmt.Errorf("error decoding JSON file: %v", err)
	}

	srtPath := strings.TrimSuffix(jsonPath, ".json") + ".srt"
	srtFile, err := os.Create(srtPath)
	if err != nil {
		return "", fmt.Errorf("error creating SRT file: %v", err)
	}
	defer srtFile.Close()

	for i, word := range transcription.Words {
		start := formatTime(word.Start)
		end := formatTime(word.End)
		srtFile.WriteString(fmt.Sprintf("%d\n%s --> %s\n%s\n\n", i+1, start, end, word.Word))
	}

	return srtPath, nil
}
