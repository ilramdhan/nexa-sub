package task

import (
	"nexa-sub/backend/internal/dto"
	"nexa-sub/backend/internal/models"

	"gorm.io/gorm"
)

type Repository interface {
	Create(task *models.Task) error
	FindAll(query *dto.TaskQuery) ([]models.Task, error)
	FindAllByUserID(userID uint, query *dto.TaskQuery) ([]models.Task, error)
	FindByID(taskID uint) (*models.Task, error)
	Update(task *models.Task) error
	Delete(taskID uint) error
	Count(userID *uint, query *dto.TaskQuery) (int64, error)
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

func (r *repository) FindAll(query *dto.TaskQuery) ([]models.Task, error) {
	var tasks []models.Task
	db := r.buildQuery(r.db, nil, query, false)
	err := db.Find(&tasks).Error
	return tasks, err
}

func (r *repository) FindAllByUserID(userID uint, query *dto.TaskQuery) ([]models.Task, error) {
	var tasks []models.Task
	db := r.buildQuery(r.db, &userID, query, false)
	err := db.Find(&tasks).Error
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

func (r *repository) Count(userID *uint, query *dto.TaskQuery) (int64, error) {
	var count int64
	db := r.buildQuery(r.db.Model(&models.Task{}), userID, query, true)
	err := db.Count(&count).Error
	return count, err
}

func (r *repository) buildQuery(db *gorm.DB, userID *uint, query *dto.TaskQuery, forCount bool) *gorm.DB {
	if userID != nil {
		db = db.Where("user_id = ?", *userID)
	}

	if query.Status != "" {
		db = db.Where("status = ?", query.Status)
	}

	if query.Search != "" {
		searchQuery := "%" + query.Search + "%"
		db = db.Where("title ILIKE ? OR description ILIKE ?", searchQuery, searchQuery)
	}

	if !forCount {
		if query.SortBy != "" {
			db = db.Order(query.SortBy)
		} else {
			db = db.Order("created_at desc")
		}

		if query.Page > 0 && query.Limit > 0 {
			offset := (query.Page - 1) * query.Limit
			db = db.Offset(offset).Limit(query.Limit)
		}
	}

	return db
}
