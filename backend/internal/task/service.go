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
	GetTasks(userID uint, role string) ([]models.Task, error)
	GetTaskByID(taskID, userID uint) (*models.Task, error)
	UpdateTask(taskID, userID uint, req *dto.UpdateTaskRequest) (*models.Task, error)
	DeleteTask(taskID, userID uint) error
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
	}

	if err := s.repo.Create(task); err != nil {
		return nil, err
	}
	return task, nil
}

func (s *service) GetTasks(userID uint, role string) ([]models.Task, error) {
	if role == "admin" {
		return s.repo.FindAll()
	}
	return s.repo.FindAllByUserID(userID)
}

func (s *service) GetTaskByID(taskID, userID uint) (*models.Task, error) {
	task, err := s.repo.FindByID(taskID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if task.UserID != userID {
		return nil, ErrForbidden
	}

	return task, nil
}

func (s *service) UpdateTask(taskID, userID uint, req *dto.UpdateTaskRequest) (*models.Task, error) {
	task, err := s.GetTaskByID(taskID, userID)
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

func (s *service) DeleteTask(taskID, userID uint) error {
	task, err := s.GetTaskByID(taskID, userID)
	if err != nil {
		return err
	}

	return s.repo.Delete(task.ID)
}
