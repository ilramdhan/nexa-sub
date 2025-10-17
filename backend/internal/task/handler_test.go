package task

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"nexa-sub/backend/internal/auth"
	"nexa-sub/backend/internal/config"
	"nexa-sub/backend/internal/database"
	"nexa-sub/backend/internal/dto"
	"nexa-sub/backend/internal/middleware"
	"nexa-sub/backend/internal/models"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	"github.com/stretchr/testify/assert"
)

var (
	app        *fiber.App
	userToken  string
	user2Token string
	adminToken string
	user1      *models.User
	adminUser  *models.User
)

// Helper to create a user and get a token
func createUserAndLogin(name, username, role string) (*models.User, string) {
	// Register
	user := &models.User{Name: name, Username: username, Password: "password123", Role: role}
	authRepo := auth.NewRepository(database.DB)
	authService := auth.NewService(authRepo, nil) // cfg not needed for this part
	registerReq := &dto.RegisterRequest{Name: user.Name, Username: user.Username, Password: user.Password, Role: role}
	authService.Register(registerReq)

	// Find user to get ID
	createdUser, _ := authRepo.FindUserByUsername(username)

	// Login
	cfg, _ := config.LoadConfig()
	authServiceWithCfg := auth.NewService(authRepo, cfg)
	loginReq := &dto.LoginRequest{Username: username, Password: "password123"}
	loginResp, _ := authServiceWithCfg.Login(loginReq)

	return createdUser, loginResp.Token
}

func setup() {
	if err := godotenv.Load("../../.env"); err != nil {
		log.Printf("Warning: .env file not found, relying on environment variables: %v", err)
	}

	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration for testing: %v", err)
	}

	cfg.DBName = cfg.DBName + "_test"
	database.ConnectDB(cfg)

	database.DB.Exec("DROP SCHEMA public CASCADE; CREATE SCHEMA public;")
	database.MigrateDB()

	app = fiber.New()

	// Create users and get tokens
	user1, userToken = createUserAndLogin("Test User 1", "user1", "user")
	_, user2Token = createUserAndLogin("Test User 2", "user2", "user")
	adminUser, adminToken = createUserAndLogin("Admin User", "admin", "admin")

	// Setup routes
	authRepo := auth.NewRepository(database.DB)
	authService := auth.NewService(authRepo, cfg)
	authHandler := auth.NewHandler(authService, cfg)

	taskRepo := NewRepository(database.DB)
	taskService := NewService(taskRepo)
	taskHandler := NewHandler(taskService)

	api := app.Group("/api/v1")
	authHandler.RegisterRoutes(api)

	jwtMiddleware := middleware.Protected(cfg)
	taskRoutes := api.Group("/tasks", jwtMiddleware)
	taskHandler.RegisterRoutes(taskRoutes)
}

func teardown() {
	sqlDB, _ := database.DB.DB()
	sqlDB.Close()
}

func TestMain(m *testing.M) {
	setup()
	m.Run()
	teardown()
}

func TestCreateTask(t *testing.T) {
	t.Run("should create task successfully for authenticated user", func(t *testing.T) {
		payload := dto.CreateTaskRequest{
			Title:       "New Task Title",
			Description: "New task description.",
		}
		body, _ := json.Marshal(payload)

		req, _ := http.NewRequest("POST", "/api/v1/tasks", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+userToken)

		resp, _ := app.Test(req)

		assert.Equal(t, http.StatusCreated, resp.StatusCode)

		var taskResp dto.TaskResponse
		bodyBytes, _ := io.ReadAll(resp.Body)
		json.Unmarshal(bodyBytes, &taskResp)

		assert.Equal(t, "New Task Title", taskResp.Title)
		assert.Equal(t, user1.ID, taskResp.UserID)
	})

	t.Run("should return 401 for unauthenticated user", func(t *testing.T) {
		payload := dto.CreateTaskRequest{Title: "Unauthorized Task"}
		body, _ := json.Marshal(payload)

		req, _ := http.NewRequest("POST", "/api/v1/tasks", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		resp, _ := app.Test(req)

		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})
}

func TestGetTasks(t *testing.T) {
	// Clear tasks and create some for testing
	database.DB.Exec("DELETE FROM tasks")
	task1 := models.Task{UserID: user1.ID, Title: "User 1 Task", Status: models.ToDo}
	task2 := models.Task{UserID: adminUser.ID, Title: "Admin Task", Status: models.InProgress}
	database.DB.Create(&task1)
	database.DB.Create(&task2)

	t.Run("user should only get their own tasks", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/v1/tasks", nil)
		req.Header.Set("Authorization", "Bearer "+userToken)

		resp, _ := app.Test(req)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var paginatedResp dto.PaginatedTasksResponse
		bodyBytes, _ := io.ReadAll(resp.Body)
		json.Unmarshal(bodyBytes, &paginatedResp)

		assert.Equal(t, int64(1), paginatedResp.Total)
		assert.Equal(t, "User 1 Task", paginatedResp.Tasks[0].Title)
	})

	t.Run("admin should get all tasks", func(t *testing.T) {
		app.Get("/api/v1/tasks-debug-admin", func(c *fiber.Ctx) error {
			log.Printf("ADMIN ROLE IN TEST: %v", c.Locals("role"))
			return c.SendStatus(200)
		})
		req, _ := http.NewRequest("GET", "/api/v1/tasks", nil)
		req.Header.Set("Authorization", "Bearer "+adminToken)

		resp, _ := app.Test(req)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var paginatedResp dto.PaginatedTasksResponse
		bodyBytes, _ := io.ReadAll(resp.Body)
		json.Unmarshal(bodyBytes, &paginatedResp)

		assert.Equal(t, int64(2), paginatedResp.Total)
	})

	t.Run("should filter tasks by status", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/v1/tasks?status=In+Progress", nil)
		req.Header.Set("Authorization", "Bearer "+adminToken)

		resp, _ := app.Test(req)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var paginatedResp dto.PaginatedTasksResponse
		bodyBytes, _ := io.ReadAll(resp.Body)
		json.Unmarshal(bodyBytes, &paginatedResp)

		assert.Equal(t, int64(1), paginatedResp.Total)
		assert.Equal(t, "Admin Task", paginatedResp.Tasks[0].Title)
	})
}

func TestAdminAccess(t *testing.T) {
	// Create a task owned by user1
	database.DB.Exec("DELETE FROM tasks")
	task := models.Task{UserID: user1.ID, Title: "Task for admin test"}
	database.DB.Create(&task)

	t.Run("admin should be able to get a task by id", func(t *testing.T) {
		url := fmt.Sprintf("/api/v1/tasks/%d", task.ID)
		req, _ := http.NewRequest("GET", url, nil)
		req.Header.Set("Authorization", "Bearer "+adminToken)

		resp, _ := app.Test(req)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("admin should be able to update any task", func(t *testing.T) {
		updatePayload := dto.UpdateTaskRequest{Title: "Updated by Admin"}
		body, _ := json.Marshal(updatePayload)
		url := fmt.Sprintf("/api/v1/tasks/%d", task.ID)

		req, _ := http.NewRequest("PUT", url, bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+adminToken)

		resp, _ := app.Test(req)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var taskResp dto.TaskResponse
		json.NewDecoder(resp.Body).Decode(&taskResp)
		assert.Equal(t, "Updated by Admin", taskResp.Title)
	})

	t.Run("admin should be able to delete any task", func(t *testing.T) {
		url := fmt.Sprintf("/api/v1/tasks/%d", task.ID)
		req, _ := http.NewRequest("DELETE", url, nil)
		req.Header.Set("Authorization", "Bearer "+adminToken)

		resp, _ := app.Test(req)
		assert.Equal(t, http.StatusNoContent, resp.StatusCode)
	})
}

func TestUpdateAndDeleteTask(t *testing.T) {
	// Create a task owned by user1
	database.DB.Exec("DELETE FROM tasks")
	task := models.Task{UserID: user1.ID, Title: "Task to be updated"}
	database.DB.Create(&task)

	t.Run("should allow owner to update a task", func(t *testing.T) {
		updatePayload := dto.UpdateTaskRequest{Title: "Updated Title"}
		body, _ := json.Marshal(updatePayload)
		url := fmt.Sprintf("/api/v1/tasks/%d", task.ID)

		req, _ := http.NewRequest("PUT", url, bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+userToken)

		resp, _ := app.Test(req)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var taskResp dto.TaskResponse
		json.NewDecoder(resp.Body).Decode(&taskResp)
		assert.Equal(t, "Updated Title", taskResp.Title)
	})

	t.Run("should forbid non-owner from updating a task", func(t *testing.T) {
		updatePayload := dto.UpdateTaskRequest{Title: "Malicious Update"}
		body, _ := json.Marshal(updatePayload)
		url := fmt.Sprintf("/api/v1/tasks/%d", task.ID)

		req, _ := http.NewRequest("PUT", url, bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+user2Token) // user2 tries to update user1's task

		resp, _ := app.Test(req)
		assert.Equal(t, http.StatusForbidden, resp.StatusCode)
	})

	t.Run("should forbid non-owner from deleting a task", func(t *testing.T) {
		url := fmt.Sprintf("/api/v1/tasks/%d", task.ID)
		req, _ := http.NewRequest("DELETE", url, nil)
		req.Header.Set("Authorization", "Bearer "+user2Token) // user2 tries to delete user1's task

		resp, _ := app.Test(req)
		assert.Equal(t, http.StatusForbidden, resp.StatusCode)
	})

	t.Run("should allow admin to delete a task", func(t *testing.T) {
		// Re-create task for this test case
		taskForAdmin := models.Task{UserID: user1.ID, Title: "Task for admin to delete"}
		database.DB.Create(&taskForAdmin)

		url := fmt.Sprintf("/api/v1/tasks/%d", taskForAdmin.ID)
		req, _ := http.NewRequest("DELETE", url, nil)
		req.Header.Set("Authorization", "Bearer "+adminToken)

		resp, _ := app.Test(req)
		assert.Equal(t, http.StatusNoContent, resp.StatusCode)
	})

	t.Run("should allow owner to delete a task", func(t *testing.T) {
		url := fmt.Sprintf("/api/v1/tasks/%d", task.ID)
		req, _ := http.NewRequest("DELETE", url, nil)
		req.Header.Set("Authorization", "Bearer "+userToken)

		resp, _ := app.Test(req)
		assert.Equal(t, http.StatusNoContent, resp.StatusCode)
	})
}
