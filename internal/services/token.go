package services

import (
	"crypto/rand"
	"fmt"
	"time"

	"github.com/TheTeemka/pinspire/internal/merrors"
	"github.com/TheTeemka/pinspire/internal/models"
	"github.com/TheTeemka/pinspire/internal/repo"
	"github.com/golang-jwt/jwt/v5"
)

type TokenService struct {
	accessSecret []byte
	tokenRepo    *repo.TokenRepository
}

func NewTokenService(accessSecret []byte, tokenRepo *repo.TokenRepository) *TokenService {
	return &TokenService{
		accessSecret: accessSecret,
		tokenRepo:    tokenRepo,
	}
}

func (ts *TokenService) GenerateAccessToken(userID int64) (string, error) {
	const accessTokenLifeTime = 5 * time.Minute
	claims := models.CustomClaims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(accessTokenLifeTime)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(ts.accessSecret)
}

func (ts *TokenService) ValidateAccessToken(tokenStr string) (models.CustomClaims, error) {
	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (any, error) {
		return ts.accessSecret, nil
	})
	if err != nil || !token.Valid {
		return models.CustomClaims{}, fmt.Errorf("failed to parse access token: %w", err)
	}

	return token.Claims.(models.CustomClaims), nil
}

func (ts *TokenService) GenerateRefreshToken(userID int64) ([]byte, error) {
	const refreshTokenLifeTime = 24 * time.Hour

	token := randomStringGenerator(32)
	err := ts.tokenRepo.Create(userID, token, time.Now().Add(refreshTokenLifeTime))
	if err != nil {
		return nil, fmt.Errorf("failed to create refresh token: %w", err)
	}

	return token, err
}

func (ts *TokenService) ValidateRefreshToken(token []byte) (*models.TokenModel, error) {
	t, err := ts.tokenRepo.Get(token)
	if err != nil {
		return nil, fmt.Errorf("failed to get token: %w", err)
	}

	if t.Expired() {
		ts.DeleteRefreshToken(t.ID)
		return nil, merrors.ErrTokenExpired
	}

	return t, err
}

func (ts *TokenService) DeleteRefreshToken(tokenID int64) error {
	err := ts.tokenRepo.Delete(tokenID)
	return err
}

func randomStringGenerator(byteSize int) []byte {
	b := make([]byte, byteSize)
	_, err := rand.Read(b)
	if err != nil {
		panic(err)
	}
	return b
}
