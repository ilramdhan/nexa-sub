package task

import (
	"nexa-sub/backend/internal/models"

	"gorm.io/gorm"
)

type Repository interface {
	Create(task *models.Task) error
	FindAll() ([]models.Task, error)
	FindAllByUserID(userID uint) ([]models.Task, error)
	FindByID(taskID uint) (*models.Task, error)
	Update(task *models.Task) error
	Delete(taskID uint) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db}
}

func (r *repository) Create(task *models.Task) error {
	return r.db.Create(task).Error
}

func (r *repository) FindAll() ([]models.Task, error) {
	var tasks []models.Task
	err := r.db.Order("created_at desc").Find(&tasks).Error
	return tasks, err
}

func (r *repository) FindAllByUserID(userID uint) ([]models.Task, error) {
	var tasks []models.Task
	err := r.db.Where("user_id = ?", userID).Order("created_at desc").Find(&tasks).Error
	return tasks, err
}

func (r *repository) FindByID(taskID uint) (*models.Task, error) {
	var task models.Task
	err := r.db.First(&task, taskID).Error
	return &task, err
}

func (r *repository) Update(task *models.Task) error {
	return r.db.Save(task).Error
}

func (r *repository) Delete(taskID uint) error {
	return r.db.Delete(&models.Task{}, taskID).Error
}
