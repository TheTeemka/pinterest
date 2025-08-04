package main

import (
	"context"
	"log"
	"log/slog"

	"github.com/TheTeemka/pinspire/internal/config"
	"github.com/TheTeemka/pinspire/internal/database"
	"github.com/TheTeemka/pinspire/internal/handlers"
	"github.com/TheTeemka/pinspire/internal/repo"
	"github.com/TheTeemka/pinspire/internal/services"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/gin-gonic/gin"

	awsconfig "github.com/aws/aws-sdk-go-v2/config"
)

func main() {
	slog.SetLogLoggerLevel(slog.LevelDebug)
	cfg := config.LoadConfig()

	psqlDB := database.NewPSQLConnection(cfg.PSQLSource)

	userRepo := repo.NewUserRepository(psqlDB)
	tokenRepo := repo.NewTokenRepository(psqlDB)
	imageRepo := repo.NewImageMetadataRepo(psqlDB)

	ctx := context.Background()
	awsCfg, err := awsconfig.LoadDefaultConfig(ctx)
	if err != nil {
		log.Fatal("unable to load AWS SDK config, " + err.Error())
	}
	s3Client := s3.NewFromConfig(awsCfg)
	s3Repo := repo.NewS3Repo(s3Client, cfg.S3BucketName)

	tokenService := services.NewTokenService(cfg.AccessSecret, tokenRepo)
	authService := services.NewAuthService(userRepo, tokenService)
	imageService := services.NewImageService(s3Repo, imageRepo)

	authHandler := handlers.NewAuthHandler(authService)
	imageHandler := handlers.NewImageHandler(imageService)
	authMiddleware := handlers.AuthMiddleware(tokenService)
	r := gin.Default()

	api := r.Group("/api")
	{
		authAPI := api.Group("/auth")
		{
			authAPI.POST("/login", authHandler.Login)
			authAPI.POST("/register", authHandler.Create)
			authAPI.POST("/refresh-token", authHandler.RefreshToken)
			authAPI.GET("/me", authMiddleware, authHandler.Me)
		}
		imageAPI := api.Group("/images")
		{
			imageAPI.POST("/upload", authMiddleware, imageHandler.UploadImage)
			imageAPI.GET("/", imageHandler.GetImages)
		}
	}

	slog.Info("Starting server", "port", cfg.Port)
	err = r.Run(cfg.Port)
	if err != nil {
		slog.Error("Failed to start server", "error", err)
		return
	}
	slog.Info("Server was shutdown", "port", cfg.Port)
}
