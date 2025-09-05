package services

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"mime/multipart"
	"strconv"

	"github.com/TheTeemka/pinterest/internal/models"
	"github.com/TheTeemka/pinterest/internal/repo"
	"github.com/TheTeemka/pinterest/pkg/utils"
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

	if err != nil {
		return "", err
	}

	w, h, c, err := imageStats(data)
	if err != nil {
		return "", err
	}

	hash, err := utils.ComputeAllStructureHashes(bytes.NewReader(data))
	if err != nil {
		return "", err
	}

	err = s.imageMetadataRepo.Create(ctx, &models.ImageMetadataModel{
		UserID:         userID,
		Key:            key,
		Height:         h,
		Width:          w,
		BgHexColor:     c,
		PerceptionHash: utils.HashToBitString(hash),
	})

	if err != nil {
		return "", err
	}
	return key, nil
}

func (s *ImageService) GetImage(ctx context.Context, limit, offset int) ([]*models.ImageMetadataResponse, int64, error) {
	if limit == 0 {
		limit = 10
	}
	total, err := s.imageMetadataRepo.GetTotal(ctx)
	if err != nil {
		return nil, 0, err
	}

	images, err := s.imageMetadataRepo.GetList(ctx, limit, offset)
	if err != nil {
		return nil, 0, err
	}

	imageRes := make([]*models.ImageMetadataResponse, 0, len(images))
	for _, image := range images {
		imageRes = append(imageRes, image.ToResponse(
			s.imageStorage.ConstructURL(image.Key),
		))
	}

	return imageRes, total, nil
}

func (s *ImageService) GetImageByID(ctx context.Context, id int64) (*models.ImageMetadataResponse, error) {
	image, err := s.imageMetadataRepo.GetImageByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return image.ToResponse(
		s.imageStorage.ConstructURL(image.Key),
	), nil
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

func imageStats(data []byte) (int, int, string, error) {
	color, err := utils.AverageColor(bytes.NewBuffer(data))
	if err != nil {
		return 0, 0, "", err
	}

	width, height, err := utils.ImageDimentsions(bytes.NewBuffer(data))
	if err != nil {
		return 0, 0, "", err
	}

	return width, height, utils.ColorToHex(color), nil
}

func (s *ImageService) GetClosestImage(ctx context.Context, targetImageID int64, limit, offset int) ([]*models.ImageMetadataResponse, int64, error) {
	if limit == 0 {
		limit = 10
	}
	total, err := s.imageMetadataRepo.GetTotal(ctx)
	if err != nil {
		return nil, 0, err
	}

	targetImage, err := s.imageMetadataRepo.GetImageByID(ctx, targetImageID)
	if err != nil {
		return nil, 0, err
	}

	slog.Info("Target image pHash", "pHash", targetImage.PerceptionHash)

	images, err := s.imageMetadataRepo.GetListClosestTo(ctx, targetImage.PerceptionHash, limit, offset)
	if err != nil {
		return nil, 0, err
	}

	imageRes := make([]*models.ImageMetadataResponse, 0, len(images))
	for _, image := range images {
		imageRes = append(imageRes, image.ToResponse(
			s.imageStorage.ConstructURL(image.Key),
		))
	}

	return imageRes, total, nil
}
