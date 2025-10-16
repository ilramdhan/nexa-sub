package auth

import (
	"nexa-sub/backend/internal/config"
	"nexa-sub/backend/internal/dto"
	"nexa-sub/backend/internal/middleware"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	Service       Service
	validate      *validator.Validate
	jwtMiddleware fiber.Handler
}

func NewHandler(service Service, cfg *config.Config) *Handler {
	return &Handler{
		Service:       service,
		validate:      validator.New(),
		jwtMiddleware: middleware.Protected(cfg),
	}
}

func (h *Handler) RegisterRoutes(app fiber.Router) {
	authGroup := app.Group("/auth")
	authGroup.Post("/register", h.Register)
	authGroup.Post("/login", h.Login)
	authGroup.Put("/password", h.jwtMiddleware, h.UpdatePassword)
}

// Register handles user registration
// @Summary      Register a new user
// @Description  Creates a new user account with a name, username, and password.
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        payload body dto.RegisterRequest true "Payload to register a new user"
// @Success      201  {object}  map[string]string  "{\"message\": \"User registered successfully\"}"
// @Failure      400  {object}  map[string]string  "{\"error\": \"Invalid request body or validation error\"}"
// @Failure      500  {object}  map[string]string  "{\"error\": \"Failed to register user\"}"
// @Router       /auth/register [post]
func (h *Handler) Register(c *fiber.Ctx) error {
	var req dto.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Cannot parse JSON"})
	}

	if err := h.validate.Struct(&req); err != nil {
		var errorMessages []string
		for _, err := range err.(validator.ValidationErrors) {
			message := "Field '" + err.Field() + "' failed on the '" + err.Tag() + "' tag."
			errorMessages = append(errorMessages, message)
		}
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": strings.Join(errorMessages, " ")})
	}

	err := h.Service.Register(&req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to register user"})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"message": "User registered successfully"})
}

// Login handles user login
// @Summary      Logs in a user
// @Description  Authenticates a user with username and password, and returns a JWT token upon success.
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        payload body dto.LoginRequest true "Credentials to log in"
// @Success      200  {object}  dto.LoginResponse
// @Failure      400  {object}  map[string]string  "{\"error\": \"Invalid request body or validation error\"}"
// @Failure      401  {object}  map[string]string  "{\"error\": \"Invalid credentials\"}"
// @Failure      500  {object}  map[string]string  "{\"error\": \"Failed to login\"}"
// @Router       /auth/login [post]
func (h *Handler) Login(c *fiber.Ctx) error {
	var req dto.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Cannot parse JSON"})
	}

	if err := h.validate.Struct(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Validation failed", "details": err.Error()})
	}

	resp, err := h.Service.Login(&req)
	if err != nil {
		if err == ErrInvalidCredentials {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid credentials"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to login"})
	}

	return c.Status(fiber.StatusOK).JSON(resp)
}

// UpdatePassword handles password update for an authenticated user
// @Summary      Update user password
// @Description  Updates the password for the currently logged-in user.
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        payload body dto.UpdatePasswordRequest true "Old and new password"
// @Success      200  {object}  map[string]string  "{\"message\": \"Password updated successfully\"}"
// @Failure      400  {object}  map[string]string  "{\"error\": \"Invalid request body or validation error\"}"
// @Failure      401  {object}  map[string]string  "{\"error\": \"Unauthorized or invalid old password\"}"
// @Failure      500  {object}  map[string]string  "{\"error\": \"Internal server error\"}"
// @Router       /auth/password [put]
func (h *Handler) UpdatePassword(c *fiber.Ctx) error {
	var req dto.UpdatePasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Cannot parse JSON"})
	}

	if err := h.validate.Struct(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Validation failed", "details": err.Error()})
	}

	userID, ok := c.Locals("user_id").(float64)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Unauthorized"})
	}

	err := h.Service.UpdatePassword(uint(userID), &req)
	if err != nil {
		if err == ErrInvalidCredentials {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid old password"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update password"})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Password updated successfully"})
}
