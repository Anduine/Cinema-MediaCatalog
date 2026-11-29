package service

import (
	"context"
	"errors"

	"catalog-service/internal/domain"
	"catalog-service/pkg/middleware"

	"github.com/google/uuid"
)

type MediaService struct {
	repo         domain.IMediaRepository
	storage      domain.IFileStorage
	publicBucket string
}

func NewMediaService(repo domain.IMediaRepository, minioStorage domain.IFileStorage, publicBucket string) *MediaService {
	return &MediaService{
		repo:         repo,
		storage:      minioStorage,
		publicBucket: publicBucket,
	}
}

func (s *MediaService) GetMediaList(ctx context.Context, filter domain.MediaFilter) ([]*domain.MediaItem, int, error) {
	userRole := middleware.UserRoleFromContext(ctx)
	isAdmin := userRole == "admin"

	if !isAdmin {
		filter.Status = domain.MediaStatusAvailable
	}

	total, err := s.repo.GetMediaCount(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	if total == 0 {
		return []*domain.MediaItem{}, total, nil
	}

	mediaList, err := s.repo.GetMediaList(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	if mediaList == nil {
		mediaList = []*domain.MediaItem{}
		total = 0
	}

	return mediaList, total, nil
}

func (s *MediaService) GetMediaBySlug(ctx context.Context, slug string) (*domain.MediaDetail, error) {
	userRole := middleware.UserRoleFromContext(ctx)
	isAdmin := userRole == "admin"

	if slug == "" {
		return nil, errors.New("slug не може бути пустим")
	}

	media, err := s.repo.GetMediaBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}

	if media.Status == domain.MediaStatusHidden && !isAdmin {
		return nil, errors.New("media недоступне")
	}

	mediaTree, err := s.repo.GetMediaTree(ctx, media.ID.String())
	if err != nil {
		return nil, err
	}

	media.MediaTree = mediaTree

	return media, nil
}

func (s *MediaService) GetMediaByID(ctx context.Context, id uuid.UUID) (*domain.MediaDetail, error) {
	userRole := middleware.UserRoleFromContext(ctx)
	isAdmin := userRole == "admin"

	if id == uuid.Nil {
		return nil, errors.New("id не може бути пустим")
	}

	media, err := s.repo.GetMediaByID(ctx, id.String())
	if err != nil {
		return nil, err
	}

	if media.Status == domain.MediaStatusHidden && !isAdmin {
		return nil, errors.New("media недоступне")
	}

	mediaTree, err := s.repo.GetMediaTree(ctx, id.String())
	if err != nil {
		return nil, err
	}

	media.MediaTree = mediaTree

	return media, nil
}

func (s *MediaService) GetMediaTree(ctx context.Context, id uuid.UUID) (*domain.MediaTree, error) {
	if id == uuid.Nil {
		return nil, errors.New("id не може бути пустим")
	}

	return s.repo.GetMediaTree(ctx, id.String())
}

func (s *MediaService) CreateMedia(ctx context.Context, input *domain.MediaInput) (string, error) {
	if input.Title == "" {
		return "", errors.New("назва медіа не може бути пустою")
	}

	newMediaID, _ := uuid.NewV7()

	input.ID = newMediaID

	return s.repo.CreateMedia(ctx, input)
}

func (s *MediaService) UpdateMedia(ctx context.Context, input *domain.MediaInput) error {
	if input.Title == "" {
		return errors.New("назва медіа не може бути пустою")
	}
	return s.repo.UpdateMedia(ctx, input)
}

func (s *MediaService) DeleteMedia(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteMedia(ctx, id.String())
}
