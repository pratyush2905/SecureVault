package handler

import (
	"userService/internal/database"
	"userService/internal/models"
	"userService/internal/utils"
	"userService/internal/clients"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"log"
)

type UserHandler struct {
	repo    *database.UserRepository
	quotaMgr *utils.QuotaManager
	uploadClient *clients.UploadServiceClient
}

func NewUserHandler(repo *database.UserRepository) *UserHandler {
    return &UserHandler{
        repo:         repo,
        quotaMgr:     utils.NewQuotaManager(),
        uploadClient: clients.NewUploadServiceClient(),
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
    // 1. Get user ID from the JWT token
    userIDStr := c.MustGet("userID").(string)
    userID, err := uuid.Parse(userIDStr)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID in token"})
        return
    }

    // 2. Fetch the REAL-TIME used storage from the uploadService
    usedStorage, err := h.uploadClient.GetUserStorage(c.Request.Context(), userID.String())
    if err != nil {
        log.Printf("ERROR: Failed to fetch storage from uploadService for user %s: %v", userID, err)
        c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Could not retrieve storage statistics"})
        return
    }

    // 3. Get the user's plan limits (max storage) from the local database
    // We still call GetUserQuota, but now we only care about the `MaxStorageBytes` value from it.
    quotaPlan, err := h.repo.GetUserQuota(userID)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Quota plan not found for user"})
        return
    }
    maxStorage := quotaPlan.MaxStorageBytes

    // 4. Calculate the final response with the fresh data
    availableBytes := maxStorage - usedStorage
    if availableBytes < 0 {
        availableBytes = 0
    }

    var usagePercentage float64
    if maxStorage > 0 {
        usagePercentage = (float64(usedStorage) / float64(maxStorage)) * 100
    }

    // 5. Build and send the final, accurate response
    response := models.QuotaResponse{
        UsedStorageBytes:       usedStorage,
        MaxStorageBytes:        maxStorage,
        AvailableBytes:         availableBytes,
        UsagePercentage:        usagePercentage,
        UsedHumanReadable:      h.quotaMgr.FormatBytes(usedStorage),
        MaxHumanReadable:       h.quotaMgr.FormatBytes(maxStorage),
        AvailableHumanReadable: h.quotaMgr.FormatBytes(availableBytes),
    }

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