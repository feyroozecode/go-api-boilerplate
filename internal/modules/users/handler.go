package users

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/username/go-api-boilerplate/internal/shared/models"
	"github.com/username/go-api-boilerplate/internal/shared/utils"
	"gorm.io/gorm"
)

// Handler handles user related HTTP requests
type Handler struct {
	db *gorm.DB
}

// NewHandler creates a new User Handler
func NewHandler(db *gorm.DB) *Handler {
	return &Handler{db: db}
}

// GetUsers godoc
// @Summary      Get all users
// @Description  Returns a list of all registered users
// @Tags         Users
// @Produce      json
// @Security     Bearer
// @Param        limit    query     int  false  "Limit"  default(10)
// @Param        offset   query     int  false  "Offset" default(0)
// @Success      200  {object}  utils.APIResponse
// @Failure      401  {object}  utils.APIResponse
// @Failure      500  {object}  utils.APIResponse
// @Router       /api/v1/users [get]
func (h *Handler) GetUsers(c *gin.Context) {
	limit := utils.ParseQueryInt(c, "limit", 10)
	offset := utils.ParseQueryInt(c, "offset", 0)

	var users []models.User
	if err := h.db.Limit(limit).Offset(offset).Find(&users).Error; err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch users", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Users fetched successfully", users)
}

// GetUser godoc
// @Summary      Get a user by ID
// @Description  Returns a specific user based on their ID
// @Tags         Users
// @Produce      json
// @Security     Bearer
// @Param        id   path      int  true  "User ID"
// @Success      200  {object}  utils.APIResponse
// @Failure      401  {object}  utils.APIResponse
// @Failure      404  {object}  utils.APIResponse
// @Router       /api/v1/users/{id} [get]
func (h *Handler) GetUser(c *gin.Context) {
	id := c.Param("id")

	var user models.User
	if err := h.db.First(&user, id).Error; err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "User not found", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "User fetched successfully", user)
}

// UpdateUser godoc
// @Summary      Update a user
// @Description  Updates a specific user's details
// @Tags         Users
// @Accept       json
// @Produce      json
// @Security     Bearer
// @Param        id       path      int                true  "User ID"
// @Param        request  body      UpdateUserRequest  true  "Updated details"
// @Success      200      {object}  utils.APIResponse
// @Failure      400      {object}  utils.APIResponse
// @Failure      401      {object}  utils.APIResponse
// @Failure      404      {object}  utils.APIResponse
// @Failure      500      {object}  utils.APIResponse
// @Router       /api/v1/users/{id} [put]
func (h *Handler) UpdateUser(c *gin.Context) {
	id := c.Param("id")

	var req UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err.Error())
		return
	}

	// Find existing user
	var user models.User
	if err := h.db.First(&user, id).Error; err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "User not found", err.Error())
		return
	}

	// Update fields
	user.Name = req.Name
	user.Email = req.Email

	if err := h.db.Save(&user).Error; err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update user", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "User updated successfully", user)
}

// DeleteUser godoc
// @Summary      Delete a user
// @Description  Deletes a specific user by ID
// @Tags         Users
// @Produce      json
// @Security     Bearer
// @Param        id   path      int  true  "User ID"
// @Success      200  {object}  utils.APIResponse
// @Failure      401  {object}  utils.APIResponse
// @Failure      404  {object}  utils.APIResponse
// @Failure      500  {object}  utils.APIResponse
// @Router       /api/v1/users/{id} [delete]
func (h *Handler) DeleteUser(c *gin.Context) {
	id := c.Param("id")

	// Verify user exists first
	var user models.User
	if err := h.db.First(&user, id).Error; err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "User not found", err.Error())
		return
	}

	if err := h.db.Delete(&user).Error; err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete user", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "User deleted successfully", nil)
}
