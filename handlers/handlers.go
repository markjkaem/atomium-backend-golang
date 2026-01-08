package handlers

import (
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"strings"

	"hokuspokusai/helpers"
	"hokuspokusai/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
)

// Handler handles HTTP requests.
type Handler struct {
	mongoService utils.MongoService
	aiService    utils.AIService
	imageService *utils.ImageService
}

// NewHandler constructs a new Handler.
func NewHandler(mongoService utils.MongoService, aiService utils.AIService, imageService *utils.ImageService) *Handler {
	return &Handler{
		mongoService: mongoService,
		aiService:    aiService,
		imageService: imageService,
	}
}

func (h *Handler) CheckYoutubeStatus(c *fiber.Ctx) error {
	var requestData struct {
		UserID string `json:"userid"`
		ApiKey string `json:"apiKey"`
	}
	// check the request data
	if err := c.BodyParser(&requestData); err != nil {
		return c.Status(http.StatusBadRequest).SendString(err.Error())
	}
	// check the api key
	valid, err := h.mongoService.CheckApiKeyByUserID(requestData.UserID, requestData.ApiKey)
	if err != nil {
		return c.Status(http.StatusInternalServerError).SendString(fmt.Sprintf("Error validating API key: %v", err))
	} else if !valid {
		return c.Status(http.StatusUnauthorized).SendString("Invalid API key")
	}
	err = utils.YoutubeStatus()
	if err != nil {
		return c.SendStatus(http.StatusFailedDependency)
	}
	return nil
}

// GenerateImageHandler handles image generation requests.
func (h *Handler) GenerateImageHandler(c *fiber.Ctx) error {
	var requestData struct {
		Prompt string `json:"prompt"`
		UserID string `json:"userid"`
		ApiKey string `json:"apiKey"`
	}

	if err := c.BodyParser(&requestData); err != nil {
		return c.Status(http.StatusBadRequest).SendString(err.Error())
	}

	valid, err := h.mongoService.CheckApiKeyByUserID(requestData.UserID, requestData.ApiKey)
	if err != nil {
		return c.Status(http.StatusInternalServerError).SendString(fmt.Sprintf("Error validating API key: %v", err))
	} else if !valid {
		return c.Status(http.StatusUnauthorized).SendString("Invalid API key")
	}

	imageID, err := h.imageService.GenerateImage(requestData.Prompt)
	if err != nil {
		return c.Status(http.StatusInternalServerError).SendString(fmt.Sprintf("Error generating image: %v", err))
	}

	imageURL, err := h.imageService.GetImage(imageID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).SendString(fmt.Sprintf("Error getting image URL: %v", err))
	}

	if err := h.mongoService.StoreImageUrl(requestData.UserID, imageURL); err != nil {
		return c.Status(http.StatusInternalServerError).SendString(fmt.Sprintf("Error storing image URL: %v", err))
	}

	return c.JSON(fiber.Map{"imageURL": imageURL})
}

// GetImageHandler handles requests to get images by user ID.
func (h *Handler) GetImageHandler(c *fiber.Ctx) error {
	userID := c.Params("id")
	apiKey := c.Params("key")

	valid, err := h.mongoService.CheckApiKeyByUserID(userID, apiKey)
	if err != nil {
		return c.Status(http.StatusInternalServerError).SendString(fmt.Sprintf("Error validating API key: %v", err))
	} else if !valid {
		return c.Status(http.StatusUnauthorized).SendString("Invalid API key")
	}

	images, err := h.mongoService.GetImagesByUserID(userID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).SendString(fmt.Sprintf("Error retrieving images: %v", err))
	}

	return c.JSON(fiber.Map{"imageURLs": images})
}

// CreateVideoImagesHandler handles requests to create a video from images.
func (h *Handler) CreateVideoImagesHandler(c *fiber.Ctx) error {
	var requestData struct {
		Yturl       string   `json:"yturl"`
		UserID      string   `json:"userid"`
		ApiKey      string   `json:"apiKey"`
		ImageNames  []string `json:"imageNames"`
		StyleNumber int      `json:"stylenumber"`
	}

	// Check the json body from the frontend
	if err := c.BodyParser(&requestData); err != nil {
		return c.Status(http.StatusBadRequest).SendString(err.Error())
	}

	// Load the environment variables
	loadEnvironment()
	accountID := os.Getenv("BB_KEY_ID")
	appKey := os.Getenv("BB_APP_KEY")
	bucketName := "bolobucket"

	// check the user api key passed from frontend in database
	valid, err := h.mongoService.CheckApiKeyByUserID(requestData.UserID, requestData.ApiKey)
	if err != nil {
		return c.Status(http.StatusInternalServerError).SendString(fmt.Sprintf("Error validating API key: %v", err))
	} else if !valid {
		return c.Status(http.StatusUnauthorized).SendString("Invalid API key")
	}

	// Get the mp3 file from yhe youtube url
	filePath, err := utils.YoutubeLinkToMp3(requestData.Yturl)
	if err != nil {
		return c.Status(http.StatusInternalServerError).SendString(fmt.Sprintf("Error downloading YouTube audio: %v", err))
	}

	// create the title
	title := utils.GetTitle(filePath)

	// get images
	images, err := h.mongoService.GetImagesByUserID(requestData.UserID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).SendString(fmt.Sprintf("Error retrieving images: %v", err))
	}

	// check if images are in database from userID
	checkedImages := helpers.CheckImages(images, requestData.ImageNames)

	// determine the video output name
	outputVideo, err := helpers.DetermineOutputFileName()
	if err != nil {
		return c.Status(http.StatusInternalServerError).SendString("Failed to determine output file name")
	}

	// get the openai client
	client, err := h.aiService.GetOpenAiClient()
	if err != nil {
		return c.Status(http.StatusInternalServerError).SendString("Cannot connect with OpenAI")
	}
	// generate txt file
	txtPath, err := utils.GenerateSRT(filePath, client, "segment", "text")
	if err != nil {
		log.Fatal(err)
	}
	// generate voioceover from txt file, and create new txt file.
	mp3Path, err := utils.GenerateClipVoiceover(txtPath, client)
	if err != nil {
		log.Fatal(err)
	}
	// Generate voice from text
	jsonPath, err := utils.GenerateJSON(mp3Path, client, "word")
	if err != nil {
		return c.Status(http.StatusInternalServerError).SendString(fmt.Sprintf("Error generating srt file: %v", err))
	}
	srtpath, err := helpers.ConvertJSONToSRT(jsonPath)
	if err != nil {
		log.Fatal(err)
	}

	style := helpers.GetFontStyle(requestData.StyleNumber)

	// Generate the video with the images
	GenerateVideo(mp3Path, checkedImages, outputVideo)

	finishedMp4Path, err := utils.AddSubtitlesToMp4(srtpath, outputVideo, style)
	if err != nil {
		log.Fatal(err)
	}

	Score := utils.GenerateScore()

	Description := utils.GenerateDescription(txtPath)

	videoID := requestData.Yturl // QDpeSajM9EM&t=2s
	// Split the string by '&' to separate the video ID and the parameter part
	parts := strings.Split(videoID, "&")

	// Remove the parameter part if it exists
	if len(parts) > 1 && parts[1] == "t=2s" {
		videoID = parts[0]
	}
	storage := utils.NewBackblazeB2Storage(accountID, appKey, bucketName)
	err = utils.UploadToCloud(c, storage, finishedMp4Path, title, requestData.UserID, videoID, Score, Description)
	if err != nil {
		return c.Status(http.StatusInternalServerError).SendString(fmt.Sprintf("Error uploading to cloud: %v", err))
	}

	return c.SendStatus(http.StatusOK)
}

func (h *Handler) CreateApplyJobHandler(c *fiber.Ctx) error {
	var requestData struct {
		Role  string  `json:"role"`
		Name  string  `json:"name"`
		Email string  `json:"email"`
		Cv    []uint8 `json:"cv"`
	}
	// check if the requestdata is correct
	if err := c.BodyParser(&requestData); err != nil {
		return c.Status(http.StatusBadRequest).SendString(err.Error())
	}

	// Write the CV byte array to a temporary file
	tmpDir := os.TempDir()
	tmpFile, err := ioutil.TempFile(tmpDir, "cv-*.pdf")
	if err != nil {
		return c.Status(http.StatusInternalServerError).SendString(fmt.Sprintf("Error creating temporary file: %v", err))
	}
	defer os.Remove(tmpFile.Name()) // Clean up the file afterwards

	if _, err := tmpFile.Write(requestData.Cv); err != nil {
		return c.Status(http.StatusInternalServerError).SendString(fmt.Sprintf("Error writing CV to temporary file: %v", err))
	}

	if err := tmpFile.Close(); err != nil {
		return c.Status(http.StatusInternalServerError).SendString(fmt.Sprintf("Error closing temporary file: %v", err))
	}

	utils.SendWhatsApp("I want to join your company", requestData.Role, requestData.Name, requestData.Email)

	// Send email notification to the customer
	err = utils.SendEmail(
		"markteek@gmail.com",
		"I want to join your company",
		fmt.Sprintf("Role: %s\nName: %s\nEmail: %s", requestData.Role, requestData.Name, requestData.Email),
		tmpFile.Name(), // Attach the CV
	)
	if err != nil {
		return c.Status(http.StatusInternalServerError).SendString(fmt.Sprintf("Error sending email: %v", err))
	}

	return c.SendStatus(http.StatusOK)
}

// CreateVideoVideosHandler handles requests to create a video from video clips.
func (h *Handler) CreateVideoVideosHandler(c *fiber.Ctx) error {
	humansFilePath := "humans.txt"
	var requestData struct {
		Yturl         string `json:"yturl"`
		UserID        string `json:"userid"`
		ApiKey        string `json:"apiKey"`
		ShortAmount   int    `json:"shortamount"`
		StyleNumber   int    `json:"stylenumber"`
		VideoLength   int    `json:"videolength"`
		FaceDitection bool   `json:"faceDitection"`
		UserEmail     string `json:"useremail"`
	}

	// check if the requestdata is correct
	if err := c.BodyParser(&requestData); err != nil {
		return c.Status(http.StatusBadRequest).SendString(err.Error())
	}

	fmt.Println(requestData.StyleNumber)
	// Check the api key from the frontend to the backend
	valid, err := h.mongoService.CheckApiKeyByUserID(requestData.UserID, requestData.ApiKey)
	if err != nil {
		return c.Status(http.StatusInternalServerError).SendString(fmt.Sprintf("Error validating API key: %v", err))
	} else if !valid {
		return c.Status(http.StatusUnauthorized).SendString("Invalid API key")
	}

	// get the openai client
	client, err := h.aiService.GetOpenAiClient()
	if err != nil {
		return c.Status(http.StatusInternalServerError).SendString("Cannot connect with OpenAI")
	}
	// get the mp3 and mp4 paths from the dtdlp
	filePathMp4Raw, filePathMp3Raw, err := utils.YoutubeLinkToMp4Mp3(requestData.Yturl)
	fmt.Println(filePathMp3Raw, filePathMp4Raw)
	if err != nil {
		return c.SendString("Youtube package error, waiting for server updates.")
	}

	// generate an srt file from the mp3 file
	srtPathRaw, err := utils.GenerateSRT(filePathMp3Raw, client, "segment", "srt")
	if err != nil {
		return c.Status(http.StatusInternalServerError).SendString(fmt.Sprintf("Error generating srt file: %v", err))
	}

	// create the short clips from the large video file
	filePaths, err := utils.GenerateVideoClipsFromMp4(filePathMp4Raw, srtPathRaw, requestData.ShortAmount, requestData.VideoLength, humansFilePath, requestData.FaceDitection)
	fmt.Println(filePaths)
	if err != nil {
		return c.Status(http.StatusInternalServerError).SendString(fmt.Sprintf("Error generating video clips: %v", err))
	}

	// Load the environment variables
	loadEnvironment()
	accountID := os.Getenv("BB_KEY_ID")
	appKey := os.Getenv("BB_APP_KEY")
	bucketName := "bolobucket"

	for _, mp4Path := range filePaths {
		// generate the srt file from the current mp4 path
		jsonPath, err := utils.GenerateJSON(mp4Path, client, "word")
		if err != nil {
			return c.Status(http.StatusInternalServerError).SendString(fmt.Sprintf("Error generating srt file: %v", err))
		}
		srtpath, err := helpers.ConvertJSONToSRT(jsonPath)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(srtpath)
		// get the text from the srt file and create a title
		// text, err := helpers.FileToText(srtPath)
		// if err != nil {
		// 	log.Fatal(err)
		// }
		title := utils.GetTitle(srtpath)
		// Get the font styles
		style := helpers.GetFontStyle(requestData.StyleNumber)

		Score := utils.GenerateScore()

		Description := utils.GenerateDescription("")

		outputFilePathTitle := title + ".mp4"
		finishedMp4Path, err := utils.AddSubtitlesToMp4(srtpath, mp4Path, style)
		if err != nil {
			log.Fatal(err)
		}

		// upload to backblaze storage
		storage := utils.NewBackblazeB2Storage(accountID, appKey, bucketName)
		err = utils.UploadToCloud(c, storage, finishedMp4Path, outputFilePathTitle, requestData.UserID, requestData.Yturl, Score, Description)
		if err != nil {
			return c.Status(http.StatusInternalServerError).SendString(fmt.Sprintf("Error uploading to cloud: %v", err))
		}

		// Send email notification to the customer

		err = utils.SendEmail(requestData.UserEmail, "Your video has been created", "Your video has been successfully created and uploaded.", "")
		if err != nil {
			return c.Status(http.StatusInternalServerError).SendString(fmt.Sprintf("Error sending email: %v", err))
		}
	}

	return c.SendStatus(http.StatusOK)
}

func loadEnvironment() {
	if os.Getenv("GO_ENV") != "production" {
		if err := godotenv.Load(); err != nil {
			log.Println("Warning: Error loading .env file, continuing with system environment variables")
		}
	}
}
