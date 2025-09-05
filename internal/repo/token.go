package repo

import (
	"context"
	"time"

	"github.com/TheTeemka/pinterest/internal/models"
	"github.com/TheTeemka/pinterest/pkg/merrors"
	"github.com/jmoiron/sqlx"
)

type TokenRepository struct {
	db *sqlx.DB
}

func NewTokenRepository(db *sqlx.DB) *TokenRepository {
	return &TokenRepository{db: db}
}

func (tr *TokenRepository) Create(ctx context.Context, userID int64, token []byte, expiryDate time.Time) error {
	query := `
        INSERT INTO tokens (user_id, token, expiry_date) 
        VALUES ($1, $2, $3)`
	_, err := tr.db.ExecContext(ctx, query, userID, token, expiryDate)
	return err
}

func (tr *TokenRepository) Get(ctx context.Context, tokenBytes []byte) (*models.TokenModel, error) {
	query := `
        SELECT id, user_id, token, expiry_date
        FROM tokens 
        WHERE token = $1`

	var token models.TokenModel
	err := tr.db.GetContext(ctx, &token, query, tokenBytes)
	if err != nil {
		if err.Error() == "sql: no rows in result set" {
			return nil, merrors.ErrNotFound
		}
		return nil, err
	}

	return &token, nil
}

func (tr *TokenRepository) Delete(ctx context.Context, id int64) error {
	query := `
        DELETE FROM tokens 
        WHERE id = $1`
	_, err := tr.db.ExecContext(ctx, query, id)
	return err
}
