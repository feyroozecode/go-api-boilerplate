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

// CreateTodo godoc
// @Summary      Create a new todo
// @Description  Creates a new todo linked to the authenticated user
// @Tags         Todos
// @Accept       json
// @Produce      json
// @Security     Bearer
// @Param        request  body      CreateTodoRequest  true  "Todo details"
// @Success      201      {object}  utils.APIResponse
// @Failure      400      {object}  utils.APIResponse
// @Failure      401      {object}  utils.APIResponse
// @Failure      500      {object}  utils.APIResponse
// @Router       /api/v1/todos [post]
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

// GetTodos godoc
// @Summary      Get all todos
// @Description  Returns a list of all todos for the authenticated user
// @Tags         Todos
// @Produce      json
// @Security     Bearer
// @Param        limit    query     int  false  "Limit"  default(10)
// @Param        offset   query     int  false  "Offset" default(0)
// @Success      200  {object}  utils.APIResponse
// @Failure      401  {object}  utils.APIResponse
// @Failure      500  {object}  utils.APIResponse
// @Router       /api/v1/todos [get]
func (h *Handler) GetTodos(c *gin.Context) {
	userID, _ := c.Get("user_id")
	limit := utils.ParseQueryInt(c, "limit", 10)
	offset := utils.ParseQueryInt(c, "offset", 0)

	var todos []models.Todo
	if err := h.db.Where("user_id = ?", userID).Limit(limit).Offset(offset).Find(&todos).Error; err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch todos", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Todos fetched successfully", todos)
}

// GetTodo godoc
// @Summary      Get a specific todo
// @Description  Returns a specific todo by ID for the authenticated user
// @Tags         Todos
// @Produce      json
// @Security     Bearer
// @Param        id   path      int  true  "Todo ID"
// @Success      200  {object}  utils.APIResponse
// @Failure      401  {object}  utils.APIResponse
// @Failure      404  {object}  utils.APIResponse
// @Router       /api/v1/todos/{id} [get]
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

// UpdateTodo godoc
// @Summary      Update a todo
// @Description  Updates a specific todo by ID for the authenticated user
// @Tags         Todos
// @Accept       json
// @Produce      json
// @Security     Bearer
// @Param        id       path      int                true  "Todo ID"
// @Param        request  body      UpdateTodoRequest  true  "Updated details"
// @Success      200      {object}  utils.APIResponse
// @Failure      400      {object}  utils.APIResponse
// @Failure      401      {object}  utils.APIResponse
// @Failure      404      {object}  utils.APIResponse
// @Failure      500      {object}  utils.APIResponse
// @Router       /api/v1/todos/{id} [put]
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

// DeleteTodo godoc
// @Summary      Delete a todo
// @Description  Deletes a specific todo by ID for the authenticated user
// @Tags         Todos
// @Produce      json
// @Security     Bearer
// @Param        id   path      int  true  "Todo ID"
// @Success      200  {object}  utils.APIResponse
// @Failure      401  {object}  utils.APIResponse
// @Failure      404  {object}  utils.APIResponse
// @Failure      500  {object}  utils.APIResponse
// @Router       /api/v1/todos/{id} [delete]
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
