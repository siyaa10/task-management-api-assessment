package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"task-management-api-assessment/internal/apperr"
	"task-management-api-assessment/internal/service"
)

type TaskHandler struct {
	service *service.TaskService
}

func NewTaskHandler(svc *service.TaskService) *TaskHandler {
	return &TaskHandler{
		service: svc,
	}
}

type TaskRequest struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description" binding:"required"`
	Status      string `json:"status" binding:"required"`
}

// POST /api/v1/tasks
func (h *TaskHandler) Create(c *gin.Context) {
	var req TaskRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		h.writeErrorResponse(
			c,
			http.StatusBadRequest,
			"Invalid request body",
			"Please provide valid JSON with all required fields.",
		)
		return
	}

	task, err := h.service.Create(req.Title, req.Description, req.Status)
	if err != nil {
		h.writeError(c, err)
		return
	}

	c.JSON(http.StatusCreated, task)
}

// GET /api/v1/tasks
func (h *TaskHandler) GetAll(c *gin.Context) {
	status := c.Query("status")
	search := c.Query("search")

	page := 1
	limit := 10

	if value := c.Query("page"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid page number"})
			return
		}
		page = parsed
	}

	if value := c.Query("limit"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid limit"})
			return
		}
		limit = parsed
	}

	tasks, err := h.service.GetAll(status, search, page, limit)
	if err != nil {
		h.writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, tasks)
}

// GET /api/v1/tasks/:id
func (h *TaskHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		h.writeErrorResponse(
			c,
			http.StatusBadRequest,
			"Invalid task ID",
			"Task ID must be a valid positive number.",
		)
		return
	}

	task, err := h.service.GetByID(uint(id))
	if err != nil {
		h.writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, task)
}

// PUT /api/v1/tasks/:id
func (h *TaskHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		h.writeErrorResponse(
			c,
			http.StatusBadRequest,
			"Invalid task ID",
			"Task ID must be a valid positive number.",
		)
		return
	}

	var req TaskRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	task, err := h.service.Update(
		uint(id),
		req.Title,
		req.Description,
		req.Status,
	)

	if err != nil {
		h.writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, task)
}

// DELETE /api/v1/tasks/:id
func (h *TaskHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		h.writeErrorResponse(
			c,
			http.StatusBadRequest,
			"Invalid task ID",
			"Task ID must be a valid positive number.",
		)
		return
	}

	if err := h.service.Delete(uint(id)); err != nil {
		h.writeError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

// Centralized error handling
func (h *TaskHandler) writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, apperr.ErrNotFound):
		h.writeErrorResponse(
			c,
			http.StatusNotFound,
			"Task not found",
			err.Error(),
		)

	case errors.Is(err, apperr.ErrInvalidInput):
		h.writeErrorResponse(
			c,
			http.StatusBadRequest,
			"Validation failed",
			err.Error(),
		)

	default:
		h.writeErrorResponse(
			c,
			http.StatusInternalServerError,
			"Internal server error",
			"Something went wrong. Please try again later.",
		)
	}
}
func (h *TaskHandler) writeSuccess(c *gin.Context, status int, message string, data interface{}) {
	c.JSON(status, gin.H{
		"success": true,
		"message": message,
		"data":    data,
	})
}

func (h *TaskHandler) writeErrorResponse(c *gin.Context, status int, message string, reason string) {
	c.JSON(status, gin.H{
		"success": false,
		"message": message,
		"error":   reason,
	})
}
