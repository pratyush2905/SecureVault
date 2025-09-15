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
	GetUserStorageUsage(ctx context.Context, userID uuid.UUID) (int64, error)
	GetUserFileByID(ctx context.Context, id uuid.UUID) (*models.UserFile, error)
	GetUserFiles(ctx context.Context, userID uuid.UUID) ([]*models.UserFile, error)
	DeleteUserFile(ctx context.Context, id uuid.UUID, userID uuid.UUID) error
	GetStorageStats(ctx context.Context, userID uuid.UUID) (*models.StatsResponse, error)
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
	query := `SELECT COALESCE(SUM(fc.size), 0) 
	          FROM user_files uf
	          JOIN file_contents fc ON uf.file_content_id = fc.id
	          WHERE uf.user_id = $1`
	
	var totalSize int64
	err := r.db.QueryRow(ctx, query, userID).Scan(&totalSize)
	return totalSize, err
}

func (r *PGFileRepository) GetUserFileByID(ctx context.Context, id uuid.UUID) (*models.UserFile, error) {
	query := `SELECT uf.id, uf.user_id, uf.file_content_id, uf.original_name, 
	                 uf.mime_type, uf.uploaded_at, uf.is_public,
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
	query := `SELECT uf.id, uf.user_id, uf.file_content_id, uf.original_name, 
	                 uf.mime_type, uf.uploaded_at, uf.is_public,
	                 fc.sha256_hash, fc.size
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
			&content.SHA256Hash,
			&content.Size,
		)
		
		if err != nil {
			return nil, err
		}
		
		userFile.Content = &content
		files = append(files, &userFile)
	}
	
	return files, nil
}

func (r *PGFileRepository) DeleteUserFile(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {
	query := `DELETE FROM user_files WHERE id = $1 AND user_id = $2`
	result, err := r.db.Exec(ctx, query, id, userID)
	if err != nil {
		return err
	}
	
	if result.RowsAffected() == 0 {
		return fmt.Errorf("file not found or access denied")
	}
	
	return nil
}

func (r *PGFileRepository) GetStorageStats(ctx context.Context, userID uuid.UUID) (*models.StatsResponse, error) {
	// Implementation for storage statistics
	return &models.StatsResponse{}, nil
}