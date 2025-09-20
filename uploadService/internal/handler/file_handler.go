package handler

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"uploadService/internal/database"
	"uploadService/internal/models"
	"uploadService/internal/utils"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type FileHandler struct {
	repo         database.FileRepository
	storagePath  string
	searchClient *utils.SearchClient
}

func NewFileHandler(repo database.FileRepository) *FileHandler {
	// Create storage directory if it doesn't exist
	storagePath := os.Getenv("STORAGE_PATH")
	if storagePath == "" {
		storagePath = "./uploads"
	}
	os.MkdirAll(storagePath, 0755)

	// Initialize search client
	searchServiceURL := os.Getenv("SEARCH_SERVICE_URL")
	searchClient := utils.NewSearchClient(searchServiceURL)

	return &FileHandler{
		repo:         repo,
		storagePath:  storagePath,
		searchClient: searchClient,
	}
}

// UploadFile handles file upload with deduplication and security validation
func (h *FileHandler) UploadFile(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()
    requestID := generateRequestID()

    // Get user info from middleware
    userIDStr := r.Header.Get("X-User-ID")
    // ... (user ID parsing remains the same) ...
    userID, err := uuid.Parse(userIDStr)
    if err != nil {
        h.sendError(w, "Invalid user ID format", err, http.StatusBadRequest)
        return
    }

    // Validate file upload first
    header, err := utils.ValidateFileUpload(r)

    // Create a safe variable for the filename to use in logs, even if header is nil
    var filename string
    if header != nil {
        filename = header.Filename
    }

    // Now, check the validation error
    if err != nil {
        utils.Warn("File upload validation failed", map[string]interface{}{
            "request_id": requestID,
            "user_id":    userID.String(),
            "filename":   filename, // Use the safe variable here
            "error":      err.Error(),
        })
        h.sendError(w, "File validation failed", err, http.StatusBadRequest)
        return
    }

    // Add a sanity check in case validation somehow passed but the header is still nil
    if header == nil {
        h.sendError(w, "No valid file header found in request", nil, http.StatusBadRequest)
        return
    }

    // Get file from form, using the correct form field key
    file, _, err := r.FormFile("file") // IMPORTANT: Ensure this key matches the frontend
    if err != nil {
        utils.Error("Failed to get file from form", err, map[string]interface{}{
            "request_id": requestID,
            "user_id":    userID.String(),
            "filename":   filename, // Use the safe variable here
        })
        h.sendError(w, "Error getting file from form", err, http.StatusBadRequest)
        return
    }
    defer file.Close()


	ctx := r.Context()

	// Read file data and calculate hash
	fileData, err := io.ReadAll(file)
	if err != nil {
		h.sendError(w, "Error reading file", err, http.StatusInternalServerError)
		return
	}

	hash := sha256.Sum256(fileData)
	hashString := fmt.Sprintf("%x", hash)
	fileSize := int64(len(fileData))

	// Check user storage quota
	defaultQuota := int64(10 * 1024 * 1024) // 10MB default
	currentUsage, err := h.repo.GetUserStorageUsage(ctx, userID)
	if err != nil {
		h.sendError(w, "Error checking storage quota", err, http.StatusInternalServerError)
		return
	}

	if currentUsage+fileSize > defaultQuota {
		h.sendError(w, "Storage quota exceeded",
			fmt.Errorf("current usage: %d bytes, attempted upload: %d bytes, quota: %d bytes",
				currentUsage, fileSize, defaultQuota), http.StatusForbidden)
		return
	}

	// Check for existing content (Deduplication)
	existingContent, err := h.repo.GetFileContentByHash(ctx, hashString)
	if err != nil {
		h.sendError(w, "Error checking for existing file", err, http.StatusInternalServerError)
		return
	}

	var contentID uuid.UUID
	var isDuplicate bool

	if existingContent != nil {
		// File exists - increment reference count
		isDuplicate = true
		err = h.repo.IncrementFileContentReferenceCount(ctx, existingContent.ID)
		if err != nil {
			h.sendError(w, "Error updating reference count", err, http.StatusInternalServerError)
			return
		}
		contentID = existingContent.ID
	} else {
		// New file - save to storage and create database record
		isDuplicate = false

		// Save file to storage
		filePath := filepath.Join(h.storagePath, hashString)
		err = os.WriteFile(filePath, fileData, 0644)
		if err != nil {
			h.sendError(w, "Error saving file to storage", err, http.StatusInternalServerError)
			return
		}

		// Create file content record
		newContent := &models.FileContent{
			SHA256Hash: hashString,
			Size:       fileSize,
		}
		err = h.repo.CreateFileContent(ctx, newContent)
		if err != nil {
			// Clean up the saved file if database operation fails
			os.Remove(filePath)
			h.sendError(w, "Error creating file content record", err, http.StatusInternalServerError)
			return
		}
		contentID = newContent.ID
	}

	// Create user file record
	newUserFile := &models.UserFile{
		UserID:        userID,
		FileContentID: contentID,
		OriginalName:  header.Filename,
		MimeType:      header.Header.Get("Content-Type"),
	}

	err = h.repo.CreateUserFile(ctx, newUserFile)
	if err != nil {
		h.sendError(w, "Error creating user file record", err, http.StatusInternalServerError)
		return
	}

	// Index file in search service
	go h.indexFileInSearch(newUserFile, userID, header.Filename, header.Header.Get("Content-Type"), hashString, fileSize)

	// Log successful upload
	duration := time.Since(startTime)
	utils.LogFileUpload(header.Filename, userID.String(), requestID, fileSize, duration, true)

	// Return success response
	response := models.UploadResponse{
		Message:     "File uploaded successfully",
		FileID:      newUserFile.ID,
		UserID:      userID,
		FileName:    header.Filename,
		Size:        fileSize,
		Sha256Hash:  hashString,
		IsDuplicate: isDuplicate,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

// UploadMultipleFiles handles multiple file upload with deduplication and security validation
func (h *FileHandler) UploadMultipleFiles(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()
	requestID := generateRequestID()

	// Get user info from middleware
	userIDStr := r.Header.Get("X-User-ID")
	if userIDStr == "" {
		utils.Error("Multiple upload attempt without user ID", nil, map[string]interface{}{
			"request_id": requestID,
			"ip":         getClientIP(r),
		})
		h.sendError(w, "User authentication required", nil, http.StatusUnauthorized)
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		utils.Error("Invalid user ID format", err, map[string]interface{}{
			"request_id": requestID,
			"user_id":    userIDStr,
		})
		h.sendError(w, "Invalid user ID format", err, http.StatusBadRequest)
		return
	}

	// Validate multiple file upload with comprehensive security checks
	fileHeaders, err := utils.ValidateMultipleFileUpload(r)
	if err != nil {
		utils.Warn("Multiple file upload validation failed", map[string]interface{}{
			"request_id": requestID,
			"user_id":    userID.String(),
			"file_count": len(fileHeaders),
			"error":      err.Error(),
		})
		h.sendError(w, "File validation failed", err, http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	var results []models.UploadResult
	var totalSize, totalSaved int64
	var duplicatesFound int

	// Check user storage quota for all files
	defaultQuota := int64(10 * 1024 * 1024) // 10MB default
	currentUsage, err := h.repo.GetUserStorageUsage(ctx, userID)
	if err != nil {
		h.sendError(w, "Error checking storage quota", err, http.StatusInternalServerError)
		return
	}

	// Calculate total size of all files
	var totalUploadSize int64
	for _, header := range fileHeaders {
		totalUploadSize += header.Size
	}

	if currentUsage+totalUploadSize > defaultQuota {
		h.sendError(w, "Storage quota exceeded",
			fmt.Errorf("current usage: %d bytes, attempted upload: %d bytes, quota: %d bytes",
				currentUsage, totalUploadSize, defaultQuota), http.StatusForbidden)
		return
	}

	// Process each file
	for _, header := range fileHeaders {
		result := models.UploadResult{
			FileName: header.Filename,
			Size:     header.Size,
		}

		// Open the file from the multipart form
		file, err := header.Open()
		if err != nil {
			result.Success = false
			result.Error = "Failed to open file: " + err.Error()
			results = append(results, result)
			continue
		}

		// Read file data and calculate hash
		fileData, err := io.ReadAll(file)
		file.Close()
		if err != nil {
			result.Success = false
			result.Error = "Error reading file: " + err.Error()
			results = append(results, result)
			continue
		}

		hash := sha256.Sum256(fileData)
		hashString := fmt.Sprintf("%x", hash)
		result.Sha256Hash = hashString

		// Check for existing content (Deduplication)
		existingContent, err := h.repo.GetFileContentByHash(ctx, hashString)
		if err != nil {
			result.Success = false
			result.Error = "Error checking for existing file: " + err.Error()
			results = append(results, result)
			continue
		}

		var contentID uuid.UUID
		var isDuplicate bool

		if existingContent != nil {
			// File exists - increment reference count
			isDuplicate = true
			duplicatesFound++
			err = h.repo.IncrementFileContentReferenceCount(ctx, existingContent.ID)
			if err != nil {
				result.Success = false
				result.Error = "Error updating reference count: " + err.Error()
				results = append(results, result)
				continue
			}
			contentID = existingContent.ID
			totalSaved += header.Size
		} else {
			// New file - save to storage and create database record
			isDuplicate = false

			// Save file to storage
			filePath := filepath.Join(h.storagePath, hashString)
			err = os.WriteFile(filePath, fileData, 0644)
			if err != nil {
				result.Success = false
				result.Error = "Error saving file to storage: " + err.Error()
				results = append(results, result)
				continue
			}

			// Create file content record
			newContent := &models.FileContent{
				SHA256Hash: hashString,
				Size:       header.Size,
			}
			err = h.repo.CreateFileContent(ctx, newContent)
			if err != nil {
				// Clean up the saved file if database operation fails
				os.Remove(filePath)
				result.Success = false
				result.Error = "Error creating file content record: " + err.Error()
				results = append(results, result)
				continue
			}
			contentID = newContent.ID
		}

		// Create user file record
		newUserFile := &models.UserFile{
			UserID:        userID,
			FileContentID: contentID,
			OriginalName:  header.Filename,
			MimeType:      header.Header.Get("Content-Type"),
		}

		err = h.repo.CreateUserFile(ctx, newUserFile)
		if err != nil {
			result.Success = false
			result.Error = "Error creating user file record: " + err.Error()
			results = append(results, result)
			continue
		}

		// Index file in search service
		go h.indexFileInSearch(newUserFile, userID, header.Filename, header.Header.Get("Content-Type"), hashString, header.Size)

		// Success
		result.Success = true
		result.FileID = &newUserFile.ID
		result.IsDuplicate = isDuplicate
		totalSize += header.Size

		results = append(results, result)
	}

	// Calculate summary
	successCount := 0
	failureCount := 0
	for _, result := range results {
		if result.Success {
			successCount++
		} else {
			failureCount++
		}
	}

	var deduplicationRate float64
	if totalSize > 0 {
		deduplicationRate = float64(totalSaved) / float64(totalSize) * 100
	}

	// Log multiple file upload
	duration := time.Since(startTime)
	utils.LogFileUpload(fmt.Sprintf("%d files", len(fileHeaders)), userID.String(), requestID, totalSize, duration, successCount > 0)

	// Return success response
	response := models.MultipleUploadResponse{
		Message:      fmt.Sprintf("Processed %d files: %d successful, %d failed", len(fileHeaders), successCount, failureCount),
		TotalFiles:   len(fileHeaders),
		SuccessCount: successCount,
		FailureCount: failureCount,
		Results:      results,
		Summary: models.UploadSummary{
			TotalSize:         totalSize,
			TotalSaved:        totalSaved,
			DeduplicationRate: deduplicationRate,
			DuplicatesFound:   duplicatesFound,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	if failureCount == 0 {
		w.WriteHeader(http.StatusCreated)
	} else if successCount > 0 {
		w.WriteHeader(http.StatusPartialContent)
	} else {
		w.WriteHeader(http.StatusBadRequest)
	}
	json.NewEncoder(w).Encode(response)
}

// ListFiles returns all files for a user
func (h *FileHandler) ListFiles(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userIDStr := r.URL.Query().Get("user_id")
	if userIDStr == "" {
		h.sendError(w, "User ID is required", nil, http.StatusBadRequest)
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		h.sendError(w, "Invalid user ID format", err, http.StatusBadRequest)
		return
	}

	files, err := h.repo.GetUserFiles(ctx, userID)
	if err != nil {
		h.sendError(w, "Error retrieving files", err, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(files)
}

// GetFile returns file details or serves file download
func (h *FileHandler) GetFile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	vars := mux.Vars(r)
	fileID, err := uuid.Parse(vars["id"])
	if err != nil {
		h.sendError(w, "Invalid file ID", err, http.StatusBadRequest)
		return
	}

	userFile, err := h.repo.GetUserFileByID(ctx, fileID)
	if err != nil {
		h.sendError(w, "File not found", err, http.StatusNotFound)
		return
	}

	// Check if user has access to this file
	// For now we just return the file info without access control
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(userFile)
}

// ctxWriter wraps http.ResponseWriter and context for cancellation-aware writes
type ctxWriter struct {
	w   http.ResponseWriter
	ctx context.Context
}

func (cw *ctxWriter) Write(p []byte) (int, error) {
	select {
	case <-cw.ctx.Done():
		return 0, cw.ctx.Err()
	default:
		n, err := cw.w.Write(p)
		if f, ok := cw.w.(http.Flusher); ok {
			f.Flush()
		}
		return n, err
	}
}

// DownloadFile serves the actual file for download
func (h *FileHandler) DownloadFile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	vars := mux.Vars(r)
	fileID, err := uuid.Parse(vars["id"])
	if err != nil {
		h.sendError(w, "Invalid file ID", err, http.StatusBadRequest)
		return
	}

	userFile, err := h.repo.GetUserFileByID(ctx, fileID)
	if err != nil {
		h.sendError(w, "File not found", err, http.StatusNotFound)
		return
	}

	// Check if file is public - if not, require authentication
	if !userFile.IsPublic {
		// Extract user ID from headers (added by AuthMiddleware)
		userIDStr := r.Header.Get("X-User-ID")
		if userIDStr == "" {
			h.sendError(w, "Authentication required", nil, http.StatusUnauthorized)
			return
		}

		// Verify the requesting user owns the file (for private files)
		requestingUserID, err := uuid.Parse(userIDStr)
		if err != nil || requestingUserID != userFile.UserID {
			h.sendError(w, "Access denied", nil, http.StatusForbidden)
			return
		}
	}

	filePath := filepath.Join(h.storagePath, userFile.Content.SHA256Hash)
	file, err := os.Open(filePath)
	if err != nil {
		h.sendError(w, "Error opening file", err, http.StatusInternalServerError)
		return
	}
	defer file.Close()

	// Set headers for download
	w.Header().Set("Content-Type", userFile.MimeType)
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", userFile.OriginalName))
	w.Header().Set("Content-Length", strconv.FormatInt(userFile.Content.Size, 10))

	// Wrap ResponseWriter to respect context cancellation
	cw := &ctxWriter{w: w, ctx: ctx}

	// Stream the file
	bytesCopied, err := io.Copy(cw, file)
	if err != nil {
		// Only log error if client disconnected
		if ctx.Err() != context.Canceled {
			h.sendError(w, "Error streaming file", err, http.StatusInternalServerError)
		}
		return
	}

	// Increment download count only if fully delivered
	if bytesCopied == userFile.Content.Size {
		_ = h.repo.IncrementDownloadCount(ctx, fileID)
	}
}

// DeleteFile handles file deletion
func (h *FileHandler) DeleteFile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	vars := mux.Vars(r)
	fileID, err := uuid.Parse(vars["id"])
	if err != nil {
		h.sendError(w, "Invalid file ID", err, http.StatusBadRequest)
		return
	}

	// Enforce authenticated user from middleware
	userIDStr := r.Header.Get("X-User-ID")
	if userIDStr == "" {
		h.sendError(w, "User authentication required", nil, http.StatusUnauthorized)
		return
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		h.sendError(w, "Invalid user ID format", err, http.StatusBadRequest)
		return
	}

	// Perform transactional deletion with reference counting
	contentHash, removedContent, err := h.repo.DeleteUserFile(ctx, fileID, userID)
	if err != nil {
		h.sendError(w, "Error deleting file", err, http.StatusInternalServerError)
		return
	}

	// If content is no longer referenced, remove from disk
	if removedContent && contentHash != "" {
		filePath := filepath.Join(h.storagePath, contentHash)
		_ = os.Remove(filePath)
	}

	// Best-effort: remove from search index (document id == user_file id)
	_ = h.searchClient.DeleteFile(fileID.String())

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message":         "File deleted successfully",
		"file_id":         fileID.String(),
		"content_removed": removedContent,
	})
}

// GetStats returns storage statistics
func (h *FileHandler) GetStats(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userIDStr := r.URL.Query().Get("user_id")
	if userIDStr == "" {
		h.sendError(w, "User ID is required", nil, http.StatusBadRequest)
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		h.sendError(w, "Invalid user ID format", err, http.StatusBadRequest)
		return
	}

	// Get comprehensive storage statistics
	stats, err := h.repo.GetStorageStats(ctx, userID)
	if err != nil {
		h.sendError(w, "Error calculating storage statistics", err, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(stats)
}

// Helper function for error responses
func (h *FileHandler) sendError(w http.ResponseWriter, message string, err error, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	errorResponse := map[string]interface{}{
		"error":      message,
		"status":     statusCode,
		"timestamp":  time.Now().Format(time.RFC3339),
		"request_id": generateRequestID(),
	}

	if err != nil {
		errorResponse["details"] = err.Error()
	}

	json.NewEncoder(w).Encode(errorResponse)
}

// indexFileInSearch indexes the uploaded file in the search service
func (h *FileHandler) indexFileInSearch(userFile *models.UserFile, userID uuid.UUID, originalName, mimeType, hashString string, fileSize int64) {
	// Extract content for searchable text (basic implementation)
	content := h.extractFileContent(hashString, mimeType)

	// Create search document
	searchDoc := utils.FileDocument{
		ID:           userFile.ID.String(),
		UserID:       userID.String(),
		Filename:     hashString, // Use hash as filename
		OriginalName: originalName,
		MIMEType:     mimeType,
		Size:         fileSize,
		UploadedAt:   userFile.UploadedAt,
		IsPublic:     false, // Default to private
		UploaderName: "",    // Will be populated from user service if needed
		Tags:         []string{},
		Content:      content,
	}

	// Index in search service
	if err := h.searchClient.IndexFile(searchDoc); err != nil {
		fmt.Printf("Failed to index file %s in search service: %v\n", userFile.ID.String(), err)
	}
}

// extractFileContent extracts searchable text from file content
func (h *FileHandler) extractFileContent(hash, mimeType string) string {
	filePath := filepath.Join(h.storagePath, hash)

	// For now, return empty content - can be enhanced later for text extraction
	// This would involve reading the file and extracting text based on MIME type
	// For example: PDF text extraction, plain text files, etc.

	switch mimeType {
	case "text/plain":
		// Read plain text files
		if content, err := os.ReadFile(filePath); err == nil {
			return string(content)
		}
	case "application/pdf":
		// PDF text extraction would go here
		// For now, return empty
		return ""
	default:
		// For other file types, return empty content
		return ""
	}

	return ""
}

// Helper functions for security and logging
func generateRequestID() string {
	return uuid.New().String()
}

func getClientIP(r *http.Request) string {
	// Check X-Forwarded-For header first (for load balancers/proxies)
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		return xff
	}
	// Check X-Real-IP header
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}
	// Fall back to RemoteAddr
	ip := r.RemoteAddr
	if ip == "" {
		return "unknown"
	}
	return ip
}
func (h *FileHandler) GetPublicFile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	vars := mux.Vars(r)
	fileID, err := uuid.Parse(vars["id"])
	if err != nil {
		h.sendError(w, "Invalid file ID", err, http.StatusBadRequest)
		return
	}

	userFile, err := h.repo.GetUserFileByID(ctx, fileID)
	if err != nil {
		h.sendError(w, "File not found", err, http.StatusNotFound)
		return
	}

	// Only allow access if file is public
	if !userFile.IsPublic {
		h.sendError(w, "File is not publicly accessible", nil, http.StatusForbidden)
		return
	}

	// Return file metadata
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(userFile)
}

func (h *FileHandler) TogglePublicLink(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	fileID, err := uuid.Parse(vars["id"])
	if err != nil {
		h.sendError(w, "Invalid file ID", err, http.StatusBadRequest)
		return
	}

	userIDStr := r.Header.Get("X-User-ID")
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		h.sendError(w, "Invalid user ID", err, http.StatusUnauthorized)
		return
	}

	var body struct {
		IsPublic bool `json:"is_public"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		h.sendError(w, "Invalid request body", err, http.StatusBadRequest)
		return
	}

	// Update DB
	if err := h.repo.UpdateSharing(r.Context(), fileID, userID, body.IsPublic); err != nil {
		h.sendError(w, "Failed to update sharing", err, http.StatusForbidden)
		return
	}

	// Generate the public URL only if making public
	var publicURL string
	if body.IsPublic {
		baseURL := os.Getenv("BASE_URL")
		if baseURL == "" {
			baseURL = "http://localhost:8083" // default
		}
		publicURL = fmt.Sprintf("%s/api/public/files/%s", baseURL, fileID)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message":    "File visibility updated",
		"is_public":  body.IsPublic,
		"public_url": publicURL,
	})
}

func (h *FileHandler) ServePublicFile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	fileID, err := uuid.Parse(vars["id"])
	if err != nil {
		h.sendError(w, "Invalid file ID", err, http.StatusBadRequest)
		return
	}

	// Fetch file if it is public
	userFile, err := h.repo.GetPublicFile(ctx, fileID)
	if err != nil {
		h.sendError(w, "File not found or not publicly accessible", err, http.StatusNotFound)
		return
	}

	filePath := filepath.Join(h.storagePath, userFile.Content.SHA256Hash)

	// Check if file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		h.sendError(w, "File content not found", err, http.StatusNotFound)
		return
	}

	// Increment download count
	go func() {
		_ = h.repo.IncrementDownloadCount(context.Background(), fileID)
	}()

	// Set headers for download
	w.Header().Set("Content-Type", userFile.MimeType)
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", userFile.OriginalName))
	w.Header().Set("Content-Length", strconv.FormatInt(userFile.Content.Size, 10))

	// Serve the file
	http.ServeFile(w, r, filePath)
}
func (h *FileHandler) DownloadPublicFile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	vars := mux.Vars(r)
	fileID, err := uuid.Parse(vars["id"])
	if err != nil {
		h.sendError(w, "Invalid file ID", err, http.StatusBadRequest)
		return
	}

	userFile, err := h.repo.GetUserFileByID(ctx, fileID)
	if err != nil {
		h.sendError(w, "File not found", err, http.StatusNotFound)
		return
	}

	// Only allow download if file is public
	if !userFile.IsPublic {
		h.sendError(w, "File is not publicly accessible", nil, http.StatusForbidden)
		return
	}

	filePath := filepath.Join(h.storagePath, userFile.Content.SHA256Hash)
	file, err := os.Open(filePath)
	if err != nil {
		h.sendError(w, "Error opening file", err, http.StatusInternalServerError)
		return
	}
	defer file.Close()

	// Set headers for download
	w.Header().Set("Content-Type", userFile.MimeType)
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", userFile.OriginalName))
	w.Header().Set("Content-Length", strconv.FormatInt(userFile.Content.Size, 10))

	// Stream the file
	bytesCopied, err := io.Copy(w, file)
	if err != nil {
		h.sendError(w, "Error streaming file", err, http.StatusInternalServerError)
		return
	}

	// Increment download count only if fully delivered
	if bytesCopied == userFile.Content.Size {
		_ = h.repo.IncrementDownloadCount(ctx, fileID)
	}
}