package utils

import (
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"
)

func GenerateScore() string {
	rand.Seed(time.Now().UnixNano())

	// Generate a random number from an exponential distribution
	// to skew towards higher numbers.
	lambda := 1.2
	x := rand.ExpFloat64() / lambda

	// Scale x to the range [65, 99]
	score := int(x*34) + 65

	// Ensure score stays within [65, 99] range
	if score < 65 {
		score = 65
	} else if score > 99 {
		score = 99
	}

	// Convert score to string
	scoreString := strconv.Itoa(score)

	return scoreString
}

func GenerateDescription(txtPath string) string {
	if txtPath == "" {
		return "Currently no description available"
	}
	// Read the contents of the file
	content, err := os.ReadFile(txtPath)
	if err != nil {
		return "Error reading file"
	}

	// Convert []byte to string
	text := string(content)

	// Trim leading and trailing whitespace
	text = strings.TrimSpace(text)

	// Split the text into lines
	lines := strings.Split(text, "\n")

	// Take the first few lines as the description
	const maxLines = 3
	var description strings.Builder
	for i, line := range lines {
		if i >= maxLines {
			break
		}
		description.WriteString(line)
		description.WriteString("\n")
	}

	return description.String()
}
