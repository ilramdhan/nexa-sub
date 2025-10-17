package main

import (
	"fmt"
	"log"
	"nexa-sub/backend/internal/auth"
	"nexa-sub/backend/internal/config"
	"nexa-sub/backend/internal/database"
	"nexa-sub/backend/internal/middleware"
	"nexa-sub/backend/internal/task"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"strconv"
	"time"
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

	requests, _ := strconv.Atoi(cfg.RateLimiterRequests)
	duration, _ := strconv.Atoi(cfg.RateLimiterDurationMinutes)

	app.Use(limiter.New(limiter.Config{
		Max:        requests,
		Expiration: time.Duration(duration) * time.Minute,
	}))

	authRepo := auth.NewRepository(database.DB)
	authService := auth.NewService(authRepo, cfg)
	authHandler := auth.NewHandler(authService, cfg)

	taskRepo := task.NewRepository(database.DB)
	taskService := task.NewService(taskRepo)
	taskHandler := task.NewHandler(taskService)

	api := app.Group(fmt.Sprintf("/api/%s", cfg.APIVersion))

	authHandler.RegisterRoutes(api)

	jwtMiddleware := middleware.Protected(cfg)
	taskRoutes := api.Group("/tasks", jwtMiddleware)
	taskHandler.RegisterRoutes(taskRoutes)

	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "Welcome to the Task Management System API",
		})
	})

	serverAddr := fmt.Sprintf(":%s", cfg.ServerPort)
	log.Printf("Server is starting on http://localhost%s", serverAddr)
	log.Fatal(app.Listen(serverAddr))
}
