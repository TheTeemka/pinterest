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
	ID         int64     `db:"id"`
	Token      []byte    `db:"token"`
	UserID     int64     `db:"user_id"`
	ExpiryDate time.Time `db:"expiry_date"`
}

func (t *TokenModel) Expired() bool {
	return t.ExpiryDate.Before(time.Now())
}
