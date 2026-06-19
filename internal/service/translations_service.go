package service

import (
	"catalog-service/internal/domain"
	"context"
)

func (s *MediaService) GetAllTranslations(ctx context.Context) ([]*domain.Translation, error) {
	return s.repo.GetAllTranslations(ctx)
}

func (s *MediaService) GetTranslationByID(ctx context.Context, id int) (*domain.Translation, error) {
	return s.repo.GetTranslationByID(ctx, id)
}

func (s *MediaService) CreateTranslation(ctx context.Context, input *domain.TranslationInput) (int, error) {
	return s.repo.CreateTranslation(ctx, input)
}

func (s *MediaService) UpdateTranslation(ctx context.Context, input *domain.TranslationInput) error {
	return s.repo.UpdateTranslation(ctx, input)
}

func (s *MediaService) DeleteTranslation(ctx context.Context, id int) error {
	return s.repo.DeleteTranslation(ctx, id)
}
