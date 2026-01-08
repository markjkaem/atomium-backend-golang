package utils

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// MongoService is an interface for MongoDB operations
type MongoService interface {
	StoreImageUrl(userID, imageUrl string) error
	GetImagesByUserID(userID string) ([]string, error)
	CheckApiKeyByUserID(userID, apiKey string) (bool, error)
}

type mongoService struct {
	client *mongo.Client
}

var mongoClient *mongo.Client

func NewMongoService(client *mongo.Client) MongoService {
	return &mongoService{client: client}
}

func GetMongoClient() (*mongo.Client, error) {
	loadEnvironment()

	apiKeyMongo, mongoPassword := getMongoCredentials()
	if apiKeyMongo == "" || mongoPassword == "" {
		log.Println("Warning: MongoDB credentials are not fully set")
	}

	client, err := connectToMongo(apiKeyMongo, mongoPassword)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	return client, nil
}

func loadEnvironment() {
	if os.Getenv("GO_ENV") != "production" {
		if err := godotenv.Load(); err != nil {
			log.Println("Warning: Error loading .env file, continuing with system environment variables")
		}
	}
}

func getMongoCredentials() (string, string) {
	return os.Getenv("MONGODB_API_KEY"), os.Getenv("MONGODB_PASSWORD")
}

func connectToMongo(apiKeyMongo, mongoPassword string) (*mongo.Client, error) {
	serverAPI := options.ServerAPI(options.ServerAPIVersion1)
	opts := options.Client().ApplyURI(apiKeyMongo).
		SetServerAPIOptions(serverAPI).
		SetAuth(options.Credential{
			Username: "markteek",
			Password: mongoPassword,
		})

	client, err := mongo.Connect(context.TODO(), opts)
	if err != nil {
		return nil, err
	}

	return client, nil
}

func SetMongoClient(client *mongo.Client) {
	mongoClient = client
}

func (s *mongoService) StoreImageUrl(userID, imageUrl string) error {
	collection := s.client.Database("yourdatabase").Collection("images")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	document := map[string]interface{}{
		"userId":    userID,
		"imageUrl":  imageUrl,
		"timestamp": time.Now(),
	}

	_, err := collection.InsertOne(ctx, document)
	return err
}

func (s *mongoService) GetImagesByUserID(userID string) ([]string, error) {
	collection := s.client.Database("yourdatabase").Collection("images")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	filter := map[string]string{"userId": userID}
	cursor, err := collection.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var images []string
	for cursor.Next(ctx) {
		var result map[string]interface{}
		if err := cursor.Decode(&result); err != nil {
			return nil, err
		}
		if imageUrl, ok := result["imageUrl"].(string); ok {
			images = append(images, imageUrl)
		}
	}

	if err := cursor.Err(); err != nil {
		return nil, err
	}

	return images, nil
}

func (s *mongoService) CheckApiKeyByUserID(userID string, apiKey string) (bool, error) {
	collection := s.client.Database("yourdatabase").Collection("apikeys")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	filter := map[string]string{"userId": userID}
	cursor, err := collection.Find(ctx, filter)
	if err != nil {
		return false, err
	}
	defer cursor.Close(ctx)

	for cursor.Next(ctx) {
		var result map[string]interface{}
		if err := cursor.Decode(&result); err != nil {
			return false, err
		}
		if result["apiKey"] == apiKey {
			return true, nil
		}
	}

	if err := cursor.Err(); err != nil {
		return false, err
	}

	return false, errors.New("API key not found for the provided user ID")
}
