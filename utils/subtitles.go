package utils

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func AddSubtitlesToMp4(srtPath string, mp4Path string, style string) (string, error) {
	// Get absolute paths

	clipName := strings.TrimSuffix(filepath.Base(mp4Path), filepath.Ext(mp4Path))
	outputPath := "st_" + clipName + ".mp4"
	// Define the FFmpeg command arguments to add subtitles to the MP4 file
	cmdArgs := []string{
		"-y", // Overwrite output files without asking
		"-i", mp4Path,
		"-vf", fmt.Sprintf(style, srtPath),
		"-preset", "ultrafast", // Use ultrafast preset for encoding
		"-b:v", "500k", // Set video bitrate to 500k
		"-c:a", "copy",
		outputPath,
	}

	// Print the FFmpeg command for debugging purposes
	fmt.Println("Executing FFmpeg command:")
	fmt.Println("ffmpeg", strings.Join(cmdArgs, " "))

	// Create and run the FFmpeg command
	cmd := exec.Command("ffmpeg", cmdArgs...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err := cmd.Run()
	if err != nil {
		return "", fmt.Errorf("error adding subtitles to video: %v", err)
	}

	// Return the path to the output file
	return outputPath, nil

}
