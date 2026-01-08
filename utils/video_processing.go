package utils

import (
	"bytes"
	"fmt"
	"hokuspokusai/helpers"
	"log"
	"math"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

func GenerateVideoClipsFromMp4(filepath string, srtFilePath string, amount int, length int, humansFilePath string, faceDitection bool) ([]string, error) {

	lengthString := helpers.GetCorrectVideoLengthString(length)

	client, err := GetOpenAiClient()
	if err != nil {
		log.Fatal("Cannot connect with openai")
	}

	srtData, err := os.ReadFile(srtFilePath)
	if err != nil {
		log.Fatal("Cannot read the SRT file:", err)
	}
	prompt := fmt.Sprintf(`
    Here is an SRT file content from a video:
    %s

    Please identify the best %d clips based on the content of the subtitles. Provide the start and end timestamps of each clip in the exact format:
    - Start: HH:MM:SS,SSS
    - End: HH:MM:SS,SSS
    Ensure each clip is at least between %s seconds long.
    Do not include any other text in the response.
    `, string(srtData), amount, lengthString)

	data, err := GenerateGPT4o(prompt, client)
	if err != nil {
		fmt.Println("Error generating clips with GPT-4:", err)
		return nil, err
	}

	timestamps := ExtractTimestampsFromGPT4Output(data)

	for _, ts := range timestamps {
		fmt.Printf("Start: %s, End: %s\n", ts[0], ts[1])
	}

	clipPaths := make([]string, len(timestamps))
	for i, ts := range timestamps {
		start := ts[0]
		end := ts[1]

		startFFmpeg := strings.Replace(start, ",", ".", 1)
		endFFmpeg := strings.Replace(end, ",", ".", 1)
		fmt.Println(startFFmpeg, endFFmpeg)

		if startFFmpeg == "" || endFFmpeg == "" {
			return nil, fmt.Errorf("empty start or end timestamp provided")
		}

		outputPath := fmt.Sprintf("clip_%d.mp4", i+1)

		clip_cutPath, err := getCutClip(filepath, startFFmpeg, endFFmpeg)
		if err != nil {
			log.Fatal(err)
		}

		err = ExtractAndCropVideo(filepath, startFFmpeg, endFFmpeg, outputPath, clip_cutPath, humansFilePath, faceDitection)
		if err != nil {
			return nil, fmt.Errorf("error cutting video at %s to %s: %v", startFFmpeg, endFFmpeg, err)
		}

		clipPaths[i] = outputPath // clip_1.mp4

	}
	fmt.Println(clipPaths)
	return clipPaths, nil
}

func getCutClip(filepath string, startFFmpeg string, endFFmpeg string) (string, error) {
	fmt.Println("Extract and crop video shorter")
	clip_cutPath := "clip_cut.mp4"
	cmdArgs := []string{
		"-y", // Overwrite output files without asking
		"-i", filepath,
		"-ss", startFFmpeg, // start of the video clip
		"-to", endFFmpeg, // end of the video clip
		"-preset", "medium", // Use ultrafast preset for encoding
		clip_cutPath, // finished clip
	}
	cmd := exec.Command("ffmpeg", cmdArgs...)

	var stderr bytes.Buffer
	cmd.Stdout = os.Stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		fmt.Printf("Error executing ffmpeg command: %v\n", err)
		fmt.Printf("FFmpeg stderr: %s\n", stderr.String())
		return "", fmt.Errorf("error cutting video at %s to %s: %v", startFFmpeg, endFFmpeg, err)
	}
	return clip_cutPath, nil
}

func addFaceDitection(clip_cutPath string, humansFilePath string, outputPath string) error {
	scriptPath := "face_detection.py"
	// Replace with your Python script path
	args := []string{clip_cutPath, humansFilePath} // Replace with your actual arguments

	err := RunPythonScript(scriptPath, args)
	if err != nil {
		log.Fatalf("Failed to run Python script: %v", err)
	}
	// Replace "humans.txt" with the path to your file if it's in a different location.
	frameXMap, err := ReadFramesAndXValues(humansFilePath)
	if err != nil {
		log.Fatal(err)
	}
	// Sort frames based on their indices
	var frames []int
	for frame := range frameXMap {
		frames = append(frames, frame)
	}
	sort.Ints(frames)

	// Loop over each frame and make subclips
	for i := 0; i < len(frames); i++ {
		currentFrame := frames[i]
		x := frameXMap[currentFrame]
		var nextFrame int
		var startTime float64
		var endTime float64

		if i+1 < len(frames) {
			nextFrame = frames[i+1]
		} else {
			nextFrame = currentFrame + 120
		}
		duration := float64(nextFrame-currentFrame) / 25.0
		if duration <= 0 {
			duration = 0.05
		}
		startTime = roundToOneDecimal(float64(currentFrame) / 25.0)
		endTime = roundToOneDecimal(startTime + duration)
		fmt.Println(startTime, endTime)

		// Add ffmpeg command to create subclip
		subclipPath := fmt.Sprintf("subclip_%d.mp4", i)
		subclipArgs := []string{
			"-y", "-i", clip_cutPath,
			"-ss", fmt.Sprintf("%f", startTime), // Example start time (seconds)
			"-to", fmt.Sprintf("%f", endTime), // Example duration (seconds)
			"-vf", fmt.Sprintf("crop=ih*9/16:ih:%d:0,scale=540:960", x),
			"-preset", "ultrafast",
			"-b:v", "500k",
			"-f", "mp4", "-strict", "-2",
			"-movflags", "faststart",
			subclipPath,
		}

		// Execute ffmpeg command to create subclip
		if err := runFFmpegCommand(subclipArgs); err != nil {
			return fmt.Errorf("error running ffmpeg for subclip %d: %v", i, err)
		}
	}

	// Create a list of concatenated files for ffmpeg
	concatFilePath := "concat.txt"
	if err := createConcatList(concatFilePath, len(frames)); err != nil {
		return fmt.Errorf("error creating concat list: %v", err)
	}

	// Combine all subclips into a single video using the concat demuxer
	concatArgs := []string{"-y", "-f", "concat", "-safe", "0", "-i", concatFilePath, "-c", "copy", outputPath}
	// Execute ffmpeg command to concatenate subclips
	if err := runFFmpegCommand(concatArgs); err != nil {
		return fmt.Errorf("error running ffmpeg for concatenation: %v", err)
	}

	// Clean up temporary files (optional)
	cleanupTempFiles(len(frames))
	return nil
}

func ExtractAndCropVideo(filepath, startFFmpeg, endFFmpeg, outputPath string, clip_cutPath string, humansFilePath string, faceDitection bool) error {

	if faceDitection {
		addFaceDitection(clip_cutPath, humansFilePath, outputPath)
	} else {
		// Add ffmpeg command to create subclip

		args := []string{
			"-y", "-i", clip_cutPath,
			"-vf", "crop=ih*9/16:ih:(iw-ih*9/16)/2:0,scale=540:960",
			"-preset", "ultrafast",
			"-b:v", "500k",
			"-f", "mp4", "-strict", "-2",
			outputPath,
		}
		// Execute ffmpeg command to create subclip
		if err := runFFmpegCommand(args); err != nil {
			log.Fatal(err)
		}
	}

	return nil
}

func ExtractTimestampsFromGPT4Output(data string) [][2]string {
	var timestamps [][2]string

	pattern := `- Start: (\d{2}:\d{2}:\d{2},\d{3})\s+- End: (\d{2}:\d{2}:\d{2},\d{3})`
	re := regexp.MustCompile(pattern)
	matches := re.FindAllStringSubmatch(data, -1)

	for _, match := range matches {
		start := match[1]
		end := match[2]

		startTime, err := parseTimestamp(start)
		if err != nil {
			continue
		}
		endTime, err := parseTimestamp(end)
		if err != nil {
			continue
		}

		if endTime-startTime < 20 {
			endTime = startTime + 20
		}

		start = helpers.FormatTimestamp(startTime)
		end = helpers.FormatTimestamp(endTime)

		timestamps = append(timestamps, [2]string{start, end})
	}

	return timestamps
}

func parseTimestamp(ts string) (int, error) {
	parts := strings.Split(ts, ":")
	if len(parts) != 3 {
		return 0, fmt.Errorf("invalid timestamp format")
	}

	hours := helpers.ParseTimePart(parts[0])
	minutes := helpers.ParseTimePart(parts[1])
	secondsParts := strings.Split(parts[2], ",")
	seconds := helpers.ParseTimePart(secondsParts[0])
	milliseconds := helpers.ParseTimePart(secondsParts[1])

	return hours*3600 + minutes*60 + seconds + milliseconds/1000, nil
}

func roundToOneDecimal(num float64) float64 {
	return math.Round(num*10) / 10
}

func RunPythonScript(scriptPath string, args []string) error {
	// Combine the script path with the args
	pythonPath := "/app/venv/bin/python3"
	cmdArgs := append([]string{scriptPath}, args...)

	var cmd *exec.Cmd
	// Create the command
	if os.Getenv("GO_ENV") == "production" {
		cmd = exec.Command(pythonPath, cmdArgs...)
	} else {
		cmd = exec.Command("py", cmdArgs...)
	}

	// Get the combined output (stdout and stderr) of the command
	output, err := cmd.CombinedOutput()
	fmt.Println(output)
	if err != nil {
		return fmt.Errorf("error running Python script: %v\nOutput: %s", err, output)
	}

	// Print the output
	fmt.Printf("Output: %s\n", output)
	return nil
}

func ReadFramesAndXValues(filePath string) (map[int]int, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(content), "\n")
	frameXMap := make(map[int]int)
	re := regexp.MustCompile(`Frame (\d+): \(x: (\d+)\)`)

	for _, line := range lines {
		matches := re.FindStringSubmatch(line)
		if len(matches) == 3 {
			frame, err := strconv.Atoi(matches[1])
			if err != nil {
				return nil, err
			}
			x, err := strconv.Atoi(matches[2])
			if err != nil {
				return nil, err
			}
			frameXMap[frame] = x
		}
	}

	return frameXMap, nil
}

// Function to run an ffmpeg command
func runFFmpegCommand(args []string) error {
	cmd := exec.Command("ffmpeg", args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("ffmpeg command error: %v, stderr: %s", err, stderr.String())
	}
	return nil
}

// Function to create a list of concatenated files for ffmpeg
func createConcatList(filepath string, num int) error {
	file, err := os.Create(filepath)
	if err != nil {
		return fmt.Errorf("error creating concat file: %v", err)
	}
	defer file.Close()

	for i := 0; i < num; i++ {
		_, err := file.WriteString(fmt.Sprintf("file 'subclip_%d.mp4'\n", i))
		if err != nil {
			return fmt.Errorf("error writing to concat file: %v", err)
		}
	}

	return nil
}

// Function to clean up temporary subclip files
func cleanupTempFiles(num int) {
	for i := 0; i < num; i++ {
		filename := fmt.Sprintf("subclip_%d.mp4", i)
		if err := os.Remove(filename); err != nil {
			fmt.Printf("Error removing temp file %s: %v\n", filename, err)
		}
	}
}
