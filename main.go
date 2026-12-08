package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"task-management-api-assessment/internal/handler"
	"task-management-api-assessment/internal/repository"
	"task-management-api-assessment/internal/service"
)

func main() {
	// Initialize repository
	taskRepo := repository.NewMemoryTaskRepository()

	// Initialize service
	taskService := service.NewTaskService(taskRepo)

	// Initialize handler
	taskHandler := handler.NewTaskHandler(taskService)

	// Create Gin router
	router := gin.Default()

	// API version 1
	api := router.Group("/api/v1")
	{
		api.POST("/tasks", taskHandler.Create)
		api.GET("/tasks", taskHandler.GetAll)
		api.GET("/tasks/:id", taskHandler.GetByID)
		api.PUT("/tasks/:id", taskHandler.Update)
		api.DELETE("/tasks/:id", taskHandler.Delete)
	}

	// Start server
	log.Println("Task Management API running on http://localhost:8080")

	if err := router.Run(":8080"); err != nil && err != http.ErrServerClosed {
		log.Fatal("Failed to start server:", err)
	}
}
