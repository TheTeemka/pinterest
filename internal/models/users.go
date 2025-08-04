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
