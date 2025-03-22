package router

import (
	"github.com/gin-gonic/gin"
	"university-task-manager/pkg/database"
	"university-task-manager/pkg/handlers"
)

// SetupRouter initializes the Gin router with all routes
func SetupRouter(db *database.DB) *gin.Engine {
	r := gin.Default()

	// Create handler
	taskHandler := handlers.NewTaskHandler(db)

	// API routes
	api := r.Group("/api")
	{
		// Task routes
		tasks := api.Group("/tasks")
		{
			tasks.GET("", taskHandler.GetTasks)
			tasks.GET("/:id", taskHandler.GetTask)
			tasks.POST("", taskHandler.CreateTask)
			tasks.PUT("/:id", taskHandler.UpdateTask)
			tasks.DELETE("/:id", taskHandler.DeleteTask)
		}
	}

	return r
} 