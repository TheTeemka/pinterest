package handlers

import (
	"log/slog"
	"net/http"

	"github.com/TheTeemka/pinspire/internal/services"
	"github.com/TheTeemka/pinspire/pkg/merrors"
	"github.com/gin-gonic/gin"
)

type ImageHandler struct {
	ImageService *services.ImageService
}

func NewImageHandler(imageService *services.ImageService) *ImageHandler {
	return &ImageHandler{ImageService: imageService}
}

func (h *ImageHandler) UploadImage(c *gin.Context) {
	userID := c.GetInt64("user")

	form, err := c.MultipartForm()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid multipart form"})
		return
	}

	files := form.File["images"]
	if len(files) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no images provided"})
		return
	}
	slog.Debug("uploading images", "count", len(files))
	for _, fileHeader := range files {
		slog.Debug("uploading image", "filename", fileHeader.Filename)
		file, err := fileHeader.Open()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to open file"})
			return
		}
		defer file.Close()
		_, err = h.ImageService.UploadImage(c.Request.Context(), userID, file, fileHeader)
		if err != nil {
			c.JSON(merrors.ToHTTPStatus(err), gin.H{"error": err.Error()})
			return
		}
	}
	c.Status(http.StatusOK)

}

func (h *ImageHandler) GetImages(c *gin.Context) {
	limit := 10
	offset := 0

	images, err := h.ImageService.GetImage(c.Request.Context(), limit, offset)
	if err != nil {
		c.JSON(merrors.ToHTTPStatus(err), err.Error())
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": images,
	})
}
