package service

import (
	"fmt"
	"strings"
	"time"

	"task-management-api-assessment/internal/apperr"
	"task-management-api-assessment/internal/model"
	"task-management-api-assessment/internal/repository"
)

type TaskService struct {
	repo repository.TaskRepository
}

func NewTaskService(repo repository.TaskRepository) *TaskService {
	return &TaskService{
		repo: repo,
	}
}

func (s *TaskService) Create(title, description, status string) (*model.Task, error) {
	title = strings.TrimSpace(title)
	description = strings.TrimSpace(description)
	status = strings.TrimSpace(status)

	if title == "" || description == "" {
		return nil, fmt.Errorf("%w: title and description cannot be empty", apperr.ErrInvalidInput)
	}

	if !strings.EqualFold(status, "Pending") &&
		!strings.EqualFold(status, "Completed") {
		return nil, apperr.ErrInvalidInput
	}

	task := &model.Task{
		Title:       title,
		Description: description,
		Status:      strings.ToLower(status),
		CreatedAt:   time.Now().UTC(),
	}

	if strings.EqualFold(status, "Pending") {
		task.Status = "Pending"
	} else {
		task.Status = "Completed"
	}

	if err := s.repo.Create(task); err != nil {
		return nil, err
	}

	return task, nil
}

func (s *TaskService) GetAll(status, search string, page, limit int) ([]model.Task, error) {
	status = strings.TrimSpace(status)

	if status != "" &&
		!strings.EqualFold(status, "Pending") &&
		!strings.EqualFold(status, "Completed") {
		return nil, apperr.ErrInvalidInput
	}

	if page < 1 {
		return nil, fmt.Errorf("%w: page must be at least 1", apperr.ErrInvalidInput)
	}

	if limit < 1 || limit > 100 {
		return nil, fmt.Errorf("%w: limit must be between 1 and 100", apperr.ErrInvalidInput)
	}

	tasks, err := s.repo.GetAll(status, search)
	if err != nil {
		return nil, err
	}

	start := (page - 1) * limit

	if start >= len(tasks) {
		return []model.Task{}, nil
	}

	end := start + limit
	if end > len(tasks) {
		end = len(tasks)
	}

	return tasks[start:end], nil
}

func (s *TaskService) GetByID(id uint) (*model.Task, error) {
	return s.repo.GetByID(id)
}

func (s *TaskService) Update(id uint, title, description, status string) (*model.Task, error) {
	title = strings.TrimSpace(title)
	description = strings.TrimSpace(description)
	status = strings.TrimSpace(status)

	if title == "" || description == "" {
		return nil, apperr.ErrInvalidInput
	}

	if !strings.EqualFold(status, "Pending") &&
		!strings.EqualFold(status, "Completed") {
		return nil, fmt.Errorf("%w: status must be Pending or Completed", apperr.ErrInvalidInput)
	}

	task, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	task.Title = title
	task.Description = description

	if strings.EqualFold(status, "Pending") {
		task.Status = "Pending"
	} else {
		task.Status = "Completed"
	}

	if err := s.repo.Update(task); err != nil {
		return nil, err
	}

	return task, nil
}

func (s *TaskService) Delete(id uint) error {
	return s.repo.Delete(id)
}
