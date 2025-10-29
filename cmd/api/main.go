package main

import (
	"fmt"
	"log"

	"github.com/gofiber/fiber/v2"
	"go-pickup-backend/internal/config"
	"go-pickup-backend/internal/db"
	"go-pickup-backend/internal/handlers"
)

func main() {
	cfg := config.LoadConfig()
	db.ConnectDatabase(cfg.DatabaseURL)

	app := fiber.New()
	handlers.SetupRoutes(app)

	port := cfg.AppPort
	if port == "" {
		port = "9090"
	}
	fmt.Printf("Server running on port %s\n", port)
	log.Fatal(app.Listen(":" + port))
}
