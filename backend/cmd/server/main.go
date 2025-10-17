package main

import (
	"errors"
	"fmt"
	"log"
	"nexa-sub/backend/internal/auth"
	"nexa-sub/backend/internal/config"
	"nexa-sub/backend/internal/database"
	"nexa-sub/backend/internal/middleware"
	"nexa-sub/backend/internal/models"
	"nexa-sub/backend/internal/task"
	"strconv"
	"time"

	_ "nexa-sub/backend/docs" // Necessary for swag init

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/logger"
	swagger "github.com/swaggo/fiber-swagger"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// @title Task Management System API
// @version 1.0
// @description This is the API for the Nexa Task Management System.
// @contact.name API Support
// @contact.email support@example.com
// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html
// @host localhost:8080
// @BasePath /api/v1
// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization
// @description "Type 'Bearer' followed by a space and the JWT token."
func seedDatabase() {
	db := database.DB
	var user models.User
	if err := db.First(&user).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		log.Println("No users found, seeding database...")

		// 1. Create Dummy User
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
		if err != nil {
			log.Fatalf("Failed to hash password: %v", err)
		}
		dummyUser := models.User{
			Name:     "John Doe",
			Username: "johndoe",
			Password: string(hashedPassword),
			Role:     "user",
		}
		if err := db.Create(&dummyUser).Error; err != nil {
			log.Fatalf("Failed to create dummy user: %v", err)
		}

		// 2. Create 50 Dummy Tasks
		statuses := []models.TaskStatus{models.ToDo, models.InProgress, models.Done}
		for i := 1; i <= 50; i++ {
			deadline := time.Now().AddDate(0, 0, i-25)
			dummyTask := models.Task{
				UserID:      dummyUser.ID,
				Title:       fmt.Sprintf("Task number %d", i),
				Description: fmt.Sprintf("This is the description for task number %d.", i),
				Status:      statuses[i%len(statuses)],
				Deadline:    &deadline,
				CreatedBy:   dummyUser.ID,
			}
			if err := db.Create(&dummyTask).Error; err != nil {
				log.Printf("Failed to create dummy task %d: %v", i, err)
			}
		}
		log.Println("Database seeding completed.")
	} else if err != nil {
		log.Fatalf("Failed to check for users: %v", err)
	} else {
		log.Println("Database already contains users, skipping seed.")
	}
}

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	database.ConnectDB(cfg)
	database.MigrateDB()
	seedDatabase()

	app := fiber.New()

	app.Use(cors.New(cors.Config{
		AllowOrigins:     "http://localhost:5173",
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization",
		AllowCredentials: true,
	}))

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

	app.Get("/swagger/*", swagger.WrapHandler)

	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "Welcome to the Task Management System API",
		})
	})

	serverAddr := fmt.Sprintf(":%s", cfg.ServerPort)
	log.Printf("Server is starting on http://localhost%s", serverAddr)
	log.Fatal(app.Listen(serverAddr))
}
