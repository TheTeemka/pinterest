package models

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type CustomClaims struct {
	UserID int64
	jwt.RegisteredClaims
}

type TokenModel struct {
	ID         int64
	Token      []byte
	UserID     int64
	ExpiryDate time.Time
}

func (t *TokenModel) Expired() bool {
	return t.ExpiryDate.Before(time.Now())
}
