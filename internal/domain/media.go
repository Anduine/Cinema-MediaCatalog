package domain

import (
	"time"

	"github.com/google/uuid"
)

const (
	MediaStatusAvailable  = "available"
	MediaStatusAnnounced  = "announced"
	MediaStatusProcessing = "processing"
	MediaStatusHidden     = "hidden"
	MediaStatusAll        = "*"
)

type MediaItem struct {
	ID           uuid.UUID `json:"id"`
	CategoryName string    `json:"categoryName"`
	Title        string    `json:"title"`
	Slug         string    `json:"slug"`
	ReleaseYear  int       `json:"releaseYear"`
	Rating       float32   `json:"rating"`
	Status       string    `json:"status"`
	PosterURL    string    `json:"posterURL"`
	GenresNames  []string  `json:"genresNames"`
}

type MediaDetail struct {
	ID             uuid.UUID  `json:"id"`
	Title          string     `json:"title"`
	Slug           string     `json:"slug"`
	ReleaseYear    int        `json:"releaseYear"`
	Rating         float32    `json:"rating"`
	Status         string     `json:"status"`
	PosterURL      string     `json:"posterURL"`
	Category       Category   `json:"category"`
	Genres         []Genre    `json:"genres"`
	CreatedAt      time.Time  `json:"createdAt"`
	UpdatedAt      time.Time  `json:"updatedAt"`
	AgeRestriction string     `json:"ageRestriction"`
	Countries      string     `json:"countries"`
	Description    string     `json:"description"`
	MediaTree      *MediaTree `json:"mediaTree"`
}

type MediaFilter struct {
	CategorySlug string
	GenresSlug   string
	SearchQuery  string
	Sort         string // "newest", "oldest", "rating"
	Status       string
	Page         int
	Limit        int
}

type MediaTree struct {
	MediaID               string        `json:"mediaId"`
	AvailableTranslations []Translation `json:"availableTranslations"`
	Seasons               []Season      `json:"seasons"`
}

type Category struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type Actor struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}
