package models

import (
    "time"
    "github.com/google/uuid"
)

type FileDocument struct {
    ID           uuid.UUID `json:"id"`
    UserID       uuid.UUID `json:"user_id"`
    Filename     string    `json:"filename"`
    OriginalName string    `json:"original_name"`
    MIMEType     string    `json:"mime_type"`
    Size         int64     `json:"size"`
    UploadedAt   time.Time `json:"uploaded_at"`
    IsPublic     bool      `json:"is_public"`
    UploaderName string    `json:"uploader_name,omitempty"`
    Tags         []string  `json:"tags,omitempty"`
}

type SearchRequest struct {
    Query     string    `json:"query" form:"q"`
    MIMEType  string    `json:"mime_type" form:"type"`
    MinSize   int64     `json:"min_size" form:"min_size"`
    MaxSize   int64     `json:"max_size" form:"max_size"`
    StartDate time.Time `json:"start_date" form:"start_date"`
    EndDate   time.Time `json:"end_date" form:"end_date"`
    Uploader  string    `json:"uploader" form:"uploader"`
    Page      int       `json:"page" form:"page" default:"1"`
    PageSize  int       `json:"page_size" form:"page_size" default:"20"`
}

type SearchResponse struct {
    Results     []FileDocument `json:"results"`
    Total       int64          `json:"total"`
    Page        int            `json:"page"`
    PageSize    int            `json:"page_size"`
    TotalPages  int            `json:"total_pages"`
    Took        int64          `json:"took_ms"`
}

type FilterOptions struct {
    MIMETypes  []string `json:"mime_types"`
    Uploaders  []string `json:"uploaders"`
    SizeRanges []string `json:"size_ranges"`
}

type User struct {
    ID        uuid.UUID `json:"id"`
    Email     string    `json:"email"`
    Role      string    `json:"role"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
    IsActive  bool      `json:"is_active"`
}