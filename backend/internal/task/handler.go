package task

import (
	"nexa-sub/backend/internal/dto"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	Service  Service
	validate *validator.Validate
}

func NewHandler(service Service) *Handler {
	return &Handler{
		Service:  service,
		validate: validator.New(),
	}
}

func (h *Handler) RegisterRoutes(router fiber.Router) {
	router.Post("/", h.CreateTask)
	router.Get("/", h.GetTasks)
	router.Get("/:id", h.GetTaskByID)
	router.Put("/:id", h.UpdateTask)
	router.Delete("/:id", h.DeleteTask)
}

// CreateTask creates a new task for the authenticated user.
// @Summary      Create a new task
// @Description  Adds a new task to the user's task list.
// @Tags         Tasks
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        payload body dto.CreateTaskRequest true "Task details"
// @Success      201  {object}  dto.TaskResponse
// @Failure      400  {object}  map[string]string
// @Failure      401  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /tasks [post]
func (h *Handler) CreateTask(c *fiber.Ctx) error {
	var req dto.CreateTaskRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Cannot parse JSON"})
	}

	if err := h.validate.Struct(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	userID := c.Locals("user_id").(float64)

	task, err := h.Service.CreateTask(uint(userID), &req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create task"})
	}

	resp := dto.TaskResponse{
		ID:          task.ID,
		UserID:      task.UserID,
		Title:       task.Title,
		Description: task.Description,
		Status:      string(task.Status),
		Deadline:    task.Deadline,
		CreatedAt:   task.CreatedAt,
		UpdatedAt:   task.UpdatedAt,
	}

	return c.Status(fiber.StatusCreated).JSON(resp)
}

// GetTasks retrieves tasks with filtering, sorting, and pagination.
// @Summary      Get tasks with query parameters
// @Description  Retrieves a paginated list of tasks based on query parameters. Admins get all tasks, users get only their own.
// @Tags         Tasks
// @Produce      json
// @Security     ApiKeyAuth
// @Param        status   query     string  false  "Filter by status (e.g., 'To Do', 'In Progress', 'Done')"
// @Param        sort_by  query     string  false  "Sort by field (e.g., 'deadline asc', 'created_at desc')"
// @Param        search   query     string  false  "Search term for title or description"
// @Param        page     query     int     false  "Page number for pagination" default(1)
// @Param        limit    query     int     false  "Number of items per page" default(10)
// @Success      200      {object}  dto.PaginatedTasksResponse
// @Failure      401      {object}  map[string]string
// @Failure      500      {object}  map[string]string
// @Router       /tasks [get]
func (h *Handler) GetTasks(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(float64)
	role := c.Locals("role").(string)

	query := new(dto.TaskQuery)
	if err := c.QueryParser(query); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid query parameters"})
	}

	if query.Page == 0 {
		query.Page = 1
	}
	if query.Limit == 0 {
		query.Limit = 10
	}

	paginatedResponse, err := h.Service.GetTasks(uint(userID), role, query)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to retrieve tasks"})
	}

	return c.Status(fiber.StatusOK).JSON(paginatedResponse)
}

// GetTaskByID retrieves a single task by its ID.
// @Summary      Get a single task
// @Description  Retrieves details of a single task by its ID, if it belongs to the user.
// @Tags         Tasks
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id   path      int  true  "Task ID"
// @Success      200  {object}  dto.TaskResponse
// @Failure      401  {object}  map[string]string
// @Failure      403  {object}  map[string]string
// @Failure      404  {object}  map[string]string
// @Router       /tasks/{id} [get]
func (h *Handler) GetTaskByID(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid task ID"})
	}

	userID := c.Locals("user_id").(float64)
	role := c.Locals("role").(string)

	task, err := h.Service.GetTaskByID(uint(id), uint(userID), role)
	if err != nil {
		if err == ErrNotFound {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
		}
		if err == ErrForbidden {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": err.Error()})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to retrieve task"})
	}

	resp := dto.TaskResponse{
		ID:          task.ID,
		UserID:      task.UserID,
		Title:       task.Title,
		Description: task.Description,
		Status:      string(task.Status),
		Deadline:    task.Deadline,
		CreatedAt:   task.CreatedAt,
		UpdatedAt:   task.UpdatedAt,
	}

	return c.Status(fiber.StatusOK).JSON(resp)
}

// UpdateTask updates an existing task.
// @Summary      Update a task
// @Description  Updates the details of an existing task, if it belongs to the user.
// @Tags         Tasks
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id   path      int  true  "Task ID"
// @Param        payload body dto.UpdateTaskRequest true "Task details to update"
// @Success      200  {object}  dto.TaskResponse
// @Failure      400  {object}  map[string]string
// @Failure      401  {object}  map[string]string
// @Failure      403  {object}  map[string]string
// @Failure      404  {object}  map[string]string
// @Router       /tasks/{id} [put]
func (h *Handler) UpdateTask(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid task ID"})
	}

	var req dto.UpdateTaskRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Cannot parse JSON"})
	}

	if err := h.validate.Struct(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	userID := c.Locals("user_id").(float64)
	role := c.Locals("role").(string)

	task, err := h.Service.UpdateTask(uint(id), uint(userID), role, &req)
	if err != nil {
		if err == ErrNotFound {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
		}
		if err == ErrForbidden {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": err.Error()})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update task"})
	}

	resp := dto.TaskResponse{
		ID:          task.ID,
		UserID:      task.UserID,
		Title:       task.Title,
		Description: task.Description,
		Status:      string(task.Status),
		Deadline:    task.Deadline,
		CreatedAt:   task.CreatedAt,
		UpdatedAt:   task.UpdatedAt,
	}

	return c.Status(fiber.StatusOK).JSON(resp)
}

// DeleteTask deletes a task by its ID.
// @Summary      Delete a task
// @Description  Deletes a task by its ID, if it belongs to the user.
// @Tags         Tasks
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id   path      int  true  "Task ID"
// @Success      204  {object}  nil
// @Failure      401  {object}  map[string]string
// @Failure      403  {object}  map[string]string
// @Failure      404  {object}  map[string]string
// @Router       /tasks/{id} [delete]
func (h *Handler) DeleteTask(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid task ID"})
	}

	userID := c.Locals("user_id").(float64)
	role := c.Locals("role").(string)

	err = h.Service.DeleteTask(uint(id), uint(userID), role)
	if err != nil {
		if err == ErrNotFound {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
		}
		if err == ErrForbidden {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": err.Error()})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to delete task"})
	}

	return c.SendStatus(fiber.StatusNoContent)
}
