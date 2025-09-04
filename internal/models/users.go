package models

import "time"

type UserModel struct {
	ID           int64     `db:"id"`
	Name         string    `db:"name"`
	Email        string    `db:"email"`
	PasswordHash []byte    `db:"password_hash"`
	Created_at   time.Time `db:"created_at"`
	Updated_at   time.Time `db:"updated_at"`
}

func (m *UserModel) ToResponse() *UserResponse {
	return &UserResponse{
		ID:         m.ID,
		Name:       m.Name,
		Email:      m.Email,
		Created_at: m.Created_at,
		Updated_at: m.Updated_at,
	}
}

type UserResponse struct {
	ID         int64     `json:"id,omitempty"`
	Name       string    `json:"name,omitempty"`
	Email      string    `json:"email,omitempty"`
	Created_at time.Time `json:"created_at,omitempty"`
	Updated_at time.Time `json:"updated_at,omitempty"`
}
