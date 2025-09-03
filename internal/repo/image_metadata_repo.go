package repo

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/TheTeemka/pinspire/internal/models"
	"github.com/TheTeemka/pinspire/pkg/merrors"
)

type ImageMetadataRepo struct {
	db *sql.DB
}

func NewImageMetadataRepo(db *sql.DB) *ImageMetadataRepo {
	return &ImageMetadataRepo{db: db}
}

func (r *ImageMetadataRepo) Create(ctx context.Context, img *models.ImageMetadataModel) error {
	query := `
    INSERT INTO image_metadata(user_id, key, height, width, bg_hex_color)
    VALUES($1, $2, $3, $4, $5)`

	_, err := r.db.ExecContext(ctx, query,
		img.UserID, img.Key, img.Height, img.Width, img.BgHexColor)
	if err != nil {
		return fmt.Errorf("failed to insert image metadata: %w", err)
	}

	return nil
}

func (r *ImageMetadataRepo) GetTotal(ctx context.Context) (int64, error) {
	query := `
		SELECT COUNT(*)
		FROM image_metadata`

	var total int64
	err := r.db.QueryRowContext(ctx, query).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("failed to get total image metadata: %w", err)
	}

	return total, nil
}

func (r *ImageMetadataRepo) GetImageByID(ctx context.Context, id int64) (*models.ImageMetadataModel, error) {
	query := `
		SELECT id, user_id, key, height, width, bg_hex_color, created_at, updated_at
		FROM image_metadata
		WHERE id = $1`

	var img models.ImageMetadataModel
	err := r.db.QueryRowContext(ctx, query, id).
		Scan(&img.ID, &img.UserID, &img.Key, &img.Height,
			&img.Width, &img.BgHexColor, &img.CreatedAt, &img.UpdatedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, merrors.ErrNotFound
		}
		return nil, fmt.Errorf("failed to get image metadata by id: %w", err)
	}
	return &img, nil
}

func (r *ImageMetadataRepo) GetList(ctx context.Context, limit, offset int) ([]*models.ImageMetadataModel, error) {
	query := `
		SELECT id, user_id, key, height, width, bg_hex_color, created_at, updated_at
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
		err := rows.Scan(&image.ID, &image.UserID, &image.Key, &image.Height,
			&image.Width, &image.BgHexColor, &image.CreatedAt, &image.UpdatedAt)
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
		SELECT id, user_id, key, height, width, bg_hex_color, created_at, updated_at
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
		err := rows.Scan(&image.ID, &image.UserID, &image.Key, &image.Height,
			&image.Width, &image.BgHexColor, &image.CreatedAt, &image.UpdatedAt)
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
