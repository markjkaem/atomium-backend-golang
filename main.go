package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"

	"hokuspokusai/routes"
	"hokuspokusai/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func main() {
	// Check if ffmpeg is installed
	if err := checkFFmpeg(); err != nil {
		log.Fatalf("ffmpeg check failed: %v", err)
	}

	// Open a new fiber instance
	app := fiber.New()

	// Configure CORS
	configureCORS(app)

	// Connect to MongoDB
	client, err := utils.GetMongoClient()
	if err != nil {
		log.Fatalf("Cannot connect to MongoDB client: %v", err)
	}
	defer client.Disconnect(context.Background())

	if err := client.Ping(context.Background(), nil); err != nil {
		log.Fatalf("Cannot ping MongoDB: %v", err)
	}
	utils.SetMongoClient(client)
	log.Println("Connected to MongoDB!")

	// Create instances of services
	mongoService := utils.NewMongoService(client)
	aiService := utils.NewAIService()

	// Register routes with dependency injection
	routes.RegisterRoutes(app, mongoService, aiService)

	// Start the server
	port := getPort()
	log.Printf("Starting server on port %s", port)
	log.Fatal(app.Listen(fmt.Sprintf(":%s", port)))
}

func checkFFmpeg() error {
	cmd := exec.Command("ffmpeg", "-version")
	output, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("ffmpeg is not installed: %w", err)
	}
	log.Printf("ffmpeg version: %s", string(output))
	return nil
}

func configureCORS(app *fiber.App) {
	app.Use(cors.New(cors.Config{
		AllowOrigins: "http://localhost:3000,https://front-end-hokus.vercel.app,https://atomiumai.com,https://www.atomiumai.com,http://atomiumai.com",
		AllowHeaders: "Origin, Content-Type, Accept",
	}))
}

func getPort() string {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // Default to port 8080 if PORT environment variable is not set
	}
	return port
}
