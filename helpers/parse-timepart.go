package helpers

import "strconv"

func ParseTimePart(part string) int {
	value, _ := strconv.Atoi(part)
	return value
}
