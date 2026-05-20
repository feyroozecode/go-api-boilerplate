package todos

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/username/go-api-boilerplate/internal/shared/models"
	"github.com/username/go-api-boilerplate/internal/shared/utils"
	"gorm.io/gorm"
)

// Handler handles todo related HTTP requests
type Handler struct {
	db *gorm.DB
}

// NewHandler creates a new Todo Handler
func NewHandler(db *gorm.DB) *Handler {
	return &Handler{db: db}
}

// CreateTodo creates a new todo for the authenticated user
func (h *Handler) CreateTodo(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var req CreateTodoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err.Error())
		return
	}

	todo := models.Todo{
		UserID:      userID.(uint),
		Title:       req.Title,
		Description: req.Description,
		IsCompleted: false,
	}

	if err := h.db.Create(&todo).Error; err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create todo", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Todo created successfully", todo)
}

// GetTodos returns all todos for the authenticated user
func (h *Handler) GetTodos(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var todos []models.Todo
	if err := h.db.Where("user_id = ?", userID).Find(&todos).Error; err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch todos", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Todos fetched successfully", todos)
}

// GetTodo returns a specific todo, ensuring it belongs to the authenticated user
func (h *Handler) GetTodo(c *gin.Context) {
	userID, _ := c.Get("user_id")
	id := c.Param("id")

	var todo models.Todo
	if err := h.db.Where("id = ? AND user_id = ?", id, userID).First(&todo).Error; err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Todo not found", "todo does not exist or you do not have permission")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Todo fetched successfully", todo)
}

// UpdateTodo updates an existing todo
func (h *Handler) UpdateTodo(c *gin.Context) {
	userID, _ := c.Get("user_id")
	id := c.Param("id")

	var req UpdateTodoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err.Error())
		return
	}

	var todo models.Todo
	// Find and verify ownership
	if err := h.db.Where("id = ? AND user_id = ?", id, userID).First(&todo).Error; err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Todo not found", "todo does not exist or you do not have permission")
		return
	}

	// Update fields
	todo.Title = req.Title
	todo.Description = req.Description
	todo.IsCompleted = req.IsCompleted

	if err := h.db.Save(&todo).Error; err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update todo", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Todo updated successfully", todo)
}

// DeleteTodo deletes an existing todo
func (h *Handler) DeleteTodo(c *gin.Context) {
	userID, _ := c.Get("user_id")
	id := c.Param("id")

	var todo models.Todo
	// Find and verify ownership
	if err := h.db.Where("id = ? AND user_id = ?", id, userID).First(&todo).Error; err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Todo not found", "todo does not exist or you do not have permission")
		return
	}

	if err := h.db.Delete(&todo).Error; err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete todo", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Todo deleted successfully", nil)
}
