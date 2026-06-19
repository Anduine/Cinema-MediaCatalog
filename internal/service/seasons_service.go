package service

import (
	"catalog-service/internal/domain"
	"context"

	"github.com/google/uuid"
)

func (s *MediaService) CreateSeason(ctx context.Context, input *domain.SeasonInput) (string, error) {
	seasonUuid, err := uuid.NewV7()
	if err != nil {
		return "", err
	}

	input.ID = seasonUuid.String()

	return s.repo.CreateSeason(ctx, input)
}

func (s *MediaService) UpdateSeason(ctx context.Context, input *domain.SeasonInput) error {
	return s.repo.UpdateSeason(ctx, input)
}

func (s *MediaService) DeleteSeason(ctx context.Context, id string) error {
	return s.repo.DeleteSeason(ctx, id)
}
