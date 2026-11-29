package domain

const (
	// EventsExchange — общий topic-exchange для всех событий платформы.
	EventsExchange = "events_topic"
	// VideoUploadedRoutingKey — событие о загруженном исходнике, его слушает transcoder.
	VideoUploadedRoutingKey = "media.event.video_uploaded"
)

type VideoUploadedEvent struct {
	StreamID      string `json:"stream_id"` // uuid
	MediaID       string `json:"media_id"`
	TranslationID int    `json:"translation_id"`
	SeasonNumber  int    `json:"season_number"`
	EpisodeNumber int    `json:"episode_number"`
	Bucket        string `json:"bucket"` // "raw-movies"
	ObjectKey     string `json:"object_key"`
}
