package handlers

import (
	"net/http"
	"strconv"

	"github.com/TheTeemka/pinterest/internal/models"
	"github.com/TheTeemka/pinterest/internal/services"
	"github.com/TheTeemka/pinterest/pkg/merrors"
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

	for _, fileHeader := range files {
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

func (h *ImageHandler) GetImageByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid image id"})
	}

	img, err := h.ImageService.GetImageByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(merrors.ToHTTPStatus(err), err.Error())
		return
	}

	c.JSON(http.StatusOK, img)
}

func (h *ImageHandler) ListImages(c *gin.Context) {
	var limit, offset int
	var err error
	if c.Query("limit") != "" {
		limit, err = strconv.Atoi(c.Query("limit"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid limit"})
			return
		}
	}

	if c.Query("offset") != "" {
		offset, err = strconv.Atoi(c.Query("offset"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid offset"})
			return
		}
	}

	images, total, err := h.ImageService.GetImage(c.Request.Context(), limit, offset)
	if err != nil {
		c.JSON(merrors.ToHTTPStatus(err), err.Error())
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"images": images,
		"meta": models.Pagination{
			Total:  total,
			Limit:  limit,
			Offset: offset,
		},
	})
}

func (h *ImageHandler) ListImagesSimilar(c *gin.Context) {
	var limit, offset int
	var targetID int64
	var err error
	if c.Query("limit") != "" {
		limit, err = strconv.Atoi(c.Query("limit"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid limit"})
			return
		}
	}

	if c.Query("offset") != "" {
		offset, err = strconv.Atoi(c.Query("offset"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid offset"})
			return
		}
	}

	targetIDStr := c.Param("id")
	if targetIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "empty id"})
		return
	}

	targetID, err = strconv.ParseInt(targetIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	images, total, err := h.ImageService.GetClosestImage(c.Request.Context(), targetID, limit, offset)
	if err != nil {
		c.JSON(merrors.ToHTTPStatus(err), err.Error())
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"images": images,
		"meta": models.Pagination{
			Total:  total,
			Limit:  limit,
			Offset: offset,
		},
	})
}
