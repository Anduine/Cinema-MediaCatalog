package domain

const (
	StreamStatusAvailable  = "available"
	StreamStatusUploading  = "uploading"
	StreamStatusProcessing = "processing"
	StreamStatusHidden     = "hidden"
	StreamStatusError      = "error"
)

type Season struct {
	ID           string     `json:"id"` // uuid
	SeasonNumber int        `json:"seasonNumber"`
	Title        string     `json:"title"`
	Episodes     []*Episode `json:"episodes"`
}

type Episode struct {
	ID            string    `json:"id"` // uuid
	EpisodeNumber int       `json:"episodeNumber"`
	Title         string    `json:"title"`
	Duration      int       `json:"duration"`
	ThumbnailURL  string    `json:"thumbnailURL"`
	Streams       []*Stream `json:"streams"`
}

type Stream struct {
	ID                string `json:"id"` // uuid
	TranslationID     int    `json:"translationId"`
	TranslationName   string `json:"translationName"`
	EpisodeID         string `json:"episodeId"` // uuid
	MasterPlaylistURL string `json:"masterPlaylistURL"`
	Status            string `json:"status"`
}
