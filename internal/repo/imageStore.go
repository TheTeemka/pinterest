package repo

import (
	"context"
)

type ImageStore interface {
	UploadImage(ctx context.Context, data []byte, contentType string, fileName string, folder string) (string, error)
	DeleteImage(ctx context.Context, key string) error
	ConstructURL(key string) string
}
