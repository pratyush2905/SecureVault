package models

import (
	"time"

	"github.com/google/uuid"
)

type FileContent struct {
	ID             uuid.UUID `json:"id" db:"id"`
	SHA256Hash     string    `json:"sha256_hash" db:"sha256_hash"`
	Size           int64     `json:"size" db:"size"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
	ReferenceCount int       `json:"reference_count" db:"reference_count"`
}

type UserFile struct {
	ID            uuid.UUID    `json:"id" db:"id"`
	UserID        uuid.UUID    `json:"user_id" db:"user_id"`
	FileContentID uuid.UUID    `json:"file_content_id" db:"file_content_id"`
	OriginalName  string       `json:"original_name" db:"original_name"`
	MimeType      string       `json:"mime_type" db:"mime_type"`
	UploadedAt    time.Time    `json:"uploaded_at" db:"uploaded_at"`
	IsPublic      bool         `json:"is_public" db:"is_public"`
	DownloadCount int64        `json:"download_count" db:"download_count"`
	Content       *FileContent `json:"content,omitempty"`
}

type UploadResponse struct {
	Message     string    `json:"message"`
	FileID      uuid.UUID `json:"file_id"`
	UserID      uuid.UUID `json:"user_id"`
	FileName    string    `json:"file_name"`
	Size        int64     `json:"size"`
	Sha256Hash  string    `json:"sha256_hash"`
	IsDuplicate bool      `json:"is_duplicate"`
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

type StatsResponse struct {
	TotalStorageUsed    int64   `json:"total_storage_used"`
	OriginalStorage     int64   `json:"original_storage"`
	StorageSaved        int64   `json:"storage_saved"`
	StorageSavedPercent float64 `json:"storage_saved_percent"`
}

type MultipleUploadResponse struct {
	Message      string         `json:"message"`
	TotalFiles   int            `json:"total_files"`
	SuccessCount int            `json:"success_count"`
	FailureCount int            `json:"failure_count"`
	Results      []UploadResult `json:"results"`
	Summary      UploadSummary  `json:"summary"`
}

type UploadResult struct {
	FileName    string     `json:"file_name"`
	FileID      *uuid.UUID `json:"file_id,omitempty"`
	Size        int64      `json:"size"`
	Sha256Hash  string     `json:"sha256_hash"`
	IsDuplicate bool       `json:"is_duplicate"`
	Success     bool       `json:"success"`
	Error       string     `json:"error,omitempty"`
}

type UploadSummary struct {
	TotalSize         int64   `json:"total_size"`
	TotalSaved        int64   `json:"total_saved"`
	DeduplicationRate float64 `json:"deduplication_rate"`
	DuplicatesFound   int     `json:"duplicates_found"`
}
