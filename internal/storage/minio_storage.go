package storage

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"strings"
	"time"

	"catalog-service/internal/config"
	"catalog-service/internal/domain"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type minioStorage struct {
	client        *minio.Client
	presignClient *minio.Client
	endpoint      string // "http://localhost:9000"
}

func NewMinioStorage(client *minio.Client, endpoint string, cfg config.S3Config) domain.IFileStorage {
	presignClient, _ := minio.New("localhost:9000", &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKeyID, cfg.SecretAccessKey, ""),
		Secure: false,
		Region: "us-east-1", // ВАЖЛИВО! Це зупиняє Go від спроб пінгувати localhost
	})

	return &minioStorage{
		client:        client,
		presignClient: presignClient,
		endpoint:      endpoint,
	}
}

func (s *minioStorage) GeneratePresignedURL(ctx context.Context, bucketName string, objectName string, expiry time.Duration) (string, error) {
	presignedURL, err := s.presignClient.PresignedPutObject(ctx, bucketName, objectName, expiry)
	if err != nil {
		return "", err
	}

	presignedURL.Host = s.endpoint

	return presignedURL.String(), nil
}

func (s *minioStorage) Upload(ctx context.Context, bucketName string, objectName string, fileData []byte, contentType string) (string, error) {
	reader := bytes.NewReader(fileData)
	fileSize := int64(len(fileData))

	_, err := s.client.PutObject(ctx, bucketName, objectName, reader, fileSize, minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		return "", fmt.Errorf("failed to upload object to minio: %w", err)
	}

	fileURL := fmt.Sprintf("%s/%s", bucketName, objectName)
	return fileURL, nil
}

func (s *minioStorage) Delete(ctx context.Context, bucketName string, objectName string) error {
	err := s.client.RemoveObject(ctx, bucketName, objectName, minio.RemoveObjectOptions{})
	if err != nil {
		return fmt.Errorf("failed to delete object from minio: %w", err)
	}
	return nil
}

func (s *minioStorage) DeleteFolder(ctx context.Context, bucketName string, prefix string) error {
	// 1. Отримуємо канал з усіма об'єктами, які починаються на вказаний префікс
	opts := minio.ListObjectsOptions{
		Prefix:    prefix,
		Recursive: true,
	}
	objectsCh := s.client.ListObjects(ctx, bucketName, opts)

	// 2. Створюємо канал для передачі об'єктів на видалення
	objectsToDelete := make(chan minio.ObjectInfo)

	// Запускаємо читання з objectsCh і запис у objectsToDelete в окремій горутині
	go func() {
		defer close(objectsToDelete)
		for obj := range objectsCh {
			if obj.Err != nil {
				slog.Debug("Помилка при читанні об'єкта для видалення:", "error", obj.Err)
				continue
			}
			objectsToDelete <- obj
		}
	}()

	// 3. Відправляємо команду RemoveObjects, яка масово видаляє файли
	errorCh := s.client.RemoveObjects(ctx, bucketName, objectsToDelete, minio.RemoveObjectsOptions{})

	// Перевіряємо, чи були помилки під час видалення конкретних файлів
	hasErrors := false
	for errObj := range errorCh {
		slog.Debug("Помилка видалення файлу:", "object", errObj.ObjectName, "error", errObj.Err)
		hasErrors = true
	}

	if hasErrors {
		return fmt.Errorf("виникли помилки при видаленні файлів з префіксом %s", prefix)
	}

	return nil
}

func ExtractObjectNameFromURL(fullURL string) string {
	if fullURL == "" {
		return ""
	}

	parsedURL, err := url.Parse(fullURL)
	if err != nil {
		return ""
	}

	path := parsedURL.Path

	// Розділяємо шлях максимум на дві частини за першим зустрічним слешем.
	// Частина 1: ім'я бакета ("public-bucket")
	// Частина 2: повне ім'я об'єкта зі всіма підпапками ("avatars/user-123.jpg")
	parts := strings.SplitN(path, "/", 2)

	// Якщо слешів у шляху взагалі не було або після бакета нічого немає
	if len(parts) < 2 || parts[1] == "" {
		return ""
	}

	// Повертаємо очищене ім'я об'єкта для подальшого видалення через MinIO SDK
	return parts[1]
}
