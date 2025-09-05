package services

import (
	"context"
	"encoding/base64"
	"errors"
	"regexp"

	"github.com/TheTeemka/pinterest/internal/models"
	"github.com/TheTeemka/pinterest/internal/repo"
	"github.com/TheTeemka/pinterest/pkg/merrors"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	usersRepo    *repo.UserRepository
	tokenService *TokenService
}

func NewAuthService(usersRepo *repo.UserRepository, tokenService *TokenService) *AuthService {
	return &AuthService{
		usersRepo:    usersRepo,
		tokenService: tokenService,
	}
}

func (au *AuthService) Login(email, password string) (string, string, error) {
	if !IsValidEmail(email) || len(password) < 8 {
		return "", "", merrors.ErrInvalidCredentials
	}

	user, err := au.usersRepo.GetByEmail(context.Background(), email)
	if err != nil {
		return "", "", err
	}

	match, err := checkPassword(password, user.PasswordHash)
	if err != nil {
		return "", "", err
	}
	if !match {
		return "", "", merrors.ErrInvalidCredentials
	}

	accessToken, err := au.tokenService.GenerateAccessToken(user.ID)
	if err != nil {
		return "", "", err
	}
	refreshToken, err := au.tokenService.GenerateRefreshToken(user.ID)
	if err != nil {
		return "", "", err
	}

	refreshTokenStr := base64.StdEncoding.EncodeToString(refreshToken)
	return accessToken, refreshTokenStr, nil
}

func (au *AuthService) CreateUser(name, email, password string) error {
	if len(name) == 0 {
		return merrors.ErrInvalidName
	}
	if !IsValidEmail(email) {
		return merrors.ErrInvalidEmail
	}
	if len(password) < 8 {
		return merrors.ErrInvalidPassword
	}

	hash, err := hashPassword(password)
	if err != nil {
		return err
	}

	err = au.usersRepo.Create(context.Background(), name, email, hash)
	return err
}

func (au *AuthService) GetUserByID(id int64) (*models.UserResponse, error) {
	user, err := au.usersRepo.GetByID(context.Background(), id)
	if err != nil {
		return nil, err
	}
	return user.ToResponse(), nil
}

func (au *AuthService) RefreshToken(token string) (string, string, error) {
	oldRefreshToken, err := base64.StdEncoding.DecodeString(token)
	if err != nil {
		return "", "", merrors.ErrInvalidRefreshToken
	}

	tokenModel, err := au.tokenService.ValidateRefreshToken(oldRefreshToken)
	if err != nil {
		return "", "", err
	}

	user, err := au.usersRepo.GetByID(context.Background(), tokenModel.UserID)
	if err != nil {
		return "", "", err
	}

	accessToken, err := au.tokenService.GenerateAccessToken(user.ID)
	if err != nil {
		return "", "", err
	}

	refreshToken, err := au.tokenService.GenerateRefreshToken(user.ID)
	if err != nil {
		return "", "", err
	}

	err = au.tokenService.DeleteRefreshToken(tokenModel.ID)
	if err != nil {
		return "", "", err
	}

	refreshTokenStr := base64.StdEncoding.EncodeToString(refreshToken)
	return accessToken, refreshTokenStr, nil
}

func hashPassword(plainPassword string) ([]byte, error) {
	return bcrypt.GenerateFromPassword([]byte(plainPassword), bcrypt.DefaultCost)
}

func checkPassword(plainPassword string, hashPassword []byte) (bool, error) {
	err := bcrypt.CompareHashAndPassword(hashPassword, []byte(plainPassword))
	if err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)

func IsValidEmail(email string) bool {
	return emailRegex.MatchString(email)
}
