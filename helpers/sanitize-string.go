package helpers

import (
	"strings"
	"unicode"
)

func SanitizeAndFormatString(input string) string {
	// Convert the string to lowercase
	lowercased := strings.ToLower(input)

	// Create a new string to store the sanitized output
	var sanitized strings.Builder

	// Iterate over each character in the lowercased string
	for i, char := range lowercased {
		// Check if the character is alphanumeric
		if unicode.IsLetter(char) || unicode.IsNumber(char) {
			// Append the character to the sanitized string
			sanitized.WriteRune(char)
		} else if unicode.IsSpace(char) {
			// Add underscore if the current character is a space
			// and if it is not the first character or not consecutive
			if i > 0 && sanitized.Len() > 0 && sanitized.String()[sanitized.Len()-1] != '_' {
				sanitized.WriteRune('_')
			}
		}
	}

	// Remove trailing underscore if it exists
	sanitizedString := sanitized.String()
	if len(sanitizedString) > 0 && sanitizedString[len(sanitizedString)-1] == '_' {
		sanitizedString = sanitizedString[:len(sanitizedString)-1]
	}

	// Return the sanitized and formatted string
	return sanitizedString
}
