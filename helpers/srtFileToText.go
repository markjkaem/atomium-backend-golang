package helpers

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"
)

func FileToText(filePath string) (string, error) {
	// Open the SRT file
	data, err := os.Open(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to open file: %v", err)
	}
	defer data.Close()

	// Read the content of the SRT file and extract text
	scanner := bufio.NewScanner(data)
	var textLines []string
	for scanner.Scan() {
		line := scanner.Text()
		if len(line) == 0 {
			continue // Skip empty lines
		}
		// Check if the line contains a timestamp
		match, err := regexp.MatchString(`^\d+:\d+:\d+,\d+ --> \d+:\d+:\d+,\d+$`, line)
		if err != nil {
			return "", fmt.Errorf("error matching timestamp regex: %v", err)
		}
		if !match {
			textLines = append(textLines, line) // Add non-timestamp lines to textLines
		}
	}

	// Concatenate the text lines into a single string
	text := strings.Join(textLines, " ")

	return text, nil
}
