package database

import (
	"context"
	"fmt"
	"uploadService/internal/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type FileRepository interface {
	GetFileContentByHash(ctx context.Context, hash string) (*models.FileContent, error)
	IncrementFileContentReferenceCount(ctx context.Context, id uuid.UUID) error
	CreateFileContent(ctx context.Context, content *models.FileContent) error
	CreateUserFile(ctx context.Context, userFile *models.UserFile) error
	// GetUserStorageUsage(ctx context.Context, userID uuid.UUID) (int64, error)
	GetUserFileByID(ctx context.Context, id uuid.UUID) (*models.UserFile, error)
	GetUserFiles(ctx context.Context, userID uuid.UUID) ([]*models.UserFile, error)
	DeleteUserFile(ctx context.Context, id uuid.UUID, userID uuid.UUID) (contentHash string, removedContent bool, err error)
	// GetStorageStats(ctx context.Context, userID uuid.UUID) (*models.StatsResponse, error)
	IncrementDownloadCount(ctx context.Context, id uuid.UUID) error
	UpdateSharing(ctx context.Context, id uuid.UUID, userID uuid.UUID, isPublic bool) error
	GetPublicFiles(ctx context.Context) ([]*models.UserFile, error)
	GetPublicFile(ctx context.Context, fileID uuid.UUID) (*models.UserFile, error)
	GetUserStorageUsage(ctx context.Context, userID uuid.UUID) (int64, error)
	GetStorageStats(ctx context.Context, userID uuid.UUID) (*models.StatsResponse, error)
	GetUserQuotaLimit(ctx context.Context, userID uuid.UUID) (int64, error)
}

type PGFileRepository struct {
	db *pgxpool.Pool
}

func NewPGFileRepository(db *pgxpool.Pool) *PGFileRepository {
	return &PGFileRepository{db: db}
}

func (r *PGFileRepository) GetFileContentByHash(ctx context.Context, hash string) (*models.FileContent, error) {
	query := `SELECT id, sha256_hash, size, created_at, reference_count 
	          FROM file_contents WHERE sha256_hash = $1`

	var content models.FileContent
	err := r.db.QueryRow(ctx, query, hash).Scan(
		&content.ID,
		&content.SHA256Hash,
		&content.Size,
		&content.CreatedAt,
		&content.ReferenceCount,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &content, nil
}

func (r *PGFileRepository) IncrementFileContentReferenceCount(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE file_contents SET reference_count = reference_count + 1 WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	return err
}

func (r *PGFileRepository) CreateFileContent(ctx context.Context, content *models.FileContent) error {
	query := `INSERT INTO file_contents (sha256_hash, size) 
	          VALUES ($1, $2) 
	          RETURNING id, created_at, reference_count`

	return r.db.QueryRow(ctx, query, content.SHA256Hash, content.Size).Scan(
		&content.ID,
		&content.CreatedAt,
		&content.ReferenceCount,
	)
}

func (r *PGFileRepository) CreateUserFile(ctx context.Context, userFile *models.UserFile) error {
	query := `INSERT INTO user_files (user_id, file_content_id, original_name, mime_type) 
	          VALUES ($1, $2, $3, $4) 
	          RETURNING id, uploaded_at`

	return r.db.QueryRow(ctx, query,
		userFile.UserID,
		userFile.FileContentID,
		userFile.OriginalName,
		userFile.MimeType,
	).Scan(&userFile.ID, &userFile.UploadedAt)
}

func (r *PGFileRepository) GetUserStorageUsage(ctx context.Context, userID uuid.UUID) (int64, error) {
	query := `
		SELECT COALESCE(SUM(fc.size), 0)
		FROM user_files uf
		JOIN file_contents fc ON uf.file_content_id = fc.id
		WHERE uf.user_id = $1`

	var totalSize int64
	err := r.db.QueryRow(ctx, query, userID).Scan(&totalSize)
	if err != nil {
		return 0, fmt.Errorf("failed to get user storage usage: %w", err)
	}
	return totalSize, nil
}

func (r *PGFileRepository) GetStorageStats(ctx context.Context, userID uuid.UUID) (*models.StatsResponse, error) {
	var originalStorage int64
	var actualUsed float64 // Use float64 to capture the fractional value from the query

	// 1. Calculate Original Storage: Sum the size of every file reference the user owns.
	// This query is correct and remains the same.
	originalQuery := `
		SELECT COALESCE(SUM(fc.size), 0)
		FROM user_files uf
		JOIN file_contents fc ON uf.file_content_id = fc.id
		WHERE uf.user_id = $1`
	err := r.db.QueryRow(ctx, originalQuery, userID).Scan(&originalStorage)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate original storage: %w", err)
	}

	// 2. Calculate Actual Used Storage (Deduplicated): Sum the fractional cost of each file.
	// The cost of each file for a user is its size divided by how many total users share it.
	actualQuery := `
		SELECT COALESCE(SUM(fc.size::decimal / fc.reference_count), 0)
		FROM user_files uf
		JOIN file_contents fc ON uf.file_content_id = fc.id
		WHERE uf.user_id = $1`
	err = r.db.QueryRow(ctx, actualQuery, userID).Scan(&actualUsed)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate actual used storage: %w", err)
	}

	actualUsedInt := int64(actualUsed)
	storageSaved := originalStorage - actualUsedInt
	var storageSavedPercent float64
	if originalStorage > 0 {
		storageSavedPercent = (float64(storageSaved) / float64(originalStorage)) * 100
	}

	return &models.StatsResponse{
		TotalStorageUsed:    actualUsedInt,
		OriginalStorage:     originalStorage,
		StorageSaved:        storageSaved,
		StorageSavedPercent: storageSavedPercent,
	}, nil
}

func (r *PGFileRepository) GetUserFileByID(ctx context.Context, id uuid.UUID) (*models.UserFile, error) {
	query := `SELECT uf.id, uf.user_id, uf.file_content_id, uf.original_name, 
                     uf.mime_type, uf.uploaded_at, uf.is_public, uf.download_count,
	                 fc.sha256_hash, fc.size
	          FROM user_files uf
	          JOIN file_contents fc ON uf.file_content_id = fc.id
	          WHERE uf.id = $1`

	var userFile models.UserFile
	var content models.FileContent

	err := r.db.QueryRow(ctx, query, id).Scan(
		&userFile.ID,
		&userFile.UserID,
		&userFile.FileContentID,
		&userFile.OriginalName,
		&userFile.MimeType,
		&userFile.UploadedAt,
		&userFile.IsPublic,
		&userFile.DownloadCount,
		&content.SHA256Hash,
		&content.Size,
	)

	if err != nil {
		return nil, err
	}

	userFile.Content = &content
	return &userFile, nil
}

func (r *PGFileRepository) GetUserFiles(ctx context.Context, userID uuid.UUID) ([]*models.UserFile, error) {
	query := `SELECT 
        uf.id, uf.user_id, uf.file_content_id, uf.original_name, 
        uf.mime_type, uf.uploaded_at, uf.is_public, uf.download_count,
        fc.id as content_id, fc.sha256_hash, fc.size, fc.created_at as content_created_at, fc.reference_count
    FROM user_files uf
    JOIN file_contents fc ON uf.file_content_id = fc.id
    WHERE uf.user_id = $1
    ORDER BY uf.uploaded_at DESC`

	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var files []*models.UserFile
	for rows.Next() {
		var userFile models.UserFile
		var content models.FileContent

		err := rows.Scan(
			&userFile.ID,
			&userFile.UserID,
			&userFile.FileContentID,
			&userFile.OriginalName,
			&userFile.MimeType,
			&userFile.UploadedAt,
			&userFile.IsPublic,
			&userFile.DownloadCount,
			&content.ID, // Fixed: scan content ID
			&content.SHA256Hash,
			&content.Size,
			&content.CreatedAt, // Fixed: scan content created_at
			&content.ReferenceCount,
		)

		if err != nil {
			return nil, err
		}

		userFile.Content = &content
		files = append(files, &userFile)
	}

	return files, nil
}

func (r *PGFileRepository) DeleteUserFile(ctx context.Context, fileID, userID uuid.UUID) (string, bool, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return "", false, fmt.Errorf("could not begin transaction: %w", err)
	}
	defer tx.Rollback(ctx) // Rollback on any error

	// 1. Find the file to get its content_id and verify ownership
	var fileContentID uuid.UUID
	var ownerID uuid.UUID
	err = tx.QueryRow(ctx, "SELECT user_id, file_content_id FROM user_files WHERE id = $1", fileID).Scan(&ownerID, &fileContentID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return "", false, fmt.Errorf("file not found")
		}
		return "", false, err
	}

	if ownerID != userID {
		return "", false, fmt.Errorf("access denied: user does not own this file")
	}

	// 2. Delete the user's reference to the file
	_, err = tx.Exec(ctx, "DELETE FROM user_files WHERE id = $1", fileID)
	if err != nil {
		return "", false, fmt.Errorf("failed to delete user_file record: %w", err)
	}

	// 3. Decrement the reference count on the shared file content
	var newRefCount int
	var contentHash string
	updateQuery := `
		UPDATE file_contents 
		SET reference_count = reference_count - 1 
		WHERE id = $1 
		RETURNING reference_count, sha256_hash`
	err = tx.QueryRow(ctx, updateQuery, fileContentID).Scan(&newRefCount, &contentHash)
	if err != nil {
		return "", false, fmt.Errorf("failed to decrement reference_count: %w", err)
	}

	// 4. If reference count is zero, delete the content record and the physical file
	contentWasRemoved := false
	if newRefCount <= 0 {
		_, err = tx.Exec(ctx, "DELETE FROM file_contents WHERE id = $1", fileContentID)
		if err != nil {
			return "", false, fmt.Errorf("failed to delete file_contents record: %w", err)
		}
		contentWasRemoved = true
	}

	// 5. If all steps succeeded, commit the transaction
	if err = tx.Commit(ctx); err != nil {
		return "", false, fmt.Errorf("transaction commit failed: %w", err)
	}

	return contentHash, contentWasRemoved, nil
}

func (r *PGFileRepository) IncrementDownloadCount(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE user_files SET download_count = download_count + 1 WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	return err
}

func (r *PGFileRepository) UpdateSharing(ctx context.Context, fileID, userID uuid.UUID, isPublic bool) error {
	result, err := r.db.Exec(ctx, `
        UPDATE user_files 
        SET is_public = $1 
        WHERE id = $2 AND user_id = $3
    `, isPublic, fileID, userID)

	if err != nil {
		return err
	}

	rowsAffected := result.RowsAffected()

	if rowsAffected == 0 {
		return fmt.Errorf("file not found or user not authorized")
	}

	return nil
}

func (r *PGFileRepository) GetPublicFiles(ctx context.Context) ([]*models.UserFile, error) {
	query := `SELECT uf.id, uf.user_id, uf.file_content_id, uf.original_name,
					 uf.mime_type, uf.uploaded_at, uf.is_public, uf.download_count,
					 fc.sha256_hash, fc.size
			  FROM user_files uf
			  JOIN file_contents fc ON uf.file_content_id = fc.id
			  WHERE uf.is_public = true
			  ORDER BY uf.uploaded_at DESC` // You can also order by download_count DESC

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query public files: %w", err)
	}
	defer rows.Close()

	var files []*models.UserFile
	for rows.Next() {
		var userFile models.UserFile
		var content models.FileContent

		err := rows.Scan(
			&userFile.ID,
			&userFile.UserID,
			&userFile.FileContentID,
			&userFile.OriginalName,
			&userFile.MimeType,
			&userFile.UploadedAt,
			&userFile.IsPublic,
			&userFile.DownloadCount,
			&content.SHA256Hash,
			&content.Size,
		)

		if err != nil {
			return nil, fmt.Errorf("failed to scan public file row: %w", err)
		}

		userFile.Content = &content
		files = append(files, &userFile)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error during public files iteration: %w", err)
	}

	return files, nil
}

func (r *PGFileRepository) GetPublicFile(ctx context.Context, fileID uuid.UUID) (*models.UserFile, error) {
	query := `SELECT uf.id, uf.user_id, uf.file_content_id, uf.original_name,
					 uf.mime_type, uf.uploaded_at, uf.is_public, uf.download_count,
					 fc.sha256_hash, fc.size
			  FROM user_files uf
			  JOIN file_contents fc ON uf.file_content_id = fc.id
			  WHERE uf.id = $1 AND uf.is_public = true`

	var userFile models.UserFile
	var content models.FileContent

	err := r.db.QueryRow(ctx, query, fileID).Scan(
		&userFile.ID,
		&userFile.UserID,
		&userFile.FileContentID,
		&userFile.OriginalName,
		&userFile.MimeType,
		&userFile.UploadedAt,
		&userFile.IsPublic,
		&userFile.DownloadCount,
		&content.SHA256Hash,
		&content.Size,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("public file with ID %s not found", fileID)
		}
		return nil, fmt.Errorf("failed to get public file: %w", err)
	}

	userFile.Content = &content
	return &userFile, nil
}

func (r *PGFileRepository) GetUserQuotaLimit(ctx context.Context, userID uuid.UUID) (int64, error) {
	query := `SELECT max_storage_bytes FROM user_quotas WHERE user_id = $1`
	var maxStorage int64
	err := r.db.QueryRow(ctx, query, userID).Scan(&maxStorage)
	if err != nil {
		if err == pgx.ErrNoRows {
			return 0, fmt.Errorf("quota not found for user %s", userID)
		}
		return 0, err
	}
	return maxStorage, nil
}
