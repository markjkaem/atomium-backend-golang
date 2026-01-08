package helpers

import (
	"fmt"
	"os"
)

func DetermineOutputFileName() (string, error) {
	i := 0
	for {
		fileName := fmt.Sprintf("output_%d.mp4", i)
		if _, err := os.Stat(fileName); os.IsNotExist(err) {
			return fileName, nil
		}
		i++
	}
}
