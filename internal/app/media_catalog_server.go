package app

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"catalog-service/internal/config"
	"catalog-service/internal/delivery/rest"
	"catalog-service/internal/repository"
	"catalog-service/internal/server"
	"catalog-service/internal/service"
	"catalog-service/internal/storage"
	"catalog-service/pkg/broker/rabbitmq"
	"catalog-service/pkg/database"
	"catalog-service/pkg/jwt"
	"catalog-service/pkg/s3db"
)

func Run(cfg *config.Config) {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db := database.NewPostgresConnection(&cfg.DB)
	defer db.Close()

	jwtManager := jwt.NewManager(cfg.Tokens.SecretJWTKey)

	minioClient := s3db.NewMinioClient(&cfg.S3)
	minioStorage := storage.NewMinioStorage(minioClient, cfg.S3.PublicURL, cfg.S3)

	rabbitCM := rabbitmq.NewConnectionManager(ctx, cfg.RabbitMQ.URL)
	defer rabbitCM.Close()

	producer := rabbitmq.NewProducer(rabbitCM)
	defer producer.Close()

	repo := repository.NewPostgresMediaRepo(db)
	mediaService := service.NewMediaService(repo, minioStorage, cfg.S3.PublicBucket)
	uploadService := service.NewUploadService(repo, minioClient, minioStorage, producer, cfg.S3.PrivateBucket)
	handler := rest.NewMediaHandler(mediaService, uploadService)

	router := server.NewRouter(handler, jwtManager)

	server.StartServer(cfg.Port, cfg.Timeout, router)
}
