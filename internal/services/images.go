package services

import (
	"context"
	"log/slog"
	"mime/multipart"
	"strconv"

	"github.com/TheTeemka/pinspire/internal/models"
	"github.com/TheTeemka/pinspire/internal/repo"
)

type ImageService struct {
	s3Repo            *repo.S3Repo
	imageMetadataRepo *repo.ImageMetadataRepo
}

func NewImageService(s3Repo *repo.S3Repo, imageMetadataRepo *repo.ImageMetadataRepo) *ImageService {
	return &ImageService{
		s3Repo:            s3Repo,
		imageMetadataRepo: imageMetadataRepo,
	}
}
func (s *ImageService) UploadImage(ctx context.Context, userID int64, file multipart.File, fileHeader *multipart.FileHeader) (string, error) {
	key, err := s.s3Repo.UploadImage(ctx, file, fileHeader, strconv.FormatInt(userID, 10))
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
	images, err := s.imageMetadataRepo.GetList(ctx, limit, offset)
	if err != nil {
		return nil, err
	}

	imageRes := make([]*models.ImageMetadataResponse, len(images))
	for _, image := range images {
		imageRes = append(imageRes, image.ToResponse(
			s.s3Repo.ConstructURL(image.Key),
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
			s.s3Repo.ConstructURL(image.Key),
		))
	}

	return imageRes, nil
}
