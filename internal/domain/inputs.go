package domain

import "github.com/google/uuid"

type MediaInput struct {
	ID             uuid.UUID `json:"id"`
	Title          string    `json:"title"`
	Slug           string    `json:"slug"`
	Description    string    `json:"description"`
	ReleaseYear    int       `json:"releaseYear"`
	Rating         float64   `json:"rating"`
	Status         string    `json:"status"`
	PosterURL      string    `json:"posterURL"`
	Countries      string    `json:"countries"`
	AgeRestriction string    `json:"ageRestriction"`
	CategoryID     int       `json:"categoryId"`
	GenreIDs       []int     `json:"genreIds"`
	// TODO: ActorIDs []int `json:"actorIds"`
}

type GenreInput struct {
	ID            int    `json:"id"`
	Name          string `json:"name"`
	Slug          string `json:"slug"`
	CategoriesIDs []int  `json:"categoriesIds"`
}

type TranslationInput struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Language string `json:"language"`
	Type     string `json:"type"` // "voiceover", "subtitles"
}

type SeasonInput struct {
	ID           string `json:"id"`
	MediaID      string `json:"mediaId"`
	SeasonNumber int    `json:"seasonNumber"`
	Title        string `json:"title,omitempty"`
}

type EpisodeInput struct {
	ID            string `json:"id"`
	SeasonID      string `json:"seasonId"`
	EpisodeNumber int    `json:"episodeNumber"`
	Title         string `json:"title,omitempty"`
	Duration      int    `json:"duration"`
	ThumbnailURL  string `json:"thumbnailURL,omitempty"`
}

type UploadVideoInput struct {
	MediaID       string `json:"mediaId"`
	TranslationID int    `json:"translationId"`
	SeasonID      string `json:"seasonId"`  // uuid
	EpisodeID     string `json:"episodeId"` // uuid
	SeasonNumber  int    `json:"seasonNumber"`
	EpisodeNumber int    `json:"episodeNumber"`
	StreamID      string `json:"streamId"` // uuid
	Filename      string `json:"filename"`
}

type UploadCompleteInput struct {
	MediaID       string `json:"mediaId"`
	TranslationID int    `json:"translationId"`
	StreamID      string `json:"streamId"`
	SeasonNumber  int    `json:"seasonNumber"`
	EpisodeNumber int    `json:"episodeNumber"`
	ObjectName    string `json:"objectName"`
}
