// searchService/internal/handler/search_handler.go
package handler

import (
	"net/http"
	// "strconv"
	"time"

	"searchService/internal/database"
	"searchService/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type SearchHandler struct {
	repo *database.SearchRepository
}

func NewSearchHandler(repo *database.SearchRepository) *SearchHandler {
	return &SearchHandler{repo: repo}
}
func (h *SearchHandler) SearchFiles(c *gin.Context) {
	userID, err := uuid.Parse(c.MustGet("userID").(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	var req models.SearchRequest
	if err := c.BindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}
	const dateLayout = "2006-01-02"

	if startDateStr := c.Query("start_date"); startDateStr != "" {
		parsedDate, err := time.Parse(time.RFC3339, startDateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid start_date format. Use ISO 8601."})
			return
		}
		req.StartDate = parsedDate
	}

	if endDateStr := c.Query("end_date"); endDateStr != "" {
		parsedDate, err := time.Parse(time.RFC3339, endDateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid end_date format. Use ISO 8601."})
			return
		}
		req.EndDate = parsedDate
	}

	results, err := h.repo.SearchFiles(req, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Search failed", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, results)
}

func (h *SearchHandler) GetFilterOptions(c *gin.Context) {
	userID, err := uuid.Parse(c.MustGet("userID").(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	options, err := h.repo.GetFilterOptions(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get filter options"})
		return
	}

	c.JSON(http.StatusOK, options)
}

func (h *SearchHandler) IndexFile(c *gin.Context) {
	// Internal endpoint for file service to index files
	if c.GetHeader("X-Internal-Request") != "true" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Internal endpoint only"})
		return
	}

	var file models.FileDocument
	if err := c.ShouldBindJSON(&file); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.repo.IndexFile(file); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to index file"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "File indexed successfully"})
}

// DeleteFile is an internal endpoint to remove a file document from the index
func (h *SearchHandler) DeleteFile(c *gin.Context) {
	if c.GetHeader("X-Internal-Request") != "true" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Internal endpoint only"})
		return
	}

	idStr := c.Param("id")
	fileID, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid file ID"})
		return
	}

	if err := h.repo.DeleteFile(fileID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete file from index"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "File removed from index"})
}

func (h *SearchHandler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "healthy",
		"service":   "search",
		"timestamp": time.Now().Format(time.RFC3339),
	})
}
