package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
)

// HTTPClient interface to abstract the HTTP client
type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}

// EnvLoader interface to abstract environment variable loading
type EnvLoader interface {
	Load() error
	Get(key string) string
}

// DefaultHTTPClient to use the default http.Client
type DefaultHTTPClient struct{}

// Do method implementation for DefaultHTTPClient
func (c *DefaultHTTPClient) Do(req *http.Request) (*http.Response, error) {
	client := &http.Client{}
	return client.Do(req)
}

// DefaultEnvLoader to use the default os package and godotenv
type DefaultEnvLoader struct{}

// Load method implementation for DefaultEnvLoader
func (e *DefaultEnvLoader) Load() error {
	return godotenv.Load()
}

// Get method implementation for DefaultEnvLoader
func (e *DefaultEnvLoader) Get(key string) string {
	loadEnvironment()
	return os.Getenv(key)
}

// ImageService to handle image generation and retrieval
type ImageService struct {
	httpClient HTTPClient
	envLoader  EnvLoader
}

// NewImageService constructor for ImageService
func NewImageService(httpClient HTTPClient, envLoader EnvLoader) *ImageService {
	return &ImageService{httpClient: httpClient, envLoader: envLoader}
}

// GenerateImage generates an image based on the provided prompt
func (s *ImageService) GenerateImage(prompt string) (string, error) {
	env := s.envLoader.Get("GO_ENV")
	if env != "production" {
		if err := s.envLoader.Load(); err != nil {
			log.Println("Warning: Error loading .env file, continuing with system environment variables")
		}
	}
	apiKey := s.envLoader.Get("PRODIA_API_KEY")
	url := "https://api.prodia.com/v1/sd/generate"

	payload := map[string]interface{}{
		"width":  540,
		"height": 960,
		"prompt": prompt,
		"model":  "Realistic_Vision_V5.0.safetensors [614d1063]",
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}

	req.Header.Set("accept", "application/json")
	req.Header.Set("content-type", "application/json")
	req.Header.Set("X-Prodia-Key", apiKey)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var job map[string]interface{}
	err = json.Unmarshal(body, &job)
	if err != nil {
		return "", err
	}

	jobID, ok := job["job"].(string)
	if !ok {
		return "", fmt.Errorf("unable to parse job ID")
	}

	return jobID, nil
}

// GetImage retrieves the image URL based on the job ID
func (s *ImageService) GetImage(id string) (string, error) {
	env := s.envLoader.Get("GO_ENV")
	if env != "production" {
		if err := s.envLoader.Load(); err != nil {
			log.Println("Warning: Error loading .env file, continuing with system environment variables")
		}
	}
	apiKey := s.envLoader.Get("PRODIA_API_KEY")
	url := fmt.Sprintf("https://api.prodia.com/v1/job/%s", id)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", err
	}

	req.Header.Set("accept", "application/json")
	req.Header.Set("X-Prodia-Key", apiKey)

	for {
		resp, err := s.httpClient.Do(req)
		if err != nil {
			return "", err
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return "", err
		}

		var result map[string]interface{}
		err = json.Unmarshal(body, &result)
		if err != nil {
			return "", err
		}

		status, ok := result["status"].(string)
		if !ok {
			return "", fmt.Errorf("unable to parse status")
		}

		switch status {
		case "generating", "queued":
			time.Sleep(2 * time.Second)
		default:
			imageUrl, ok := result["imageUrl"].(string)
			if !ok {
				return "", fmt.Errorf("unable to parse image URL")
			}

			return imageUrl, nil
		}
	}
}
