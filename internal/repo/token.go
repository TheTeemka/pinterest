package repo

import (
	"database/sql"
	"time"

	"github.com/TheTeemka/pinspire/internal/merrors"
	"github.com/TheTeemka/pinspire/internal/models"
)

type TokenRepository struct {
	db *sql.DB
}

func NewTokenRepository(db *sql.DB) *TokenRepository {
	return &TokenRepository{db: db}
}

func (tr *TokenRepository) Create(userID int64, token []byte, expiryDate time.Time) error {
	query := `
		INSERT INTO access_tokens (user_id, token, expiry_date) 
			VALUES ($1, $2, $3)`
	_, err := tr.db.Exec(query, userID, token, expiryDate)
	return err
}

func (tr *TokenRepository) Get(tokenBytes []byte) (*models.TokenModel, error) {
	query := `
		SELECT id, user_id, token,  expiry_date
		FROM access_tokens 
		WHERE  token = $1`
	row := tr.db.QueryRow(query, tokenBytes)

	var token models.TokenModel
	err := row.Scan(&token.ID, &token.UserID, &token.Token, &token.ExpiryDate)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, merrors.ErrNotFound
		}
		return nil, err
	}

	return &token, nil
}

func (tr *TokenRepository) Delete(id int64) error {
	query := `
		DELETE FROM access_tokens 
		WHERE id = $1`
	_, err := tr.db.Exec(query, id)
	return err
}
