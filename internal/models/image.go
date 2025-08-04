package models

import "time"

type ImageMetadataModel struct {
	ID     int64
	UserID int64
	Key    string

	CreatedAt time.Time
	UpdatedAt *time.Time
}

func (m *ImageMetadataModel) ToResponse(url string) *ImageMetadataResponse {
	return &ImageMetadataResponse{
		ID:        m.ID,
		UserID:    m.UserID,
		Url:       url,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
}

type ImageMetadataResponse struct {
	ID     int64 `json:"id,omitempty"`
	UserID int64 `json:"user_id,omitempty"`
	//URL must not be included in the struct as it will be derived from the key
	Url       string     `json:"url,omitempty"`
	CreatedAt time.Time  `json:"created_at,omitempty"`
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
}
