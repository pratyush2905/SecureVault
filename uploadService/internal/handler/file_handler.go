package handler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"

	"uploadService/internal/database"
	"uploadService/internal/models"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type FileHandler struct {
	repo        database.FileRepository
	storagePath string
}

func NewFileHandler(repo database.FileRepository) *FileHandler {
	// Create storage directory if it doesn't exist
	storagePath := os.Getenv("STORAGE_PATH")
	if storagePath == "" {
		storagePath = "./uploads"
	}
	os.MkdirAll(storagePath, 0755)

	return &FileHandler{
		repo:        repo,
		storagePath: storagePath,
	}
}

// UploadFile handles file upload with deduplication
func (h *FileHandler) UploadFile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Parse multipart form (max 10MB file size)
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		h.sendError(w, "Unable to parse form", err, http.StatusBadRequest)
		return
	}

	// Get file from form
	file, header, err := r.FormFile("file")
	if err != nil {
		h.sendError(w, "Error retrieving file", err, http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Get user ID from form
	userIDStr := r.FormValue("user_id")
	if userIDStr == "" {
		h.sendError(w, "User ID is required", nil, http.StatusBadRequest)
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		h.sendError(w, "Invalid user ID format", err, http.StatusBadRequest)
		return
	}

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

	// Serve the file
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
	io.Copy(w, file)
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

	// Get user ID from query parameter or authentication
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

	err = h.repo.DeleteUserFile(ctx, fileID, userID)
	if err != nil {
		h.sendError(w, "Error deleting file", err, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "File deleted successfully",
		"file_id": fileID.String(),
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

	// Get total storage used (deduplicated)
	totalUsed, err := h.repo.GetUserStorageUsage(ctx, userID)
	if err != nil {
		h.sendError(w, "Error calculating storage usage", err, http.StatusInternalServerError)
		return
	}

	stats := models.StatsResponse{
		TotalStorageUsed:    totalUsed,
		OriginalStorage:     totalUsed, // Same for now since we don't track original
		StorageSaved:        0,
		StorageSavedPercent: 0.0,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(stats)
}

// Helper function for error responses
func (h *FileHandler) sendError(w http.ResponseWriter, message string, err error, statusCode int) {
	errorResponse := models.ErrorResponse{
		Error:   message,
		Message: err.Error(),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(errorResponse)
}
