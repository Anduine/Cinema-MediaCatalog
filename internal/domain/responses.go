package domain

type MediaDetailsResponse struct {
	Data *MediaDetail `json:"data"`
}

type MediaListResponse struct {
	Data []*MediaItem `json:"data"`

	TotalItems int `json:"totalItems"`
	TotalPages int `json:"totalPages"`
	Page       int `json:"page"`
	Limit      int `json:"limit"`
}

type CategoriesResponse struct {
	Data  []*Category `json:"data"`
	Total int         `json:"total"`
}

type GenreResponse struct {
	Data *Genre `json:"data"`
}

type GenresResponse struct {
	Data  []*Genre `json:"data"`
	Total int      `json:"total"`
}

type GenreDictResponse struct {
	Data []*GenreDict `json:"data"`
}

type MediaTreeResponse struct {
	Data *MediaTree `json:"data"`
}

type TranslationsResponse struct {
	Data  []*Translation `json:"data"`
	Total int            `json:"total"`
}

type TranslationResponse struct {
	Data *Translation `json:"data"`
}

type UploadVideoURLResponse struct {
	URL        string `json:"uploadURL"`
	ObjectName string `json:"objectName"`
	StreamID   string `json:"streamId"`
}

type TranscodeResultMessage struct {
	StreamID          string `json:"stream_id"`
	Status            string `json:"status"`              // "available", "error"
	MasterPlaylistURL string `json:"master_playlist_url"` // master.m3u8 в S3
	ErrorMessage      string `json:"error_message,omitempty"`
}
