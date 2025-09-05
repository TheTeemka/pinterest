package models

import "time"

type ImageMetadataModel struct {
	ID     int64  `db:"id"`
	UserID int64  `db:"user_id"`
	Key    string `db:"key"`

	Height     int    `db:"height"`
	Width      int    `db:"width"`
	BgHexColor string `db:"bg_hex_color"`

	PerceptionHash string `db:"perception_hash"`

	CreatedAt time.Time  `db:"created_at"`
	UpdatedAt *time.Time `db:"updated_at"`
}

func (m *ImageMetadataModel) ToResponse(url string) *ImageMetadataResponse {
	return &ImageMetadataResponse{
		ID:     m.ID,
		UserID: m.UserID,
		Url:    url,

		Height:     m.Height,
		Width:      m.Width,
		BgHexColor: m.BgHexColor,

		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
}

type ImageMetadataResponse struct {
	ID         int64      `json:"id,omitempty"`
	UserID     int64      `json:"user_id,omitempty"`
	Height     int        `json:"height,omitempty"`
	Width      int        `json:"width,omitempty"`
	BgHexColor string     `json:"bg_hex_color,omitempty"`
	Url        string     `json:"url,omitempty"`
	CreatedAt  time.Time  `json:"created_at,omitempty"`
	UpdatedAt  *time.Time `json:"updated_at,omitempty"`
}
