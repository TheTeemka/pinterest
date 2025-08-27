package services

import (
	"context"
	"fmt"
	"log/slog"
	"mime/multipart"
	"strconv"

	"github.com/TheTeemka/pinspire/internal/models"
	"github.com/TheTeemka/pinspire/internal/repo"
)

type ImageService struct {
	imageStorage      repo.ImageStore
	imageMetadataRepo *repo.ImageMetadataRepo
}

func NewImageService(imageStorage repo.ImageStore, imageMetadataRepo *repo.ImageMetadataRepo) *ImageService {
	return &ImageService{
		imageStorage:      imageStorage,
		imageMetadataRepo: imageMetadataRepo,
	}
}
func (s *ImageService) UploadImage(ctx context.Context, userID int64, file multipart.File, fileHeader *multipart.FileHeader) (string, error) {
	data := make([]byte, fileHeader.Size)
	_, err := file.Read(data)
	if err != nil {
		return "", fmt.Errorf("failed to read file: %w", err)
	}

	folder := strconv.FormatInt(userID, 10)
	key, err := s.imageStorage.UploadImage(
		ctx,
		data,
		fileHeader.Header.Get("Context-Type"),
		fileHeader.Filename,
		folder)

	slog.Debug("image uploaded", "userID", userID, "key", key, "err", err)

	if err != nil {
		return "", err
	}
	slog.Debug("image uploaded", "userID", userID, "key", key)

	err = s.imageMetadataRepo.Create(ctx, userID, key)
	if err != nil {
		return "", err
	}
	return key, nil
}

func (s *ImageService) GetImage(ctx context.Context, limit, offset int) ([]*models.ImageMetadataResponse, error) {
	if limit == 0 {
		limit = 10
	}
	images, err := s.imageMetadataRepo.GetList(ctx, limit, offset)
	if err != nil {
		return nil, err
	}

	imageRes := make([]*models.ImageMetadataResponse, 0, len(images))
	for _, image := range images {
		imageRes = append(imageRes, image.ToResponse(
			s.imageStorage.ConstructURL(image.Key),
		))
	}

	return imageRes, nil
}

func (s *ImageService) GetImageFromUser(ctx context.Context, userID int64, limit, offset int) ([]*models.ImageMetadataResponse, error) {
	images, err := s.imageMetadataRepo.GetListByUserID(ctx, userID, limit, offset)
	if err != nil {
		return nil, err
	}

	imageRes := make([]*models.ImageMetadataResponse, len(images))
	for _, image := range images {
		imageRes = append(imageRes, image.ToResponse(
			s.imageStorage.ConstructURL(image.Key),
		))
	}

	return imageRes, nil
}
