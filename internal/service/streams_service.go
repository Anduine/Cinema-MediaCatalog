package service

import (
	"catalog-service/internal/domain"
	"context"
	"log/slog"
	"path"
)

func (s *MediaService) GetStreamByID(ctx context.Context, id string) (*domain.Stream, error) {
	return s.repo.GetStreamByID(ctx, id)
}

func (s *MediaService) UpdateStream(ctx context.Context, input *domain.Stream) error {
	return s.repo.UpdateStream(ctx, input)
}

func (s *MediaService) DeleteStream(ctx context.Context, id string) error {
	stream, err := s.repo.GetStreamByID(ctx, id)
	if err != nil {
		return err
	}

	if stream.MasterPlaylistURL != "" {
		go func(playlistURL string) {
			bgCtx := context.Background()

			objectKey := stream.MasterPlaylistURL

			// path.Dir відрізає ім'я файлу і залишає префікс: "videos/uuid/s1-e1"
			// Додаємо "/", щоб MinIO сприймав це як папку
			folderPrefix := path.Dir(objectKey) + "/"

			slog.Info("Починаємо фонове видалення папки HLS", "prefix", folderPrefix)

			err := s.storage.DeleteFolder(bgCtx, s.publicBucket, folderPrefix)
			if err != nil {
				// Логуємо помилку. Навіть якщо файли зависли, система продовжує працювати стабільно.
				slog.Error("Помилка при фоновому очищенні MinIO", "prefix", folderPrefix, "error", err)
			} else {
				slog.Info("Папка HLS успішно видалена", "prefix", folderPrefix)
			}
		}(stream.MasterPlaylistURL)
	}

	return s.repo.DeleteStream(ctx, id)
}
