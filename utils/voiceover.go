package utils

import (
	"fmt"
	"os"
	"os/exec"
)

func AddVoiceOverToMp4(mp3Path string, outputPath string) (string, error) {
	outputPathFinished := "fin_subtitles.mp4"

	// Step 1: Extract audio from original video file (if needed)
	extractAudioCmd := []string{
		"-i", outputPath,
		"-vn",          // Extract audio only
		"-c:a", "copy", // Copy audio codec
		"-y",             // Overwrite output file if it exists
		"temp_audio.aac", // Temporary audio file
	}
	cmd := exec.Command("ffmpeg", extractAudioCmd...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("error extracting audio: %v. ffmpeg output: %s", err, output)
	}

	// Step 2: Mix extracted audio with new MP3 file
	mixAudioCmd := []string{
		"-i", "temp_audio.aac", // Input temporary audio file
		"-i", mp3Path, // Input MP3 file (voice-over)
		"-filter_complex", "amix=inputs=2:duration=longest",
		"-c:a", "aac", // AAC audio codec
		"-strict", "experimental", // Needed for some ffmpeg versions
		"-shortest",        // Finish encoding when the shortest stream ends
		"-y",               // Overwrite output file if it exists
		outputPathFinished, // Output file path
	}
	cmd = exec.Command("ffmpeg", mixAudioCmd...)
	output, err = cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("error mixing audio: %v. ffmpeg output: %s", err, output)
	}

	// Cleanup temporary files
	if err := os.Remove("temp_audio.aac"); err != nil {
		fmt.Printf("warning: failed to remove temporary file %s: %v\n", "temp_audio.aac", err)
	}

	return outputPathFinished, nil
}
