package routes

import (
	"hokuspokusai/handlers"
	"hokuspokusai/utils"

	"github.com/gofiber/fiber/v2"
)

func RegisterRoutes(app *fiber.App, mongoService utils.MongoService, aiService utils.AIService) {
	// Initialize ImageService
	httpClient := &utils.DefaultHTTPClient{}
	envLoader := &utils.DefaultEnvLoader{}
	imageService := utils.NewImageService(httpClient, envLoader)

	// Initialize Handler with all required services
	handler := handlers.NewHandler(mongoService, aiService, imageService)

	// Register routes
	app.Post("/api/check-youtube-status", handler.CheckYoutubeStatus)
	app.Post("/api/generate-image", handler.GenerateImageHandler)
	app.Get("/api/get-image/:id/:key", handler.GetImageHandler)
	app.Post("/api/create-video-images", handler.CreateVideoImagesHandler)
	app.Post("/api/create-video-videos", handler.CreateVideoVideosHandler)
	app.Post("/api/apply-job", handler.CreateApplyJobHandler)
}
