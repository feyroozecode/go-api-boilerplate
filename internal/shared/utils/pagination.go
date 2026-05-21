package utils

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

// ParseQueryInt parses a query parameter to an integer with a fallback default value
func ParseQueryInt(c *gin.Context, key string, defaultValue int) int {
	valStr := c.Query(key)
	if valStr == "" {
		return defaultValue
	}

	val, err := strconv.Atoi(valStr)
	if err != nil {
		return defaultValue
	}

	return val
}
