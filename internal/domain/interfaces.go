package domain

import (
	"context"
	"net/http"
	"time"

	"github.com/google/uuid"
)

type IFileStorage interface {
	GeneratePresignedURL(ctx context.Context, bucketName string, objectName string, expiry time.Duration) (string, error)
	Upload(ctx context.Context, bucketName string, objectName string, fileData []byte, contentType string) (string, error)
	Delete(ctx context.Context, bucketName string, objectName string) error
	DeleteFolder(ctx context.Context, bucketName string, prefix string) error
}

type IMediaRepository interface {
	GetCategories(ctx context.Context) ([]*Category, error)

	GetAllGenres(ctx context.Context) ([]*Genre, error)
	GetAllGenresDictionary(ctx context.Context) ([]*GenreDict, error)
	GetGenresByCategory(ctx context.Context, categorySlug string) ([]*Genre, error)
	GetGenreByID(ctx context.Context, id int) (*Genre, error)

	CreateGenre(ctx context.Context, input *GenreInput) (int, error)
	UpdateGenre(ctx context.Context, input *GenreInput) error
	DeleteGenre(ctx context.Context, id int) error

	GetMediaList(ctx context.Context, filter MediaFilter) ([]*MediaItem, error)
	GetMediaCount(ctx context.Context, filter MediaFilter) (int, error)
	GetMediaBySlug(ctx context.Context, slug string) (*MediaDetail, error)
	GetMediaByID(ctx context.Context, id string) (*MediaDetail, error)
	GetMediaTree(ctx context.Context, id string) (*MediaTree, error)

	CreateMedia(ctx context.Context, input *MediaInput) (string, error)
	UpdateMedia(ctx context.Context, input *MediaInput) error
	DeleteMedia(ctx context.Context, id string) error

	CreateEpisode(ctx context.Context, input *EpisodeInput) (string, error)
	UpdateEpisode(ctx context.Context, input *EpisodeInput) error
	DeleteEpisode(ctx context.Context, id string) error

	CreateSeason(ctx context.Context, input *SeasonInput) (string, error)
	UpdateSeason(ctx context.Context, input *SeasonInput) error
	DeleteSeason(ctx context.Context, id string) error

	GetStreamByID(ctx context.Context, id string) (*Stream, error)
	CreateStream(ctx context.Context, input *Stream) (string, error)
	UpdateStreamStatus(ctx context.Context, streamID string, status string, playlistURL string) error
	UpdateStream(ctx context.Context, input *Stream) error
	DeleteStream(ctx context.Context, id string) error

	GetAllTranslations(ctx context.Context) ([]*Translation, error)
	GetTranslationByID(ctx context.Context, id int) (*Translation, error)
	CreateTranslation(ctx context.Context, input *TranslationInput) (int, error)
	UpdateTranslation(ctx context.Context, input *TranslationInput) error
	DeleteTranslation(ctx context.Context, id int) error
}

type IMediaService interface {
	GetCategories(ctx context.Context) ([]*Category, error)

	GetAllGenres(ctx context.Context) ([]*Genre, error)
	GetAllGenresDictionary(ctx context.Context) ([]*GenreDict, error)
	GetGenreByID(ctx context.Context, id int) (*Genre, error)
	GetGenresByCategory(ctx context.Context, category string) ([]*Genre, error)

	CreateGenre(ctx context.Context, input *GenreInput) (int, error)
	UpdateGenre(ctx context.Context, genre *GenreInput) error
	DeleteGenre(ctx context.Context, id int) error

	GetMediaList(ctx context.Context, filter MediaFilter) ([]*MediaItem, int, error)
	GetMediaBySlug(ctx context.Context, slug string) (*MediaDetail, error)
	GetMediaByID(ctx context.Context, id uuid.UUID) (*MediaDetail, error)
	GetMediaTree(ctx context.Context, id uuid.UUID) (*MediaTree, error)

	CreateMedia(ctx context.Context, input *MediaInput) (string, error)
	UpdateMedia(ctx context.Context, input *MediaInput) error
	DeleteMedia(ctx context.Context, id uuid.UUID) error

	CreateEpisode(ctx context.Context, input *EpisodeInput) (string, error)
	UpdateEpisode(ctx context.Context, input *EpisodeInput) error
	DeleteEpisode(ctx context.Context, id string) error

	CreateSeason(ctx context.Context, input *SeasonInput) (string, error)
	UpdateSeason(ctx context.Context, input *SeasonInput) error
	DeleteSeason(ctx context.Context, id string) error

	UpdateStream(ctx context.Context, input *Stream) error
	DeleteStream(ctx context.Context, id string) error

	GetAllTranslations(ctx context.Context) ([]*Translation, error)
	GetTranslationByID(ctx context.Context, id int) (*Translation, error)
	CreateTranslation(ctx context.Context, input *TranslationInput) (int, error)
	UpdateTranslation(ctx context.Context, input *TranslationInput) error
	DeleteTranslation(ctx context.Context, id int) error
}

type IMediaHandler interface {
	GetCategories(w http.ResponseWriter, r *http.Request)

	GetGenres(w http.ResponseWriter, r *http.Request)
	GetGenresByCategory(w http.ResponseWriter, r *http.Request)
	GetAllGenresDictionary(w http.ResponseWriter, r *http.Request)
	GetGenreByID(w http.ResponseWriter, r *http.Request)

	CreateGenre(w http.ResponseWriter, r *http.Request)
	UpdateGenre(w http.ResponseWriter, r *http.Request)
	DeleteGenre(w http.ResponseWriter, r *http.Request)

	GetMediaList(w http.ResponseWriter, r *http.Request)
	GetMediaBySlug(w http.ResponseWriter, r *http.Request)
	GetMediaByID(w http.ResponseWriter, r *http.Request)
	GetMediaTree(w http.ResponseWriter, r *http.Request)

	CreateMedia(w http.ResponseWriter, r *http.Request)
	UpdateMedia(w http.ResponseWriter, r *http.Request)
	DeleteMedia(w http.ResponseWriter, r *http.Request)

	CreateEpisode(w http.ResponseWriter, r *http.Request)
	UpdateEpisode(w http.ResponseWriter, r *http.Request)
	DeleteEpisode(w http.ResponseWriter, r *http.Request)

	CreateSeason(w http.ResponseWriter, r *http.Request)
	UpdateSeason(w http.ResponseWriter, r *http.Request)
	DeleteSeason(w http.ResponseWriter, r *http.Request)

	GetTranslations(w http.ResponseWriter, r *http.Request)
	CreateTranslation(w http.ResponseWriter, r *http.Request)
	UpdateTranslation(w http.ResponseWriter, r *http.Request)
	DeleteTranslation(w http.ResponseWriter, r *http.Request)

	// Вебхуки (Internal API)
	TranscoderWebhook(w http.ResponseWriter, r *http.Request)
}
