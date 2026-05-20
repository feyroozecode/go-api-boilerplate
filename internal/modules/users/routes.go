package users

import (
	"github.com/gin-gonic/gin"
)

// SetupRoutes configures the routes for the users module
func SetupRoutes(router *gin.RouterGroup, handler *Handler, authMiddleware gin.HandlerFunc) {
	// All user routes are protected
	usersGroup := router.Group("/users", authMiddleware)
	{
		usersGroup.GET("", handler.GetUsers)
		usersGroup.GET("/:id", handler.GetUser)
		usersGroup.PUT("/:id", handler.UpdateUser)
		usersGroup.DELETE("/:id", handler.DeleteUser)
	}
}
