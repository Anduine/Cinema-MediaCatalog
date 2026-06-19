package rest

import (
	"log/slog"
	"net/http"

	"catalog-service/internal/domain"
	"catalog-service/internal/lib/responseHTTP"
)

func (h *MediaHandler) GetVideoUploadURL(w http.ResponseWriter, r *http.Request) {
	var input domain.UploadVideoInput
	err := responseHTTP.DecodeJSONBody(r, &input)
	if err != nil {
		slog.Debug("GetVideoUploadURL: Помилка декодування запиту для завантаження відео:", "error", err.Error())
		responseHTTP.JSONError(w, "Невірний формат даних", http.StatusBadRequest)
		return
	}

	slog.Debug("GetVideoUploadURL: Запит для завантаження відео:", "input", input)

	if input.MediaID == "" || input.TranslationID == 0 || input.SeasonID == "" || input.EpisodeID == "" {
		slog.Debug("GetVideoUploadURL: Відсутні обов'язкові параметри:", "mediaID", input.MediaID,
			"translationID", input.TranslationID, "seasonID", input.SeasonID, "episodeID", input.EpisodeID)
		responseHTTP.JSONError(w, "Відсутні обов'язкові параметри", http.StatusBadRequest)
		return
	}

	uploadURL, objectName, streamID, err := h.uploadService.PrepareVideoUpload(r.Context(), input)
	if err != nil {
		slog.Error("GetVideoUploadURL: Помилка при підготовці завантаження відео:", "error", err.Error())
		responseHTTP.JSONError(w, "Помилка при підготовці завантаження відео", http.StatusInternalServerError)
		return
	}

	resp := domain.UploadVideoURLResponse{
		URL:        uploadURL,
		ObjectName: objectName,
		StreamID:   streamID,
	}

	slog.Debug("GetVideoUploadURL: Запит для завантаження відео успішно оброблений", "uploadURL", uploadURL, "objectName", objectName, "streamID", streamID)

	responseHTTP.JSONResp(w, resp, http.StatusOK)
}

func (h *MediaHandler) CompleteVideoUpload(w http.ResponseWriter, r *http.Request) {
	var input domain.UploadCompleteInput
	err := responseHTTP.DecodeJSONBody(r, &input)
	if err != nil {
		slog.Debug("CompleteVideoUpload: Помилка декодування JSON:", "error", err.Error())
		responseHTTP.JSONError(w, "Невірний формат даних", http.StatusBadRequest)
		return
	}

	if input.MediaID == "" || input.TranslationID == 0 || input.ObjectName == "" {
		slog.Debug("CompleteVideoUpload: Відсутні обов'язкові параметри:", "mediaID", input.MediaID, "translationID", input.TranslationID, "ObjectName", input.ObjectName)
		responseHTTP.JSONError(w, "Відсутні обов'язкові параметри", http.StatusBadRequest)
		return
	}

	err = h.uploadService.CompleteVideoUpload(r.Context(), &input)
	if err != nil {
		slog.Error("CompleteVideoUpload: Помилка при завершенні завантаження:", "error", err.Error())
		responseHTTP.JSONError(w, "Внутрішня помилка сервера", http.StatusInternalServerError)
		return
	}

	responseHTTP.JSONRespMessage(w, "Відео успішно відправлено на обробку", http.StatusOK)
}

func (h *MediaHandler) UploadVideo(w http.ResponseWriter, r *http.Request) {
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		slog.Debug("Помилка при парсингу multipart форми:", "error", err.Error())
		responseHTTP.JSONError(w, "Формат файлу занадто великий", http.StatusBadRequest)
		return
	}

	mediaIDStr := r.FormValue("media_id")
	translationIDStr := r.FormValue("translation_id")
	seasonNumberStr := r.FormValue("season_number")
	episodeNumberStr := r.FormValue("episode_number")

	if mediaIDStr == "" || translationIDStr == "" {
		slog.Debug("У UploadVideo відсутні обов'язкові параметри:", "mediaIDStr", mediaIDStr, "translationIDStr",
			translationIDStr, "seasonNumberStr", seasonNumberStr, "episodeNumberStr", episodeNumberStr)
		responseHTTP.JSONError(w, "Відсутні обов'язкові параметри (media_id, translation_id)", http.StatusBadRequest)
		return
	}

	// mediaID, _ := uuid.Parse(mediaIDStr)
	// translationID, _ := strconv.Atoi(translationIDStr)
	// seasonNumber, _ := strconv.Atoi(seasonNumberStr)
	// episodeNumber, _ := strconv.Atoi(episodeNumberStr)

	// meta := domain.UploadMetadata{
	// 	MediaID:       mediaID,
	// 	TranslationID: translationID,
	// 	SeasonNumber:  seasonNumber,
	// 	EpisodeNumber: episodeNumber,
	// }

	file, fileHeader, err := r.FormFile("video_file")
	if err != nil {
		slog.Debug("Помилка при отриманні файлу з форми:", "error", err.Error())
		responseHTTP.JSONRespMessage(w, "Помилка при отриманні файлу з форми", http.StatusBadRequest)
		return
	}
	defer file.Close()

	ct := fileHeader.Header.Get("Content-Type")
	slog.Debug("Отриманий файл:", "filename", fileHeader.Filename, "Content-Type", ct, "size", fileHeader.Size)

	// file реализует io.Reader, поэтому MinIO будет читать его частями и сразу слать в S3
	// err = h.uploadService.ProcessVideoUpload(r.Context(), meta, fileHeader, file)
	// if err != nil {
	// 	slog.Debug("Помилка при завантаженні файлу:", "error", err.Error())
	// 	responseHTTP.JSONRespMessage(w, "Помилка при завантаженні файлу", http.StatusInternalServerError)
	// 	return
	// }

	responseHTTP.JSONRespMessage(w, "Завантаження файлу успішне", http.StatusOK)
}
