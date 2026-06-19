package service

import (
	"catalog-service/internal/domain"
	"context"
)

func (s *MediaService) GetCategories(ctx context.Context) ([]*domain.Category, error) {
	return s.repo.GetCategories(ctx)
}
