package main

import (
	"log/slog"
	"net/http"

	"github.com/TheTeemka/pinterest/internal/clients"
	"github.com/TheTeemka/pinterest/internal/config"
	"github.com/TheTeemka/pinterest/internal/database"
	"github.com/TheTeemka/pinterest/internal/handlers"
	"github.com/TheTeemka/pinterest/internal/repo"
	"github.com/TheTeemka/pinterest/internal/services"
	"github.com/gin-gonic/gin"
)

func main() {
	slog.SetLogLoggerLevel(slog.LevelDebug)
	cfg := config.LoadConfig()

	psqlDB := database.NewPSQLConnection(cfg.PSQLSource)

	userRepo := repo.NewUserRepository(psqlDB)
	tokenRepo := repo.NewTokenRepository(psqlDB)
	imageRepo := repo.NewImageMetadataRepo(psqlDB)

	// ctx := context.Background()
	// awsCfg, err := awsconfig.LoadDefaultConfig(ctx)
	// if err != nil {
	// 	log.Fatal("unable to load AWS SDK config, " + err.Error())
	// }
	// s3Client := s3.NewFromConfig(awsCfg)
	// s3Repo := repo.NewS3storage(s3Client, cfg.S3BucketName)
	imageStorage, err := clients.NewLocalImageStorageClient("http://192.168.101.2:8081")
	if err != nil {
		slog.Error("Failed to create image storage client", "error", err)
		return
	}

	tokenService := services.NewTokenService(cfg.AccessSecret, tokenRepo)
	authService := services.NewAuthService(userRepo, tokenService)
	imageService := services.NewImageService(imageStorage, imageRepo)

	authHandler := handlers.NewAuthHandler(authService)
	imageHandler := handlers.NewImageHandler(imageService)
	authMiddleware := handlers.AuthMiddleware(tokenService)
	r := gin.Default()

	r.StaticFS("/assets", http.Dir("../frontend/dist/assets"))

	r.NoRoute(func(c *gin.Context) {
		c.File("../frontend/dist/index.html")
	})

	api := r.Group("/api")
	{
		authAPI := api.Group("/auth")
		{
			authAPI.POST("/login", authHandler.Login)
			authAPI.POST("/register", authHandler.Create)
			authAPI.POST("/refresh", authHandler.RefreshToken)
			authAPI.GET("/me", authMiddleware, authHandler.Me)
		}
		userAPI := api.Group("/users")
		{
			userAPI.GET("/:id", authHandler.GetUserByID)
		}
		imageAPI := api.Group("/images")
		{
			imageAPI.POST("/upload", authMiddleware, imageHandler.UploadImage)
			imageAPI.GET("/", imageHandler.ListImages)
			imageAPI.GET("/:id", imageHandler.GetImageByID)
			imageAPI.GET("/similar/:id", imageHandler.ListImagesSimilar)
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
