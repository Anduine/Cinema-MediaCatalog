package domain

import "errors"

var (
	ErrCategoryNotFound    = errors.New("category not found in DB")
	ErrMediaNotFound       = errors.New("media not found in DB")
	ErrGenreNotFound       = errors.New("genre not found in DB")
	ErrSeasonNotFound      = errors.New("season not found in DB")
	ErrEpisodeNotFound     = errors.New("episode not found in DB")
	ErrTranslationNotFound = errors.New("translation not found in DB")
	ErrStreamNotFound      = errors.New("stream not found in DB")
)
