package utils

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

func YoutubeStatus() error {
	url := "https://www.youtube.com/watch?v=QDpeSajM9EM&t=1s"

	tempDir, err := os.MkdirTemp("", "youtube_dl")
	if err != nil {
		return fmt.Errorf("error creating temporary directory: %w", err)
	}
	defer os.RemoveAll(tempDir) // Clean up

	// Download the video and extract the audio using yt-dlp
	outputFileTemplate := filepath.Join(tempDir, "%(title)s.%(ext)s")
	cmd := exec.Command("yt-dlp", "-x", "--audio-format", "mp3", "-o", outputFileTemplate, url)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("error downloading video: %w, output: %s", err, string(output))
	}

	return nil
}

func YoutubeLinkToMp3(url string) (string, error) {
	tempDir, err := os.MkdirTemp("", "youtube_dl")
	if err != nil {
		return "", fmt.Errorf("error creating temporary directory: %w", err)
	}
	defer os.RemoveAll(tempDir) // Clean up

	// Download the video and extract the audio using yt-dlp
	outputFileTemplate := filepath.Join(tempDir, "%(title)s.%(ext)s")
	cmd := exec.Command("yt-dlp", "-x", "--audio-format", "mp3", "-o", outputFileTemplate, url)
	if output, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("error downloading video: %w, output: %s", err, string(output))
	}

	// Find the downloaded mp3 file
	files, err := os.ReadDir(tempDir)
	if err != nil {
		return "", fmt.Errorf("error reading temporary directory: %w", err)
	}

	var mp3File string
	for _, file := range files {
		if strings.HasSuffix(file.Name(), ".mp3") {
			mp3File = file.Name()
			break
		}
	}

	if mp3File == "" {
		return "", errors.New("no MP3 file found in the temporary directory")
	}

	// Define the destination path for the MP3 file
	destPath := filepath.Join(".", formatTitle(strings.TrimSuffix(mp3File, filepath.Ext(mp3File)))+".mp3")

	// Move the MP3 file to the destination
	if err := os.Rename(filepath.Join(tempDir, mp3File), destPath); err != nil {
		return "", fmt.Errorf("error moving MP3 file: %w", err)
	}

	return destPath, nil
}

func formatTitle(title string) string {
	// Remove special characters except for dash (-) and underscore (_)
	reg := regexp.MustCompile("[^a-zA-Z0-9-_ ]+")
	processedTitle := reg.ReplaceAllString(title, "")

	// Replace spaces with underscores
	processedTitle = strings.ReplaceAll(processedTitle, " ", "_")

	return processedTitle
}

func YoutubeLinkToMp4Mp3(url string) (string, string, error) {
	tempDir, err := os.MkdirTemp("", "youtube_dl")
	if err != nil {
		return "", "", fmt.Errorf("error creating temporary directory: %w", err)
	}
	defer os.RemoveAll(tempDir) // Clean up

	// Download the video as MP4 using yt-dlp
	outputFileTemplate := filepath.Join(tempDir, "%(title)s.%(ext)s")
	cmd := exec.Command("yt-dlp", "-f", "mp4", "-o", outputFileTemplate, url)
	if output, err := cmd.CombinedOutput(); err != nil {
		return "", "", fmt.Errorf("error downloading video: %w, output: %s", err, string(output))
	}

	// Find the downloaded mp4 file
	files, err := os.ReadDir(tempDir)
	if err != nil {
		return "", "", fmt.Errorf("error reading temporary directory: %w", err)
	}

	var mp4File string
	for _, file := range files {
		if strings.HasSuffix(file.Name(), ".mp4") {
			mp4File = file.Name()
			break
		}
	}

	if mp4File == "" {
		return "", "", errors.New("no MP4 file found in the temporary directory")
	}

	// Get the title from the filename
	title := strings.TrimSuffix(mp4File, filepath.Ext(mp4File))
	formattedTitle := formatTitle(title)

	// Define the destination path for the MP4 file
	mp4DestPath := filepath.Join(".", formattedTitle+".mp4")

	// Move the MP4 file to the destination
	if err := os.Rename(filepath.Join(tempDir, mp4File), mp4DestPath); err != nil {
		return "", "", fmt.Errorf("error moving MP4 file: %w", err)
	}

	// Convert the MP4 file to MP3 using ffmpeg
	mp3DestPath := filepath.Join(".", formattedTitle+".mp3")
	cmd = exec.Command("ffmpeg", "-i", mp4DestPath, "-q:a", "0", "-map", "a", mp3DestPath)
	if output, err := cmd.CombinedOutput(); err != nil {
		return "", "", fmt.Errorf("error converting MP4 to MP3: %w, output: %s", err, string(output))
	}

	return mp4DestPath, mp3DestPath, nil
}
