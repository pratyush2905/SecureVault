package models

import (
	"time"
	"github.com/google/uuid"
)

// User management models
type User struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	IsActive  bool      `json:"is_active"`
}

type UserStats struct {
	TotalUsers     int64 `json:"total_users"`
	ActiveUsers    int64 `json:"active_users"`
	InactiveUsers  int64 `json:"inactive_users"`
	AdminUsers     int64 `json:"admin_users"`
	RegularUsers   int64 `json:"regular_users"`
}

// File management models
type FileStats struct {
	TotalFiles      int64   `json:"total_files"`
	TotalSize       int64   `json:"total_size"`
	UniqueFiles     int64   `json:"unique_files"`
	DeduplicationRate float64 `json:"deduplication_rate"`
	StorageSaved    int64   `json:"storage_saved"`
	StorageSavedPercent float64 `json:"storage_saved_percent"`
}

type FileInfo struct {
	ID           uuid.UUID `json:"id"`
	UserID       uuid.UUID `json:"user_id"`
	UserEmail    string    `json:"user_email"`
	Filename     string    `json:"filename"`
	OriginalName string    `json:"original_name"`
	MimeType     string    `json:"mime_type"`
	Size         int64     `json:"size"`
	UploadedAt   time.Time `json:"uploaded_at"`
	IsPublic     bool      `json:"is_public"`
	ReferenceCount int     `json:"reference_count"`
}

// System analytics models
type SystemStats struct {
	Users         UserStats `json:"users"`
	Files         FileStats `json:"files"`
	Storage       StorageStats `json:"storage"`
	Performance   PerformanceStats `json:"performance"`
	LastUpdated   time.Time `json:"last_updated"`
}

type StorageStats struct {
	TotalStorageUsed    int64   `json:"total_storage_used"`
	TotalStorageSaved   int64   `json:"total_storage_saved"`
	DeduplicationRate   float64 `json:"deduplication_rate"`
	AverageFileSize     float64   `json:"average_file_size"`
	LargestFile         int64   `json:"largest_file"`
}

type PerformanceStats struct {
	TotalUploads     int64   `json:"total_uploads"`
	TotalDownloads   int64   `json:"total_downloads"`
	TotalSearches    int64   `json:"total_searches"`
	AverageResponseTime float64 `json:"average_response_time"`
	ErrorRate        float64 `json:"error_rate"`
}

// Admin actions models
type CreateUserRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	Name     string `json:"name" binding:"required"`
	Role     string `json:"role" binding:"required,oneof=user admin"`
}

type UpdateUserRequest struct {
	Name     *string `json:"name,omitempty"`
	Role     *string `json:"role,omitempty" binding:"omitempty,oneof=user admin"`
	IsActive *bool   `json:"is_active,omitempty"`
}

type UpdateQuotaRequest struct {
	MaxStorageBytes int64 `json:"max_storage_bytes" binding:"required,min=1048576"` // Min 1MB
}

type DeleteFileRequest struct {
	Reason string `json:"reason" binding:"required"`
}

// Response models
type AdminResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

type PaginatedResponse struct {
	Data       interface{} `json:"data"`
	Total      int64       `json:"total"`
	Page       int         `json:"page"`
	PageSize   int         `json:"page_size"`
	TotalPages int         `json:"total_pages"`
}
