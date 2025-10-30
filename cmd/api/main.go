package main

import (
	"fmt"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"

	"go-pickup-backend/internal/config"
	"go-pickup-backend/internal/db"
	"go-pickup-backend/internal/auth"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	} else {
		log.Println("Environment variables loaded successfully")
	}

	// Load config
	cfg := config.Load()

	// Connect to database
	database, err := db.ConnectPostgres(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}
	defer db.Close(database)

	// Start Fiber app
	app := fiber.New()

	// Health check
	app.Get("/api/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok", "message": "Go Pickup API is running"})
	})

	// Auth routes
	authHandler := &auth.AuthHandler{
		DB:        database,
		JWTSecret: cfg.JWTSecret,
	}
	authHandler.RegisterRoutes(app.Group("/api/auth"))

	// Start server
	port := fmt.Sprintf(":%s", cfg.AppPort)
	fmt.Printf("Server running on http://localhost%s\n", port)
	log.Fatal(app.Listen(port))
}
