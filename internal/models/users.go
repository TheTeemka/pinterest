package models

import "time"

type UserModel struct {
	ID         int64
	Name       string
	Email      string
	PlainHash  []byte
	Created_at time.Time
	Updated_at time.Time
}
