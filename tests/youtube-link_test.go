package main

import (
	"hokuspokusai/utils"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestYoutubeLinkToMp3(t *testing.T) {
	// Create a temporary directory for testing
	tempDir := os.TempDir()
	testDir := filepath.Join(tempDir, "test_youtube_dl")
	err := os.Mkdir(testDir, 0755)
	if err != nil {
		t.Fatalf("Error creating temporary directory: %v", err)
	}
	defer os.RemoveAll(testDir)

	// Define a test URL
	testURL := "https://www.youtube.com/watch?v=dQw4w9WgXcQ"

	// Mock the exec.Command function
	execCommand = func(command string, args ...string) *exec.Cmd {
		cs := []string{"-test.run=TestYtDLP", "--", command}
		cs = append(cs, args...)
		cmd := exec.Command(os.Args[0], cs...)
		cmd.Env = []string{"GO_WANT_HELPER_PROCESS=1"}
		return cmd
	}
	defer func() { execCommand = exec.Command }() // Reset the execCommand function after the test

	// Call the function
	mp3Path, err := utils.YoutubeLinkToMp3(testURL)
	if err != nil {
		t.Fatalf("Error converting YouTube link to MP3: %v", err)
	}

	// Check if the MP3 file was created
	if _, err := os.Stat(mp3Path); os.IsNotExist(err) {
		t.Fatalf("MP3 file does not exist at path: %s", mp3Path)
	}

	// Check if the MP3 file is valid (by checking its size)
	fileInfo, err := os.Stat(mp3Path)
	if err != nil {
		t.Fatalf("Error getting file info for MP3 file: %v", err)
	}
	if fileInfo.Size() == 0 {
		t.Fatalf("MP3 file is empty")
	}

	// Clean up (delete the MP3 file)
	err = os.Remove(mp3Path)
	if err != nil {
		t.Fatalf("Error removing MP3 file: %v", err)
	}
}

// Mocking the external dependency yt-dlp
var execCommand = exec.Command

func TestYtDLP(t *testing.T) {
	if os.Getenv("GO_WANT_HELPER_PROCESS") != "1" {
		return
	}
	os.Exit(0)
}
