package repository

import (
	"strings"
	"sync"

	"task-management-api-assessment/internal/apperr"
	"task-management-api-assessment/internal/model"
)

type MemoryTaskRepository struct {
	mu     sync.RWMutex
	tasks  map[uint]*model.Task
	nextID uint
}

func NewMemoryTaskRepository() *MemoryTaskRepository {
	return &MemoryTaskRepository{
		tasks:  make(map[uint]*model.Task),
		nextID: 1,
	}
}

func (r *MemoryTaskRepository) Create(task *model.Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	task.ID = r.nextID
	r.tasks[task.ID] = task
	r.nextID++

	return nil
}

func (r *MemoryTaskRepository) GetAll(status, search string) ([]model.Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	tasks := make([]model.Task, 0, len(r.tasks))

	for _, task := range r.tasks {
		matchesStatus := status == "" ||
			strings.EqualFold(task.Status, status)

		matchesSearch := search == "" ||
			strings.Contains(strings.ToLower(task.Title), strings.ToLower(search)) ||
			strings.Contains(strings.ToLower(task.Description), strings.ToLower(search))

		if matchesStatus && matchesSearch {
			tasks = append(tasks, *task)
		}
	}

	return tasks, nil
}

func (r *MemoryTaskRepository) GetByID(id uint) (*model.Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	task, exists := r.tasks[id]

	if !exists {
		return nil, apperr.ErrNotFound
	}

	taskCopy := *task
	return &taskCopy, nil
}

func (r *MemoryTaskRepository) Update(task *model.Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.tasks[task.ID]; !exists {
		return apperr.ErrNotFound
	}

	r.tasks[task.ID] = task
	return nil
}

func (r *MemoryTaskRepository) Delete(id uint) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.tasks[id]; !exists {
		return apperr.ErrNotFound
	}

	delete(r.tasks, id)
	return nil
}
