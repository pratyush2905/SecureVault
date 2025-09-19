package database

import (
	"database/sql"
	"encoding/json"
	"time"
	"userService/internal/models"

	"github.com/google/uuid"
	// "github.com/lib/pq"
	"log"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) CreateUserProfile(userID uuid.UUID) error {
	query := `INSERT INTO user_profiles (user_id, full_name, storage_stats, settings) 
              VALUES ($1, $2, $3, $4)`

	storageStats := models.StorageStats{
		TotalUsed:         0,
		OriginalSize:      0,
		Savings:           0,
		SavingsPercentage: 0,
	}

	settings := models.UserSettings{
		Notifications: true,
		Theme:         "light",
	}

	statsJSON, _ := json.Marshal(storageStats)
	settingsJSON, _ := json.Marshal(settings)

	_, err := r.db.Exec(query, userID, "", statsJSON, settingsJSON)
	return err
}

func (r *UserRepository) CreateUserQuota(userID uuid.UUID) error {
	query := `INSERT INTO user_quotas (user_id, max_storage_bytes, used_storage_bytes) 
              VALUES ($1, $2, $3)`

	_, err := r.db.Exec(query, userID, 10*1024*1024, 0) // 10MB default
	return err
}

func (r *UserRepository) GetUserProfile(userID uuid.UUID) (*models.UserProfile, error) {
	query := `SELECT user_id, full_name, storage_stats, settings, created_at, updated_at 
              FROM user_profiles WHERE user_id = $1`

	var profile models.UserProfile
	var statsJSON, settingsJSON []byte

	err := r.db.QueryRow(query, userID).Scan(
		&profile.UserID, &profile.FullName, &statsJSON, &settingsJSON,
		&profile.CreatedAt, &profile.UpdatedAt,
	)

	if err != nil {
		log.Printf("DEBUG: Failed to get user profile for userID %s: %v", userID.String(), err)
		return nil, err
	}

	json.Unmarshal(statsJSON, &profile.StorageStats)
	json.Unmarshal(settingsJSON, &profile.Settings)

	return &profile, nil
}

func (r *UserRepository) GetUserQuota(userID uuid.UUID) (*models.UserQuota, error) {
	log.Printf("DEBUG: Querying quota for userID: %s", userID.String())

	// FIXED: Remove created_at from the query since it doesn't exist in the table
	query := `SELECT user_id, max_storage_bytes, used_storage_bytes, updated_at 
              FROM user_quotas WHERE user_id = $1`

	var quota models.UserQuota
	err := r.db.QueryRow(query, userID).Scan(
		&quota.UserID, &quota.MaxStorageBytes, &quota.UsedStorageBytes,
		&quota.UpdatedAt, // Only scan updated_at, not created_at
	)

	if err != nil {
		log.Printf("DEBUG: Database query failed: %v", err)
		return nil, err
	}

	log.Printf("DEBUG: Quota found: %+v", quota)
	return &quota, nil
}

func (r *UserRepository) UpdateStorageUsage(userID uuid.UUID, bytesUsed int64) error {
	query := `UPDATE user_quotas SET used_storage_bytes = used_storage_bytes + $1, 
              updated_at = $2 WHERE user_id = $3`

	_, err := r.db.Exec(query, bytesUsed, time.Now(), userID)
	return err
}

func (r *UserRepository) UpdateProfile(userID uuid.UUID, fullName string) error {
	query := `UPDATE user_profiles SET full_name = $1, updated_at = $2 WHERE user_id = $3`

	_, err := r.db.Exec(query, fullName, time.Now(), userID)
	return err
}

func (r *UserRepository) UpdateSettings(userID uuid.UUID, settings models.UserSettings) error {
	query := `UPDATE user_profiles SET settings = $1, updated_at = $2 WHERE user_id = $3`

	settingsJSON, _ := json.Marshal(settings)
	_, err := r.db.Exec(query, settingsJSON, time.Now(), userID)
	return err
}

func (r *UserRepository) GetStorageStats(userID uuid.UUID) (*models.StorageStats, error) {
	query := `SELECT storage_stats FROM user_profiles WHERE user_id = $1`

	var statsJSON []byte
	err := r.db.QueryRow(query, userID).Scan(&statsJSON)
	if err != nil {
		return nil, err
	}

	var stats models.StorageStats
	json.Unmarshal(statsJSON, &stats)

	return &stats, nil
}

func (r *UserRepository) UpdateStorageStats(userID uuid.UUID, stats models.StorageStats) error {
	query := `UPDATE user_profiles SET storage_stats = $1, updated_at = $2 WHERE user_id = $3`

	statsJSON, _ := json.Marshal(stats)
	_, err := r.db.Exec(query, statsJSON, time.Now(), userID)
	return err
}
