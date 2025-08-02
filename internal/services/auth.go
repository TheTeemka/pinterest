package services

import (
	"errors"
	"regexp"

	"github.com/TheTeemka/pinspire/internal/merrors"
	"github.com/TheTeemka/pinspire/internal/repo"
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

func (au *AuthService) Login(email, password string) (string, []byte, error) {
	if !IsValidEmail(email) {
		return "", nil, merrors.ErrInvalidEmail
	}
	if len(password) < 8 {
		return "", nil, merrors.ErrInvalidPassword
	}

	user, err := au.usersRepo.GetByEmail(email)
	if err != nil {
		return "", nil, err
	}

	match, err := checkPassword(password, user.PlainHash)
	if err != nil {
		return "", nil, err
	}
	if !match {
		return "", nil, merrors.ErrInvalidCredentials
	}

	accessToken, err := au.tokenService.GenerateAccessToken(user.ID)
	if err != nil {
		return "", nil, err
	}
	refreshToken, err := au.tokenService.GenerateRefreshToken(user.ID)
	if err != nil {
		return "", nil, err
	}

	return accessToken, refreshToken, nil
}

func (au *AuthService) CreateUser(name, email, password string) error {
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

	err = au.usersRepo.Create(name, email, hash)
	return err
}

func (au *AuthService) RefreshToken(token []byte) (string, []byte, error) {
	tokenModel, err := au.tokenService.ValidateRefreshToken(token)
	if err != nil {
		return "", nil, err
	}

	user, err := au.usersRepo.GetByID(tokenModel.UserID)
	if err != nil {
		return "", nil, err
	}

	accessToken, err := au.tokenService.GenerateAccessToken(user.ID)
	if err != nil {
		return "", nil, err
	}

	refreshToken, err := au.tokenService.GenerateRefreshToken(user.ID)
	if err != nil {
		return "", nil, err
	}

	err = au.tokenService.DeleteRefreshToken(tokenModel.ID)
	if err != nil {
		return "", nil, err
	}

	return accessToken, refreshToken, nil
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
