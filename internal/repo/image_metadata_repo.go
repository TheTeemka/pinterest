package repo

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/TheTeemka/pinspire/internal/models"
)

type ImageMetadataRepo struct {
	db *sql.DB
}

func NewImageMetadataRepo(db *sql.DB) *ImageMetadataRepo {
	return &ImageMetadataRepo{db: db}
}

func (r *ImageMetadataRepo) Create(ctx context.Context, userID int64, key string) error {
	query := `
		INSERT INTO image_metadata(user_id, key)
		VALUES($1, $2)`

	_, err := r.db.ExecContext(ctx, query, userID, key)
	if err != nil {
		return fmt.Errorf("failed to insert image metadata: %w", err)
	}

	return nil
}

func (r *ImageMetadataRepo) GetList(ctx context.Context, limit, offset int) ([]*models.ImageMetadataModel, error) {
	query := `
		SELECT id, user_id, key, created_at, updated_at
		FROM image_metadata
		LIMIT $1
		OFFSET $2`

	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to query image metadata: %w", err)
	}

	var images []*models.ImageMetadataModel
	for rows.Next() {
		image := new(models.ImageMetadataModel)
		err := rows.Scan(&image.ID, &image.UserID, &image.Key, &image.CreatedAt, &image.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan image metadata: %w", err)
		}
		images = append(images, image)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return images, nil
}

func (r *ImageMetadataRepo) GetListByUserID(ctx context.Context, userID int64, limit, offset int) ([]*models.ImageMetadataModel, error) {
	query := `
		SELECT id, user_id, key, created_at, updated_at
		FROM image_metadata
		WHERE user_id=$1
		LIMIT $2
		OFFSET $3`

	rows, err := r.db.QueryContext(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to query image metadata: %w", err)
	}

	var images []*models.ImageMetadataModel
	for rows.Next() {
		image := new(models.ImageMetadataModel)
		err := rows.Scan(&image.ID, &image.UserID, &image.Key, &image.CreatedAt, &image.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan image metadata: %w", err)
		}
		images = append(images, image)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return images, nil
}

func (r *ImageMetadataRepo) DeleteByID(ctx context.Context, id int64) error {
	query := `
		DELETE FROM image_metadata
		WHERE id=$1`

	_, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete image metadata: %w", err)
	}

	return nil
}

func (r *ImageMetadataRepo) DeleteByKey(ctx context.Context, key string) error {
	query := `
		DELETE FROM image_metadata
		WHERE key=$1`

	_, err := r.db.ExecContext(ctx, query, key)
	if err != nil {
		return fmt.Errorf("failed to delete image metadata: %w", err)
	}

	return nil
}
