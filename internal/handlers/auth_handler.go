package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/TheTeemka/pinterest/internal/services"
	"github.com/TheTeemka/pinterest/pkg/merrors"
	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	AuthService *services.AuthService
}

func NewAuthHandler(authService *services.AuthService) *AuthHandler {
	return &AuthHandler{AuthService: authService}
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	accessToken, refreshToken, err := h.AuthService.Login(req.Email, req.Password)
	if err != nil {
		c.JSON(merrors.ToHTTPStatus(err), gin.H{"error": err.Error()})
		return
	}

	setRefreshTokenCookie(c, refreshToken)
	c.JSON(http.StatusOK, gin.H{
		"access_token": accessToken,
	})
}

func (h *AuthHandler) Create(c *gin.Context) {
	var req struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	err := h.AuthService.CreateUser(req.Name, req.Email, req.Password)
	if err != nil {
		c.JSON(merrors.ToHTTPStatus(err), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "user created successfully"})
}

func (h *AuthHandler) Me(c *gin.Context) {
	userID := c.GetInt64("user")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	user, err := h.AuthService.GetUserByID(userID)
	if err != nil {
		c.JSON(merrors.ToHTTPStatus(err), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, user)

}

func (h *AuthHandler) GetUserByID(c *gin.Context) {
	userIDStr := c.Param("id")
	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil || userID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	user, err := h.AuthService.GetUserByID(userID)
	if err != nil {
		c.JSON(merrors.ToHTTPStatus(err), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, user)

}

func (h *AuthHandler) RefreshToken(c *gin.Context) {
	refreshToken, err := c.Cookie(CookieRefreshToken)
	if err != nil {
		if errors.Is(err, http.ErrNoCookie) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "missing refresh token"})
			return
		}
		deleteRefreshTokenCookie(c)
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid refresh token"})
		return
	}

	accessToken, newRefreshToken, err := h.AuthService.RefreshToken(refreshToken)
	if err != nil {
		c.JSON(merrors.ToHTTPStatus(err), gin.H{"error": err.Error()})
		return
	}

	setRefreshTokenCookie(c, newRefreshToken)
	c.JSON(http.StatusOK, gin.H{
		"access_token": accessToken,
	})
}

const CookieRefreshToken = "refresh_token"

func setRefreshTokenCookie(c *gin.Context, refreshToken string) {
	c.SetCookie(CookieRefreshToken, refreshToken, 3600*24*30, "/", "", false, true)
}

func deleteRefreshTokenCookie(c *gin.Context) {
	c.SetCookie(CookieRefreshToken, "", -1, "/", "", false, true)
}
