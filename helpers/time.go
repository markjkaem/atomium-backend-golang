package helpers

import (
	"fmt"
	"strconv"
	"strings"
)

// Function to convert time string (hh:mm:ss.mmm) to milliseconds
func TimeToMilliseconds(timeStr string) (int64, error) {
	parts := strings.Split(timeStr, ":")
	if len(parts) != 3 {
		return 0, fmt.Errorf("invalid time format: %s", timeStr)
	}

	// Extract hours, minutes, seconds, and milliseconds
	hours, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("error parsing hours: %v", err)
	}
	minutes, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("error parsing minutes: %v", err)
	}

	secondsAndMilliseconds := strings.Split(parts[2], ".")
	if len(secondsAndMilliseconds) != 2 {
		return 0, fmt.Errorf("invalid seconds.milliseconds format: %s", timeStr)
	}
	seconds, err := strconv.ParseInt(secondsAndMilliseconds[0], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("error parsing seconds: %v", err)
	}
	milliseconds, err := strconv.ParseInt(secondsAndMilliseconds[1], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("error parsing milliseconds: %v", err)
	}

	// Calculate total milliseconds
	totalMilliseconds := hours*3600000 + minutes*60000 + seconds*1000 + milliseconds
	return totalMilliseconds, nil
}

// Function to convert milliseconds to time string (hh:mm:ss.mmm)
func millisecondsToTime(milliseconds int64) string {
	hours := milliseconds / 3600000
	milliseconds %= 3600000
	minutes := milliseconds / 60000
	milliseconds %= 60000
	seconds := milliseconds / 1000
	milliseconds %= 1000

	return fmt.Sprintf("%02d:%02d:%02d.%03d", hours, minutes, seconds, milliseconds)
}
