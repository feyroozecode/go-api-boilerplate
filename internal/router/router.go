package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/username/go-api-boilerplate/internal/config"
	"github.com/username/go-api-boilerplate/internal/middleware"
	"github.com/username/go-api-boilerplate/internal/modules/auth"
	"github.com/username/go-api-boilerplate/internal/modules/todos"
	"github.com/username/go-api-boilerplate/internal/modules/users"
	"github.com/username/go-api-boilerplate/internal/shared/utils"
	"gorm.io/gorm"

	_ "github.com/username/go-api-boilerplate/docs"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// SetupRouter initializes the Gin router and registers all routes
func SetupRouter(db *gorm.DB, cfg *config.Config) *gin.Engine {
	// Create a default gin router
	router := gin.Default()

	// Global Middlewares can be added here (e.g., CORS, Logger)

	// Swagger documentation route
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// API Version 1 Group
	v1 := router.Group("/api/v1")
	{
		// Health check route
		v1.GET("/health", func(c *gin.Context) {
			utils.SuccessResponse(c, http.StatusOK, "API is running smoothly", nil)
		})

		// Initialize Handlers
		authHandler := auth.NewHandler(db, cfg)
		usersHandler := users.NewHandler(db)
		todosHandler := todos.NewHandler(db)

		// Setup Auth Middleware
		authMiddleware := middleware.AuthMiddleware(cfg.JWTSecret)

		// Setup Routes for each module
		auth.SetupRoutes(v1, authHandler, authMiddleware)
		users.SetupRoutes(v1, usersHandler, authMiddleware)
		todos.SetupRoutes(v1, todosHandler, authMiddleware)
	}

	return router
}
