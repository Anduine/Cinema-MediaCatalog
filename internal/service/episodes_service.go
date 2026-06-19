package service

import (
	"catalog-service/internal/domain"
	"context"

	"github.com/google/uuid"
)

func (s *MediaService) CreateEpisode(ctx context.Context, input *domain.EpisodeInput) (string, error) {
	episodeUuid, err := uuid.NewV7()
	if err != nil {
		return "", err
	}

	input.ID = episodeUuid.String()

	return s.repo.CreateEpisode(ctx, input)
}

func (s *MediaService) UpdateEpisode(ctx context.Context, input *domain.EpisodeInput) error {
	return s.repo.UpdateEpisode(ctx, input)
}

func (s *MediaService) DeleteEpisode(ctx context.Context, id string) error {
	return s.repo.DeleteEpisode(ctx, id)
}
