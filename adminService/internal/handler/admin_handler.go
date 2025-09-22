package handler

import (
	"adminService/internal/clients"
	"adminService/internal/database"
	"adminService/internal/models"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AdminHandler struct {
	repo         *database.AdminRepository
	uploadClient *clients.UploadServiceClient
}

func NewAdminHandler(repo *database.AdminRepository) *AdminHandler {
	return &AdminHandler{
		repo:         repo,
		uploadClient: clients.NewUploadServiceClient(),
	}
}

// System Statistics
func (h *AdminHandler) GetSystemStats(c *gin.Context) {
	// Add headers to prevent caching
	c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
	c.Header("Pragma", "no-cache")
	c.Header("Expires", "0")

	stats, err := h.repo.GetSystemStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.AdminResponse{
			Success: false,
			Message: "Failed to get system statistics",
		})
		return
	}

	c.JSON(http.StatusOK, models.AdminResponse{
		Success: true,
		Message: "System statistics retrieved successfully",
		Data:    stats,
	})
}

// User Management
func (h *AdminHandler) GetAllUsers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	users, total, err := h.repo.GetAllUsers(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.AdminResponse{
			Success: false,
			Message: "Failed to get users",
		})
		return
	}

	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize))

	c.JSON(http.StatusOK, models.AdminResponse{
		Success: true,
		Message: "Users retrieved successfully",
		Data: models.PaginatedResponse{
			Data:       users,
			Total:      total,
			Page:       page,
			PageSize:   pageSize,
			TotalPages: totalPages,
		},
	})
}

func (h *AdminHandler) GetUser(c *gin.Context) {
	userIDStr := c.Param("id")
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.AdminResponse{
			Success: false,
			Message: "Invalid user ID",
		})
		return
	}

	user, err := h.repo.GetUserByID(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, models.AdminResponse{
			Success: false,
			Message: "User not found",
		})
		return
	}

	c.JSON(http.StatusOK, models.AdminResponse{
		Success: true,
		Message: "User retrieved successfully",
		Data:    user,
	})
}

func (h *AdminHandler) CreateUser(c *gin.Context) {
	var req models.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.AdminResponse{
			Success: false,
			Message: "Invalid request data: " + err.Error(),
		})
		return
	}

	user, err := h.repo.CreateUser(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.AdminResponse{
			Success: false,
			Message: "Failed to create user: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, models.AdminResponse{
		Success: true,
		Message: "User created successfully",
		Data:    user,
	})
}

func (h *AdminHandler) UpdateUser(c *gin.Context) {
	userIDStr := c.Param("id")
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.AdminResponse{
			Success: false,
			Message: "Invalid user ID",
		})
		return
	}

	var req models.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.AdminResponse{
			Success: false,
			Message: "Invalid request data: " + err.Error(),
		})
		return
	}

	err = h.repo.UpdateUser(userID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.AdminResponse{
			Success: false,
			Message: "Failed to update user: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.AdminResponse{
		Success: true,
		Message: "User updated successfully",
	})
}

func (h *AdminHandler) DeleteUser(c *gin.Context) {
	userIDStr := c.Param("id")
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.AdminResponse{
			Success: false,
			Message: "Invalid user ID",
		})
		return
	}

	err = h.repo.DeleteUser(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.AdminResponse{
			Success: false,
			Message: "Failed to delete user: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.AdminResponse{
		Success: true,
		Message: "User deleted successfully",
	})
}

// File Management
func (h *AdminHandler) GetAllFiles(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	files, total, err := h.repo.GetAllFiles(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.AdminResponse{
			Success: false,
			Message: "Failed to get files",
		})
		return
	}

	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize))

	c.JSON(http.StatusOK, models.AdminResponse{
		Success: true,
		Message: "Files retrieved successfully",
		Data: models.PaginatedResponse{
			Data:       files,
			Total:      total,
			Page:       page,
			PageSize:   pageSize,
			TotalPages: totalPages,
		},
	})
}

func (h *AdminHandler) DeleteFile(c *gin.Context) {
	fileIDStr := c.Param("id")
	fileID, err := uuid.Parse(fileIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.AdminResponse{
			Success: false,
			Message: "Invalid file ID",
		})
		return
	}

	var req models.DeleteFileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.AdminResponse{
			Success: false,
			Message: "Invalid request data: " + err.Error(),
		})
		return
	}

	err = h.repo.DeleteFile(fileID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.AdminResponse{
			Success: false,
			Message: "Failed to delete file: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.AdminResponse{
		Success: true,
		Message: "File deleted successfully",
	})
}

func (h *AdminHandler) GetUserQuota(c *gin.Context) {
	userIDStr := c.Param("id")
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.AdminResponse{
			Success: false,
			Message: "Invalid user ID",
		})
		return
	}

	// 1. Get the REAL-TIME used storage from the upload-service
	usedBytes, err := h.uploadClient.GetUserStorage(c.Request.Context(), userID.String())
	if err != nil {
		log.Printf("ERROR: Failed to get storage from upload-service for user %s: %v", userID, err)
		c.JSON(http.StatusServiceUnavailable, models.AdminResponse{
			Success: false,
			Message: "Could not retrieve user storage data",
		})
		return
	}

	// 2. Get the max storage limit from the local database
	maxBytes, _, err := h.repo.GetUserQuota(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, models.AdminResponse{
			Success: false,
			Message: "Quota plan not found",
		})
		return
	}

	// 3. Calculate percentage and build the final, accurate response
	var usagePercentage float64
	if maxBytes > 0 {
		usagePercentage = (float64(usedBytes) / float64(maxBytes)) * 100
	}

	c.JSON(http.StatusOK, models.AdminResponse{
		Success: true,
		Message: "Quota retrieved successfully",
		Data: map[string]interface{}{
			"max_storage_bytes":  maxBytes,
			"used_storage_bytes": usedBytes, // Use the live value
			"available_bytes":    maxBytes - usedBytes,
			"usage_percentage":   usagePercentage,
		},
	})
}

// Quota Management
func (h *AdminHandler) UpdateUserQuota(c *gin.Context) {
	userIDStr := c.Param("id")
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.AdminResponse{
			Success: false,
			Message: "Invalid user ID",
		})
		return
	}

	var req models.UpdateQuotaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.AdminResponse{
			Success: false,
			Message: "Invalid request data: " + err.Error(),
		})
		return
	}
	usedBytes, err := h.uploadClient.GetUserStorage(c.Request.Context(), userID.String())
	if err != nil {
		log.Printf("ERROR: Failed to get storage from upload-service for user %s: %v", userID, err)
		c.JSON(http.StatusServiceUnavailable, models.AdminResponse{
			Success: false,
			Message: "Could not retrieve user storage data to validate quota",
		})
		return
	}
	if req.MaxStorageBytes < usedBytes {
		errorMessage := fmt.Sprintf(
			"New quota limit cannot be less than the user's current storage usage",
		)
		c.JSON(http.StatusBadRequest, models.AdminResponse{
			Success: false,
			Message: errorMessage,
		})
		return
	}

	err = h.repo.UpdateUserQuota(userID, req.MaxStorageBytes)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.AdminResponse{
			Success: false,
			Message: "Failed to update quota: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.AdminResponse{
		Success: true,
		Message: "Quota updated successfully",
	})
}
