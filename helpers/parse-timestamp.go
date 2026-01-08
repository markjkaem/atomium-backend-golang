package helpers

import (
	"fmt"
	"strings"
)

func ParseTimestamp(ts string) (int, error) {
	parts := strings.Split(ts, ":")
	if len(parts) != 3 {
		return 0, fmt.Errorf("invalid timestamp format")
	}

	hours := ParseTimePart(parts[0])
	minutes := ParseTimePart(parts[1])
	secondsParts := strings.Split(parts[2], ",")
	seconds := ParseTimePart(secondsParts[0])
	milliseconds := ParseTimePart(secondsParts[1])

	return hours*3600 + minutes*60 + seconds + milliseconds/1000, nil
}
