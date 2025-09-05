package repo

import (
	"context"
	"fmt"

	"github.com/TheTeemka/pinterest/internal/models"
	"github.com/TheTeemka/pinterest/pkg/merrors"
	"github.com/jmoiron/sqlx"
)

type ImageMetadataRepo struct {
	db *sqlx.DB
}

func NewImageMetadataRepo(db *sqlx.DB) *ImageMetadataRepo {
	return &ImageMetadataRepo{db: db}
}

func (r *ImageMetadataRepo) Create(ctx context.Context, img *models.ImageMetadataModel) error {
	query := `
    INSERT INTO image_metadata(user_id, key, height, width, bg_hex_color, perception_hash)
    VALUES(:user_id, :key, :height, :width, :bg_hex_color, :perception_hash)`

	_, err := r.db.NamedExecContext(ctx, query, img)
	if err != nil {
		return fmt.Errorf("failed to insert image metadata: %w", err)
	}

	return nil
}

func (r *ImageMetadataRepo) GetTotal(ctx context.Context) (int64, error) {
	query := `SELECT COUNT(*) FROM image_metadata`

	var total int64
	err := r.db.GetContext(ctx, &total, query)
	if err != nil {
		return 0, fmt.Errorf("failed to get total image metadata: %w", err)
	}

	return total, nil
}

func (r *ImageMetadataRepo) GetImageByID(ctx context.Context, id int64) (*models.ImageMetadataModel, error) {
	query := `
        SELECT id, user_id, key, height, width, bg_hex_color, created_at, updated_at, perception_hash
        FROM image_metadata
        WHERE id = $1`

	var img models.ImageMetadataModel
	err := r.db.GetContext(ctx, &img, query, id)
	if err != nil {
		if err.Error() == "sql: no rows in result set" {
			return nil, merrors.ErrNotFound
		}
		return nil, fmt.Errorf("failed to get image metadata by id: %w", err)
	}
	return &img, nil
}

func (r *ImageMetadataRepo) GetList(ctx context.Context, limit, offset int) ([]*models.ImageMetadataModel, error) {
	query := `
        SELECT id, user_id, key, height, width, bg_hex_color, created_at, updated_at, perception_hash
        FROM image_metadata
        LIMIT $1 OFFSET $2`

	var images []*models.ImageMetadataModel
	err := r.db.SelectContext(ctx, &images, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to query image metadata: %w", err)
	}

	return images, nil
}

func (r *ImageMetadataRepo) GetListClosestTo(ctx context.Context, pHash string, limit, offset int) ([]*models.ImageMetadataModel, error) {
	query := `
        SELECT id, user_id, key, height, width, bg_hex_color, created_at, updated_at, perception_hash
        FROM image_metadata
		ORDER BY perception_hash <~> $1
        LIMIT $2 OFFSET $3`

	var images []*models.ImageMetadataModel
	err := r.db.SelectContext(ctx, &images, query, pHash, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to query image metadata: %w", err)
	}

	return images, nil
}

func (r *ImageMetadataRepo) GetListByUserID(ctx context.Context, userID int64, limit, offset int) ([]*models.ImageMetadataModel, error) {
	query := `
        SELECT id, user_id, key, height, width, bg_hex_color, created_at, updated_at, perception_hash
        FROM image_metadata
        WHERE user_id = $1
        LIMIT $2 OFFSET $3`

	var images []*models.ImageMetadataModel
	err := r.db.SelectContext(ctx, &images, query, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to query image metadata: %w", err)
	}

	return images, nil
}

func (r *ImageMetadataRepo) DeleteByID(ctx context.Context, id int64) error {
	query := `DELETE FROM image_metadata WHERE id = $1`

	_, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete image metadata: %w", err)
	}

	return nil
}

func (r *ImageMetadataRepo) DeleteByKey(ctx context.Context, key string) error {
	query := `DELETE FROM image_metadata WHERE key = $1`

	_, err := r.db.ExecContext(ctx, query, key)
	if err != nil {
		return fmt.Errorf("failed to delete image metadata: %w", err)
	}

	return nil
}
