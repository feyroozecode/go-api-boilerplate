package auth

import (
	"github.com/gin-gonic/gin"
)

// SetupRoutes configures the routes for the auth module
func SetupRoutes(router *gin.RouterGroup, handler *Handler, authMiddleware gin.HandlerFunc) {
	authGroup := router.Group("/auth")
	{
		authGroup.POST("/register", handler.Register)
		authGroup.POST("/login", handler.Login)
		authGroup.POST("/forgot-password", handler.ForgotPassword)
		authGroup.POST("/reset-password", handler.ResetPassword)

		// Protected route
		authGroup.GET("/me", authMiddleware, handler.Me)
	}
}
