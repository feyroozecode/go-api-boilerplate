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
	"golang.org/x/time/rate"
	"gorm.io/gorm"

	"github.com/gin-contrib/cors"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	_ "github.com/username/go-api-boilerplate/docs"
)

// SetupRouter initializes the Gin router and registers all routes
func SetupRouter(db *gorm.DB, cfg *config.Config) *gin.Engine {
	// Create a default gin router
	router := gin.Default()

	// Global Middlewares
	corsConfig := cors.DefaultConfig()
	corsConfig.AllowAllOrigins = true
	corsConfig.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}
	router.Use(cors.New(corsConfig))

	// Rate Limiting (e.g., 5 requests per second, burst of 10)
	limiter := middleware.NewIPRateLimiter(rate.Limit(5), 10)
	router.Use(middleware.RateLimitMiddleware(limiter))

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

	// Serve frontend static files (registered last so API routes take precedence)
	router.StaticFS("/", http.Dir("./frontend"))

	return router
}
