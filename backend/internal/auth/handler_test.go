package auth

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"nexa-sub/backend/internal/config"
	"nexa-sub/backend/internal/database"
	"nexa-sub/backend/internal/dto"
	"nexa-sub/backend/internal/models"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	"github.com/stretchr/testify/assert"
)

var app *fiber.App

func setup() {
	// Load .env file from the root of the backend directory
	if err := godotenv.Load("../../.env"); err != nil {
		log.Printf("Warning: .env file not found, relying on environment variables: %v", err)
	}

	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration for testing: %v", err)
	}

	// Use a different database for testing
	cfg.DBName = cfg.DBName + "_test"
	database.ConnectDB(cfg)

	// Drop all tables and migrate
	database.DB.Exec("DROP SCHEMA public CASCADE; CREATE SCHEMA public;")
	database.MigrateDB()

	app = fiber.New()

	authRepo := NewRepository(database.DB)
	authService := NewService(authRepo, cfg)
	authHandler := NewHandler(authService, cfg)

	api := app.Group("/api/v1")
	authHandler.RegisterRoutes(api)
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

func TestRegister(t *testing.T) {
	t.Run("should register user successfully", func(t *testing.T) {
		// Cleanup
		database.DB.Exec("DELETE FROM users")

		payload := dto.RegisterRequest{
			Name:     "Test User",
			Username: "testuser",
			Password: "password123",
		}
		body, _ := json.Marshal(payload)

		req, _ := http.NewRequest("POST", "/api/v1/auth/register", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		resp, _ := app.Test(req)

		assert.Equal(t, http.StatusCreated, resp.StatusCode)

		var user models.User
		database.DB.First(&user, "username = ?", "testuser")
		assert.Equal(t, "Test User", user.Name)
	})

	t.Run("should return error for duplicate username", func(t *testing.T) {
		// First registration (should succeed)
		payload1 := dto.RegisterRequest{Name: "Test User", Username: "duplicateuser", Password: "password123"}
		body1, _ := json.Marshal(payload1)
		req1, _ := http.NewRequest("POST", "/api/v1/auth/register", bytes.NewReader(body1))
		req1.Header.Set("Content-Type", "application/json")
		app.Test(req1)

		// Second registration (should fail)
		payload2 := dto.RegisterRequest{Name: "Another User", Username: "duplicateuser", Password: "password456"}
		body2, _ := json.Marshal(payload2)
		req2, _ := http.NewRequest("POST", "/api/v1/auth/register", bytes.NewReader(body2))
		req2.Header.Set("Content-Type", "application/json")
		resp, _ := app.Test(req2)

		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	})
}

func TestLogin(t *testing.T) {
	t.Run("should login successfully and return token", func(t *testing.T) {
		// Cleanup and register a user first
		database.DB.Exec("DELETE FROM users")
		registerPayload := dto.RegisterRequest{Name: "Login User", Username: "loginuser", Password: "password123"}
		registerBody, _ := json.Marshal(registerPayload)
		registerReq, _ := http.NewRequest("POST", "/api/v1/auth/register", bytes.NewReader(registerBody))
		registerReq.Header.Set("Content-Type", "application/json")
		app.Test(registerReq)

		// Attempt to login
		loginPayload := dto.LoginRequest{Username: "loginuser", Password: "password123"}
		loginBody, _ := json.Marshal(loginPayload)
		loginReq, _ := http.NewRequest("POST", "/api/v1/auth/login", bytes.NewReader(loginBody))
		loginReq.Header.Set("Content-Type", "application/json")

		resp, _ := app.Test(loginReq)

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var bodyMap map[string]interface{}
		bodyBytes, _ := io.ReadAll(resp.Body)
		json.Unmarshal(bodyBytes, &bodyMap)

		assert.NotEmpty(t, bodyMap["token"])
		assert.Equal(t, "Login User", bodyMap["name"])
	})

	t.Run("should return error for invalid credentials", func(t *testing.T) {
		// Attempt to login with wrong password
		loginPayload := dto.LoginRequest{Username: "loginuser", Password: "wrongpassword"}
		loginBody, _ := json.Marshal(loginPayload)
		loginReq, _ := http.NewRequest("POST", "/api/v1/auth/login", bytes.NewReader(loginBody))
		loginReq.Header.Set("Content-Type", "application/json")

		resp, _ := app.Test(loginReq)

		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})
}
