package utils

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/kurin/blazer/b2"
)

// BlobStorage defines methods for interacting with cloud storage
type BlobStorage interface {
	UploadToBlobStorage(videoPath string, title string, userID string, ytUrl string, Score string, Description string) error
}

// BackblazeB2Storage implements BlobStorage interface for Backblaze B2 Cloud Storage
type BackblazeB2Storage struct {
	AccountID  string
	AppKey     string
	BucketName string
}

// NewBackblazeB2Storage creates a new instance of BackblazeB2Storage
func NewBackblazeB2Storage(accountID, appKey, bucketName string) *BackblazeB2Storage {
	return &BackblazeB2Storage{
		AccountID:  accountID,
		AppKey:     appKey,
		BucketName: bucketName,
	}
}

// gets the correct id from the genisis youtube url
func getYoutubeVideoID(ytUrl string) string {
	// Split the URL by "?v="
	parts := strings.Split(ytUrl, "?v=")

	// Ensure there are at least two parts
	if len(parts) < 2 {
		return ""
	}

	// Get the part after "?v="
	videoIDPart := parts[1]

	// Split by "&" to ignore any additional parameters
	videoID := strings.Split(videoIDPart, "&")[0]

	return videoID
}

// UploadToBlobStorage uploads a video to Backblaze B2 Cloud Storage
func (b2s *BackblazeB2Storage) UploadToBlobStorage(videoPath string, title string, userID string, ytUrl string, Score string, Description string) error {
	ctx := context.Background()

	client, err := b2.NewClient(ctx, b2s.AccountID, b2s.AppKey)
	if err != nil {
		return fmt.Errorf("failed to create Backblaze B2 client: %v", err)
	}

	metadata := map[string]string{
		"Score":       Score,
		"Description": Description,
		// Add more key-value pairs as needed
	}

	bucket, err := client.Bucket(ctx, b2s.BucketName)
	if err != nil {
		return fmt.Errorf("failed to get bucket: %v", err)
	}

	file, err := os.Open(videoPath)
	if err != nil {
		return fmt.Errorf("failed to open video file: %v", err)
	}
	defer file.Close()
	YtVideoId := getYoutubeVideoID(ytUrl)

	fmt.Println(YtVideoId)
	objectName := fmt.Sprintf("%s/%s/%s", userID, YtVideoId, title) // Using userID as prefix
	writer := bucket.Object(objectName).NewWriter(ctx).WithAttrs(&b2.Attrs{
		ContentType: "video/mp4",
		Info:        metadata,
	})

	if _, err := io.Copy(writer, file); err != nil {
		return fmt.Errorf("failed to upload video to Backblaze B2: %v", err)
	}

	if err := writer.Close(); err != nil {
		return fmt.Errorf("failed to close writer: %v", err)
	}

	fmt.Printf("Video uploaded successfully to Backblaze B2 in folder '%s'\n", userID)

	return nil
}

// UploadToCloud uploads a video to the cloud storage using the provided storage implementation
func UploadToCloud(c *fiber.Ctx, storage BlobStorage, videoPath string, title string, userID string, ytUrl string, Score string, Description string) error {
	err := storage.UploadToBlobStorage(videoPath, title, userID, ytUrl, Score, Description)
	if err != nil {
		return c.Status(http.StatusInternalServerError).SendString(fmt.Sprintf("Failed to upload video to cloud storage: %v", err))
	}

	return c.SendString("Video uploaded successfully to cloud storage")
}
