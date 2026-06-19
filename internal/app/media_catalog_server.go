package app

import (
	"catalog-service/internal/config"
	"catalog-service/internal/delivery/rest"
	"catalog-service/internal/repository"
	"catalog-service/internal/server"
	"catalog-service/internal/service"
	"catalog-service/internal/storage"
	"catalog-service/pkg/database"
	"catalog-service/pkg/jwt"
	"catalog-service/pkg/rabbitmq"
	"catalog-service/pkg/s3db"
)

func Run(cfg *config.Config) {
	db := database.NewPostgresConnection(&cfg.DB)
	defer db.Close()

	jwtManager := jwt.NewManager(cfg.Tokens.SecretJWTKey)

	minioClient := s3db.NewMinioClient(&cfg.S3)
	minioStorage := storage.NewMinioStorage(minioClient, cfg.S3.PublicURL, cfg.S3)

	rabbitmqClient := rabbitmq.NewRabbitMQClient(&cfg.RabbitMQ)
	defer rabbitmqClient.Close()

	repo := repository.NewPostgresMediaRepo(db)
	mediaService := service.NewMediaService(repo, minioStorage, cfg.S3.PublicBucket)
	uploadService := service.NewUploadService(repo, minioClient, minioStorage, rabbitmqClient, cfg.S3.PrivateBucket)
	handler := rest.NewMediaHandler(mediaService, uploadService)

	router := server.NewRouter(handler, jwtManager)

	server.StartServer(cfg.Port, cfg.Timeout, router)
}
