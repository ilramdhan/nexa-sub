package task

import (
	"errors"
	"nexa-sub/backend/internal/dto"
	"nexa-sub/backend/internal/models"

	"gorm.io/gorm"
)

var (
	ErrNotFound  = errors.New("task not found")
	ErrForbidden = errors.New("you are not authorized to perform this action on this task")
)

type Service interface {
	CreateTask(userID uint, req *dto.CreateTaskRequest) (*models.Task, error)
	GetTasks(userID uint, role string, query *dto.TaskQuery) (*dto.PaginatedTasksResponse, error)
	GetTaskByID(taskID, userID uint, role string) (*models.Task, error)
	UpdateTask(taskID, userID uint, role string, req *dto.UpdateTaskRequest) (*models.Task, error)
	DeleteTask(taskID, userID uint, role string) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo}
}

func (s *service) CreateTask(userID uint, req *dto.CreateTaskRequest) (*models.Task, error) {
	task := &models.Task{
		UserID:      userID,
		Title:       req.Title,
		Description: req.Description,
		Status:      models.ToDo,
		Deadline:    req.Deadline,
		CreatedBy:   userID,
	}

	if err := s.repo.Create(task); err != nil {
		return nil, err
	}
	return task, nil
}

func (s *service) GetTasks(userID uint, role string, query *dto.TaskQuery) (*dto.PaginatedTasksResponse, error) {
	var tasks []models.Task
	var total int64
	var err error

	if role == "admin" {
		tasks, err = s.repo.FindAll(query)
		if err != nil {
			return nil, err
		}
		total, err = s.repo.Count(nil, query)
	} else {
		tasks, err = s.repo.FindAllByUserID(userID, query)
		if err != nil {
			return nil, err
		}
		total, err = s.repo.Count(&userID, query)
	}

	if err != nil {
		return nil, err
	}

	var taskResponses []dto.TaskResponse
	for _, task := range tasks {
		taskResponses = append(taskResponses, dto.TaskResponse{
			ID:          task.ID,
			UserID:      task.UserID,
			Title:       task.Title,
			Description: task.Description,
			Status:      string(task.Status),
			Deadline:    task.Deadline,
			CreatedAt:   task.CreatedAt,
			UpdatedAt:   task.UpdatedAt,
		})
	}

	return &dto.PaginatedTasksResponse{
		Tasks: taskResponses,
		Total: total,
		Page:  query.Page,
		Limit: query.Limit,
	}, nil
}

func (s *service) GetTaskByID(taskID, userID uint, role string) (*models.Task, error) {
	task, err := s.repo.FindByID(taskID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	// Allow access if user is admin or the owner of the task
	if role != "admin" && task.UserID != userID {
		return nil, ErrForbidden
	}

	return task, nil
}

func (s *service) UpdateTask(taskID, userID uint, role string, req *dto.UpdateTaskRequest) (*models.Task, error) {
	task, err := s.GetTaskByID(taskID, userID, role)
	if err != nil {
		return nil, err
	}

	if req.Title != "" {
		task.Title = req.Title
	}
	if req.Description != "" {
		task.Description = req.Description
	}
	if req.Status != "" {
		task.Status = models.TaskStatus(req.Status)
	}
	if req.Deadline != nil {
		task.Deadline = req.Deadline
	}

	if err := s.repo.Update(task); err != nil {
		return nil, err
	}
	return task, nil
}

func (s *service) DeleteTask(taskID, userID uint, role string) error {
	task, err := s.GetTaskByID(taskID, userID, role)
	if err != nil {
		return err
	}

	return s.repo.Delete(task.ID)
}
