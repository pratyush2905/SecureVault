package models

import (
	"time"
	"github.com/google/uuid"
)
type User struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	IsActive  bool      `json:"is_active"`
}

type UserProfile struct {
	UserID      uuid.UUID `json:"user_id" db:"user_id"`
	Email        string       `json:"email" db:"email"`
	FullName    string    `json:"full_name" db:"full_name"`
	StorageStats StorageStats `json:"storage_stats" db:"storage_stats"`
	Settings    UserSettings `json:"settings" db:"settings"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

type UserQuota struct {
    UserID           uuid.UUID `json:"user_id" db:"user_id"`
    MaxStorageBytes  int64     `json:"max_storage_bytes" db:"max_storage_bytes"`
    UsedStorageBytes int64     `json:"used_storage_bytes" db:"used_storage_bytes"`
    UpdatedAt        time.Time `json:"updated_at" db:"updated_at"`
}

type StorageStats struct {
	TotalUsed        int64   `json:"total_used"`
	OriginalSize     int64   `json:"original_size"`
	Savings          int64   `json:"savings"`
	SavingsPercentage float64 `json:"savings_percentage"`
}

type UserSettings struct {
	Notifications bool   `json:"notifications"`
	Theme         string `json:"theme"`
}

type QuotaResponse struct {
	UsedStorageBytes  int64   `json:"used_storage_bytes"`
	MaxStorageBytes   int64   `json:"max_storage_bytes"`
	AvailableBytes    int64   `json:"available_bytes"`
	UsagePercentage   float64 `json:"usage_percentage"`
	UsedHumanReadable string  `json:"used_human_readable"`
	MaxHumanReadable  string  `json:"max_human_readable"`
	AvailableHumanReadable string `json:"available_human_readable"`
}

type UpdateProfileRequest struct {
	FullName string `json:"full_name" binding:"omitempty"`
}

type UpdateSettingsRequest struct {
	Notifications bool   `json:"notifications"`
	Theme         string `json:"theme" binding:"omitempty,oneof=light dark"`
}