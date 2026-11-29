package service

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"time"

	"catalog-service/internal/domain"
	"catalog-service/pkg/broker"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
)

type UploadService struct {
	repo        domain.IMediaRepository
	minioClient *minio.Client
	storage     domain.IFileStorage
	producer    broker.Producer
	rawBucket   string
}

func NewUploadService(repo domain.IMediaRepository, minioClient *minio.Client, storage domain.IFileStorage, producer broker.Producer, rawBucket string) *UploadService {
	return &UploadService{
		repo:        repo,
		minioClient: minioClient,
		storage:     storage,
		producer:    producer,
		rawBucket:   rawBucket,
	}
}

func (s *UploadService) PrepareVideoUpload(ctx context.Context, input domain.UploadVideoInput) (string, string, string, error) {
	newStreamID, _ := uuid.NewV7()

	streamInput := &domain.Stream{
		ID:            newStreamID.String(),
		EpisodeID:     input.EpisodeID,
		TranslationID: input.TranslationID,
		Status:        domain.StreamStatusProcessing,
	}

	streamID, err := s.repo.CreateStream(ctx, streamInput)

	if err != nil {
		return "", "", "", fmt.Errorf("помилка створення відеопотоку: %w", err)
	}

	objectName := fmt.Sprintf("media_%s/trans_%d/s%d/e%d/%s",
		input.MediaID,
		input.TranslationID,
		input.SeasonNumber,
		input.EpisodeNumber,
		input.Filename,
	)

	uploadURL, err := s.storage.GeneratePresignedURL(ctx, s.rawBucket, objectName, time.Hour*1)
	if err != nil {
		return "", "", "", fmt.Errorf("помилка генерації Presigned URL: %w", err)
	}

	return uploadURL, objectName, streamID, nil
}

func (s *UploadService) CompleteVideoUpload(ctx context.Context, input *domain.UploadCompleteInput) error {
	err := s.repo.UpdateStreamStatus(ctx, input.StreamID, domain.StreamStatusProcessing, input.ObjectName)
	if err != nil {
		return fmt.Errorf("помилка оновлення статусу в БД: %w", err)
	}

	event := domain.VideoUploadedEvent{
		StreamID:      input.StreamID,
		MediaID:       input.MediaID,
		TranslationID: input.TranslationID,
		SeasonNumber:  input.SeasonNumber,
		EpisodeNumber: input.EpisodeNumber,
		Bucket:        s.rawBucket,
		ObjectKey:     input.ObjectName,
	}

	if err := s.publishVideoTask(ctx, event); err != nil {
		slog.Error("Не вдалося відправити завдання в RabbitMQ", "streamID", input.StreamID, "error", err)
		return fmt.Errorf("помилка при публікації івенту в RabbitMQ: %w", err)
	}

	slog.Info("Завдання на обробку відео успішно відправлено", "streamID", input.StreamID, "object", input.ObjectName)
	return nil
}

func (s *UploadService) HandleTranscoderResult(ctx context.Context, result *domain.TranscodeResultMessage) error {

	err := s.repo.UpdateStreamStatus(ctx, result.StreamID, result.Status, result.MasterPlaylistURL)
	if err != nil {
		return fmt.Errorf("не вдалося оновити статус після транскодування: %w", err)
	}

	return nil
}

func (s *UploadService) ProcessVideoUpload(ctx context.Context, meta domain.UploadVideoInput, fileHeader *multipart.FileHeader, fileStream io.Reader) error {
	newStreamID, _ := uuid.NewV7()

	streamInput := &domain.Stream{
		ID:            newStreamID.String(),
		EpisodeID:     meta.EpisodeID,
		TranslationID: meta.TranslationID,
		Status:        domain.StreamStatusUploading,
	}

	streamID, err := s.repo.CreateStream(ctx, streamInput)

	if err != nil {
		return fmt.Errorf("помилка створення відеопотоку: %w", err)
	}

	meta.StreamID = streamID

	objectKey := fmt.Sprintf("media_%s/trans_%d/s%d/e%d/%s",
		meta.MediaID,
		meta.TranslationID,
		meta.SeasonNumber,
		meta.EpisodeNumber,
		fileHeader.Filename,
	)
	bucketName := "raw-media"

	// стрімінгове завантаження в MinIO
	_, err = s.minioClient.PutObject(ctx, bucketName, objectKey, fileStream, fileHeader.Size, minio.PutObjectOptions{
		ContentType: fileHeader.Header.Get("Content-Type"),
	})
	if err != nil {
		return fmt.Errorf("помилка при завантаженні файлу в MinIO: %w", err)
	}

	event := domain.VideoUploadedEvent{
		StreamID:      meta.StreamID,
		MediaID:       meta.MediaID,
		TranslationID: meta.TranslationID,
		SeasonNumber:  meta.SeasonNumber,
		EpisodeNumber: meta.EpisodeNumber,
		Bucket:        bucketName,
		ObjectKey:     objectKey,
	}

	if err := s.publishVideoTask(ctx, event); err != nil {
		return fmt.Errorf("помилка при публікації івенту в RabbitMQ: %w", err)
	}

	return nil
}

// publishVideoTask отправляет задачу транскодинга в общий topic-exchange.
// Очередь video_tasks объявляет и биндит сам transcoder.
func (s *UploadService) publishVideoTask(ctx context.Context, event domain.VideoUploadedEvent) error {
	return s.producer.Publish(ctx, broker.ProduceOptions{
		Exchange:   domain.EventsExchange,
		RoutingKey: domain.VideoUploadedRoutingKey,
	}, event)
}
