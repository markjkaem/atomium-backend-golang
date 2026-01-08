package handlers

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"time"

	"github.com/faiface/beep/mp3"
)

// VideoRenderer defines methods for rendering videos
type VideoRenderer interface {
	RenderVideo(images []string) (string, error)
}

// DefaultVideoRenderer implements VideoRenderer interface
type DefaultVideoRenderer struct{}

func getMP3Duration(mp3Path string) (time.Duration, error) {
	file, err := os.Open(mp3Path)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	streamer, format, err := mp3.Decode(file)
	if err != nil {
		return 0, err
	}
	defer streamer.Close()

	duration := format.SampleRate.D(streamer.Len())
	return duration, nil
}

func GenerateVideo(voiceOverPath string, images []string, outputVideo string) {
	var localImages []string

	maxImages := 3
	if len(images) < maxImages {
		maxImages = len(images)
	}

	for i := 0; i < maxImages; i++ {
		localImagePath := fmt.Sprintf("image_%d.jpg", i)
		err := downloadImage(images[i], localImagePath)
		if err != nil {
			log.Fatal(err)
		}
		localImages = append(localImages, localImagePath)
	}

	// Get the duration of the MP3 file
	duration, err := getMP3Duration(voiceOverPath)
	if err != nil {
		log.Fatal(err)
	}

	// Calculate the duration for each image
	imageDuration := duration / time.Duration(maxImages)

	videoFiles := []string{}
	for i, image := range localImages {
		videoFile := fmt.Sprintf("video_%d.mp4", i)
		createVideoWithFadeAndZoom(image, videoFile, 0, int(imageDuration.Seconds()))
		videoFiles = append(videoFiles, videoFile)
	}

	concatenatedVideo := "concatenated_video.mp4"
	concatenateVideos(videoFiles, concatenatedVideo)

	musicPath := "audio/luminary.mp3"
	// Use the provided output filename
	addAudioToVideo(concatenatedVideo, musicPath, voiceOverPath, outputVideo)

	for _, videoFile := range videoFiles {
		os.Remove(videoFile)
	}
	os.Remove(concatenatedVideo)
	for _, image := range localImages {
		os.Remove(image)
	}

	// Remove old output videos
	removeOldOutputVideos(outputVideo)
}

func removeOldOutputVideos(currentOutput string) {
	i := 0
	for {
		fileName := fmt.Sprintf("output_%d.mp4", i)
		if _, err := os.Stat(fileName); os.IsNotExist(err) {
			break
		} else if fileName != currentOutput {
			os.Remove(fileName)
		}
		i++
	}
}

func downloadImage(url, filePath string) error {
	response, err := http.Get(url)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = io.Copy(file, response.Body)
	return err
}

func createVideoWithFadeAndZoom(image, outputVideo string, fadeInStart, fadeOutStart int) {
	zoomDuration := 5
	cmd := exec.Command("ffmpeg", "-loop", "1", "-i", image, "-vf",
		fmt.Sprintf("zoompan=z='min(zoom+0.0005,1.5)':d=%d,fade=t=in:st=%d:d=1,fade=t=out:st=%d:d=1,scale=540:960", zoomDuration*30, fadeInStart, fadeOutStart),
		"-t", fmt.Sprintf("%d", zoomDuration), "-pix_fmt", "yuv420p", "-c:v", "libx264", outputVideo)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err := cmd.Run()
	if err != nil {
		fmt.Println("Error creating video with fade and zoom effects:", err)
	}
}

func concatenateVideos(videoFiles []string, outputVideo string) {
	videoList := "videos.txt"
	f, err := os.Create(videoList)
	if err != nil {
		fmt.Println("Error creating video list file:", err)
		return
	}
	defer f.Close()

	for _, videoFile := range videoFiles {
		_, err = f.WriteString(fmt.Sprintf("file '%s'\n", videoFile))
		if err != nil {
			fmt.Println("Error writing to video list file:", err)
			return
		}
	}

	cmd := exec.Command("ffmpeg", "-f", "concat", "-safe", "0", "-i", videoList, "-c", "copy", outputVideo)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err = cmd.Run()
	if err != nil {
		fmt.Println("Error concatenating videos:", err)
	}

	os.Remove(videoList)
}

func addAudioToVideo(video, musicPath, voiceOverPath string, outputVideo string) {
	// Adjust the music volume
	adjustedMusic := "adjusted_music.mp3"
	cmdAdjustMusic := exec.Command("ffmpeg", "-i", musicPath, "-filter:a", "volume=0.5", adjustedMusic)
	cmdAdjustMusic.Stdout = os.Stdout
	cmdAdjustMusic.Stderr = os.Stderr

	err := cmdAdjustMusic.Run()
	if err != nil {
		fmt.Println("Error adjusting music volume:", err)
		return
	}

	// Adjust the voiceover volume
	adjustedVoiceOver := "adjusted_voiceover.mp3"
	cmdAdjustVoiceOver := exec.Command("ffmpeg", "-i", voiceOverPath, "-filter:a", "volume=0.5", adjustedVoiceOver)
	cmdAdjustVoiceOver.Stdout = os.Stdout
	cmdAdjustVoiceOver.Stderr = os.Stderr

	err = cmdAdjustVoiceOver.Run()
	if err != nil {
		fmt.Println("Error adjusting voiceover volume:", err)
		return
	}

	// Combine the adjusted music and voiceover
	combinedAudio := "combined_audio.mp3"
	cmdCombineAudio := exec.Command("ffmpeg", "-i", adjustedMusic, "-i", adjustedVoiceOver, "-filter_complex", "amix=inputs=2:duration=longest", combinedAudio)
	cmdCombineAudio.Stdout = os.Stdout
	cmdCombineAudio.Stderr = os.Stderr

	err = cmdCombineAudio.Run()
	if err != nil {
		fmt.Println("Error combining audio tracks:", err)
		return
	}

	// Add the combined audio to the video
	cmdAddAudio := exec.Command("ffmpeg", "-i", video, "-i", combinedAudio, "-c:v", "copy", "-c:a", "aac", "-strict", "-2", "-shortest", outputVideo)
	cmdAddAudio.Stdout = os.Stdout
	cmdAddAudio.Stderr = os.Stderr

	err = cmdAddAudio.Run()
	if err != nil {
		fmt.Println("Error adding audio to video:", err)
	}
}
