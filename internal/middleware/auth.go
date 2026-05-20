package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/username/go-api-boilerplate/internal/shared/utils"
)

// AuthMiddleware creates a gin middleware to protect routes
func AuthMiddleware(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			utils.ErrorResponse(c, http.StatusUnauthorized, "Missing authorization header", "Authorization header is required")
			c.Abort()
			return
		}

		// Check if it's a Bearer token
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			utils.ErrorResponse(c, http.StatusUnauthorized, "Invalid authorization format", "Format must be: Bearer <token>")
			c.Abort()
			return
		}

		tokenString := parts[1]

		// Validate token
		userID, err := utils.ValidateJWT(tokenString, jwtSecret)
		if err != nil {
			utils.ErrorResponse(c, http.StatusUnauthorized, "Invalid or expired token", err.Error())
			c.Abort()
			return
		}

		// Set user_id in the context for handlers to use
		c.Set("user_id", userID)

		c.Next()
	}
}
