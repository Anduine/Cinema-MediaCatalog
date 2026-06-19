package service

import (
	"catalog-service/internal/domain"
	"context"
	"errors"
)

func (s *MediaService) GetAllGenres(ctx context.Context) ([]*domain.Genre, error) {
	return s.repo.GetAllGenres(ctx)
}

func (s *MediaService) GetAllGenresDictionary(ctx context.Context) ([]*domain.GenreDict, error) {
	return s.repo.GetAllGenresDictionary(ctx)
}

func (s *MediaService) GetGenreByID(ctx context.Context, id int) (*domain.Genre, error) {
	return s.repo.GetGenreByID(ctx, id)
}

func (s *MediaService) GetGenresByCategory(ctx context.Context, category string) ([]*domain.Genre, error) {
	return s.repo.GetGenresByCategory(ctx, category)
}

func (s *MediaService) CreateGenre(ctx context.Context, input *domain.GenreInput) (int, error) {
	if input.Name == "" {
		return 0, errors.New("назва жанру не може бути пустою")
	}

	return s.repo.CreateGenre(ctx, input)
}

func (s *MediaService) UpdateGenre(ctx context.Context, genre *domain.GenreInput) error {
	if genre.Name == "" {
		return errors.New("назва жанру не може бути пустою")
	}
	return s.repo.UpdateGenre(ctx, genre)
}

func (s *MediaService) DeleteGenre(ctx context.Context, id int) error {
	return s.repo.DeleteGenre(ctx, id)
}
