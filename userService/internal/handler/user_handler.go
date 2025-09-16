package handler

import (
	"userService/internal/database"
	"userService/internal/models"
	"userService/internal/utils"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"log"
)

type UserHandler struct {
	repo    *database.UserRepository
	quotaMgr *utils.QuotaManager
}

func NewUserHandler(repo *database.UserRepository) *UserHandler {
	return &UserHandler{
		repo:     repo,
		quotaMgr: utils.NewQuotaManager(),
	}
}

func (h *UserHandler) GetProfile(c *gin.Context) {
	userID, err := uuid.Parse(c.MustGet("userID").(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	profile, err := h.repo.GetUserProfile(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Profile not found"})
		return
	}

	c.JSON(http.StatusOK, profile)
}

func (h *UserHandler) GetQuota(c *gin.Context) {
    userIDStr := c.MustGet("userID").(string)
    log.Printf("DEBUG: Raw userID from token: %s", userIDStr)
    
    userID, err := uuid.Parse(userIDStr)
    if err != nil {
        log.Printf("DEBUG: Error parsing UUID: %v", err)
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
        return
    }
    
    log.Printf("DEBUG: Parsed userID: %s", userID.String())
    
    quota, err := h.repo.GetUserQuota(userID)
    if err != nil {
        log.Printf("DEBUG: Database error for user %s: %v", userID.String(), err)
        c.JSON(http.StatusNotFound, gin.H{"error": "Quota not found"})
        return
    }
    
    log.Printf("DEBUG: Found quota: %+v", quota)
    
    response := h.quotaMgr.GetQuotaResponse(quota)
    response.UsedHumanReadable = h.quotaMgr.FormatBytes(quota.UsedStorageBytes)
    response.MaxHumanReadable = h.quotaMgr.FormatBytes(quota.MaxStorageBytes)
    response.AvailableHumanReadable = h.quotaMgr.FormatBytes(response.AvailableBytes)

    c.JSON(http.StatusOK, response)
}

func (h *UserHandler) ValidateQuota(c *gin.Context) {
	userID, err := uuid.Parse(c.MustGet("userID").(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	fileSizeStr := c.Query("file_size")
	fileSize, err := strconv.ParseInt(fileSizeStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid file size"})
		return
	}

	quota, err := h.repo.GetUserQuota(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Quota not found"})
		return
	}

	if err := h.quotaMgr.CheckQuota(quota.UsedStorageBytes, quota.MaxStorageBytes, fileSize); err != nil {
		c.JSON(http.StatusForbidden, gin.H{
			"error":   "Quota exceeded",
			"details": err.Error(),
			"quota":   h.quotaMgr.GetQuotaResponse(quota),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"valid": true,
		"quota": h.quotaMgr.GetQuotaResponse(quota),
	})
}

func (h *UserHandler) UpdateProfile(c *gin.Context) {
	userID, err := uuid.Parse(c.MustGet("userID").(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	var req models.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.repo.UpdateProfile(userID, req.FullName); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update profile"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Profile updated successfully"})
}

func (h *UserHandler) UpdateSettings(c *gin.Context) {
	userID, err := uuid.Parse(c.MustGet("userID").(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	var req models.UpdateSettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	settings := models.UserSettings{
		Notifications: req.Notifications,
		Theme:         req.Theme,
	}

	if err := h.repo.UpdateSettings(userID, settings); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update settings"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Settings updated successfully"})
}

func (h *UserHandler) GetStorageStats(c *gin.Context) {
	userID, err := uuid.Parse(c.MustGet("userID").(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	stats, err := h.repo.GetStorageStats(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Storage stats not found"})
		return
	}

	c.JSON(http.StatusOK, stats)
}

func (h *UserHandler) CreateUserProfileInternal(c *gin.Context) {
    // Only allow internal requests
    if c.GetHeader("X-Internal-Request") != "true" {
        c.JSON(http.StatusForbidden, gin.H{"error": "Internal endpoint only"})
        return
    }
    
    userIDStr := c.GetHeader("X-User-ID")
    if userIDStr == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "User ID required"})
        return
    }
    
    userID, err := uuid.Parse(userIDStr)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
        return
    }
    
    // Create user profile
    if err := h.repo.CreateUserProfile(userID); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create profile"})
        return
    }
    
    // Create user quota
    if err := h.repo.CreateUserQuota(userID); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create quota"})
        return
    }
    
    c.JSON(http.StatusCreated, gin.H{"message": "User profile created successfully"})
}