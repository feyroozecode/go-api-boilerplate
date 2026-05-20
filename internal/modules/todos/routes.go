package todos

import (
	"github.com/gin-gonic/gin"
)

// SetupRoutes configures the routes for the todos module
func SetupRoutes(router *gin.RouterGroup, handler *Handler, authMiddleware gin.HandlerFunc) {
	// All todo routes are protected
	todosGroup := router.Group("/todos", authMiddleware)
	{
		todosGroup.POST("", handler.CreateTodo)
		todosGroup.GET("", handler.GetTodos)
		todosGroup.GET("/:id", handler.GetTodo)
		todosGroup.PUT("/:id", handler.UpdateTodo)
		todosGroup.DELETE("/:id", handler.DeleteTodo)
	}
}
