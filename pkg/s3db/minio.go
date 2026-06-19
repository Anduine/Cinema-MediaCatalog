package s3db

import (
	"context"
	"fmt"
	"log/slog"

	"catalog-service/internal/config"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

func NewMinioClient(cfg *config.S3Config) *minio.Client {
	minioClient, err := minio.New(cfg.URL, &minio.Options{
		Creds:      credentials.NewStaticV4(cfg.AccessKeyID, cfg.SecretAccessKey, ""),
		Secure:     false,
		MaxRetries: 3,
	})
	if err != nil {
		slog.Error("Помилка при ініціалізації клієнта Minio:", "error", err)
		panic("minio error")
	}

	ctx := context.Background()

	ensureBucketExists(ctx, minioClient, cfg.PrivateBucket, false)

	ensureBucketExists(ctx, minioClient, cfg.PublicBucket, false)

	slog.Info("Успішне підключення до MinIO")

	return minioClient
}

func ensureBucketExists(ctx context.Context, client *minio.Client, bucketName string, makePublic bool) {
	exists, err := client.BucketExists(ctx, bucketName)
	if err != nil {
		slog.Error("Помилка при перевірці існування бакета:", "bucket", bucketName, "error", err)
		panic("minio error")
	}

	if !exists {
		slog.Info("Бакет не існує. Створюємо...", "bucket", bucketName)
		err = client.MakeBucket(ctx, bucketName, minio.MakeBucketOptions{})
		if err != nil {
			slog.Error("Помилка при створенні бакета:", "bucket", bucketName, "error", err)
			panic("minio error")
		}

		// Якщо бакет публічний, встановлюємо політику Read-Only для всіх
		if makePublic {
			policy := fmt.Sprintf(`{
				"Version": "2012-10-17",
				"Statement": [
					{
						"Action": ["s3:GetObject"],
						"Effect": "Allow",
						"Principal": {"AWS": ["*"]},
						"Resource": ["arn:aws:s3:::%s/*"]
					}
				]
			}`, bucketName)

			err = client.SetBucketPolicy(ctx, bucketName, policy)
			if err != nil {
				slog.Error("Помилка при встановленні публічної політики бакета:", "bucket", bucketName, "error", err)
				panic("minio policy error")
			}
			slog.Info("Публічну політику встановлено", "bucket", bucketName)
		}
	}
}
