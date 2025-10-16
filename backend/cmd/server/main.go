package main

import (
	"fmt"
	"log"
	"nexa-sub/backend/internal/auth"
	"nexa-sub/backend/internal/config"
	"nexa-sub/backend/internal/database"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	database.ConnectDB(cfg)
	database.MigrateDB()

	app := fiber.New()
	app.Use(logger.New())

	authRepo := auth.NewRepository(database.DB)
	authService := auth.NewService(authRepo, cfg)
	authHandler := auth.NewHandler(authService, cfg)

	api := app.Group(fmt.Sprintf("/api/%s", cfg.APIVersion))

	authHandler.RegisterRoutes(api)

	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "Welcome to the Task Management System API",
		})
	})

	serverAddr := fmt.Sprintf(":%s", cfg.ServerPort)
	log.Printf("Server is starting on http://localhost%s", serverAddr)
	log.Fatal(app.Listen(serverAddr))
}
