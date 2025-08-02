package repo

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/TheTeemka/pinspire/internal/models"
	"github.com/TheTeemka/pinspire/pkg/merrors"
	"github.com/jackc/pgx/v5/pgconn"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(name, email string, passwordHash []byte) error {
	query := `
		INSERT USER INTO users(name, email, password_hash)
		VALUES($1, $2, $3)`

	_, err := r.db.Exec(query, name, email, passwordHash)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" {
				return merrors.ErrDuplicateEmail
			}
		}
		return fmt.Errorf("failed to create user: %w", err)
	}
	return nil
}

func (r *UserRepository) GetByID(id int64) (*models.UserModel, error) {
	query := `
		SELECT id, name, email, password_hash, created_at, updated_at
		FROM users
		WHERE id = $1`

	row := r.db.QueryRow(query, id)

	var user models.UserModel
	err := row.Scan(&user.ID, &user.Name, &user.Email, &user.PlainHash, &user.Created_at, &user.Updated_at)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, merrors.ErrUserNotFound
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return &user, nil
}

func (r *UserRepository) GetByEmail(email string) (*models.UserModel, error) {
	query := `
		SELECT id, name, email, password_hash, created_at, updated_at
		FROM users
		WHERE email = $1`

	row := r.db.QueryRow(query, email)

	var user models.UserModel
	err := row.Scan(&user.ID, &user.Name, &user.Email, &user.PlainHash, &user.Created_at, &user.Updated_at)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, merrors.ErrUserNotFound
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return &user, nil
}
