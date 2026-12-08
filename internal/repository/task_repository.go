package repository

import "task-management-api-assessment/internal/model"

type TaskRepository interface {
	Create(task *model.Task) error
	GetAll(status, search string) ([]model.Task, error)
	GetByID(id uint) (*model.Task, error)
	Update(task *model.Task) error
	Delete(id uint) error
}
