package handlers

import (
	"errors"
	"net/http"

	"github.com/TheTeemka/pinspire/internal/services"
	"github.com/TheTeemka/pinspire/pkg/merrors"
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

func (h *AuthHandler) RefreshToken(c *gin.Context) {
	refreshToken, err := c.Cookie(CookieRefreshToken)
	if err != nil {
		if errors.Is(err, http.ErrNoCookie) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing refresh token"})
			return
		}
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
