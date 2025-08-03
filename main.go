package main

import (
	"log/slog"

	"github.com/TheTeemka/pinspire/internal/config"
	"github.com/TheTeemka/pinspire/internal/database"
	"github.com/TheTeemka/pinspire/internal/handlers"
	"github.com/TheTeemka/pinspire/internal/repo"
	"github.com/TheTeemka/pinspire/internal/services"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.LoadConfig()

	psqlDB := database.NewPSQLConnection(cfg.PSQLSource)
	userRepo := repo.NewUserRepository(psqlDB)
	tokenRepo := repo.NewTokenRepository(psqlDB)

	tokenService := services.NewTokenService(cfg.AccessSecret, tokenRepo)
	authService := services.NewAuthService(userRepo, tokenService)

	authHandler := handlers.NewAuthHandler(authService)

	r := gin.Default()

	api := r.Group("/api")
	{
		authAPI := api.Group("/auth")
		authAPI.POST("/login", authHandler.Login)
		authAPI.POST("/register", authHandler.Create)
		authAPI.POST("/refresh-token", authHandler.RefreshToken)
	}

	slog.Info("Starting server", "port", cfg.Port)
	err := r.Run(cfg.Port)
	if err != nil {
		slog.Error("Failed to start server", "error", err)
		return
	}
	slog.Info("Server was shutdown", "port", cfg.Port)
}
