package rest

import (
	"catalog-service/internal/domain"
	"catalog-service/internal/lib/responseHTTP"
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func (h *MediaHandler) CreateEpisode(w http.ResponseWriter, r *http.Request) {
	// mediaID := chi.URLParam(r, "id")

	var input domain.EpisodeInput

	if err := responseHTTP.DecodeJSONBody(r, &input); err != nil {
		slog.Debug("Помилка декодування запиту для оновлення епізоду:", "error", err.Error())
		responseHTTP.JSONError(w, "Невірний формат даних", http.StatusBadRequest)
		return
	}

	slog.Debug("Запит для створення епізоду:", "SeasonInput", input)

	episodeID, err := h.service.CreateEpisode(r.Context(), &input)
	if err != nil {
		slog.Debug("Помилка створення епізоду:", "error", err.Error())
		responseHTTP.JSONError(w, "Помилка створення епізоду", http.StatusInternalServerError)
		return
	}

	responseHTTP.JSONRespMessage(w, "Епізод створено id: "+episodeID, http.StatusCreated)
}

func (h *MediaHandler) UpdateEpisode(w http.ResponseWriter, r *http.Request) {
	// mediaID := chi.URLParam(r, "id")
	// episodeID := chi.URLParam(r, "episodeID")

	var input domain.EpisodeInput

	if err := responseHTTP.DecodeJSONBody(r, &input); err != nil {
		slog.Debug("Помилка декодування запиту для оновлення епізоду:", "error", err.Error())
		responseHTTP.JSONError(w, "Невірний формат даних", http.StatusBadRequest)
		return
	}

	slog.Debug("Запит для оновлення епізоду:", "EpisodeInput", input)

	err := h.service.UpdateEpisode(r.Context(), &input)
	if err != nil {
		if errors.Is(err, domain.ErrEpisodeNotFound) {
			slog.Debug("Епізод не знайдено для оновлення:", "episodeID", input.ID, "error", err.Error())
			responseHTTP.JSONError(w, "Епізод не знайдено", http.StatusNotFound)
			return
		}
		slog.Debug("Помилка оновлення епізоду:", "error", err.Error())
		responseHTTP.JSONError(w, "Помилка оновлення епізоду", http.StatusInternalServerError)
		return
	}

	responseHTTP.JSONRespMessage(w, "Епізод оновленно", http.StatusCreated)
}

func (h *MediaHandler) DeleteEpisode(w http.ResponseWriter, r *http.Request) {
	// mediaID := chi.URLParam(r, "id")
	episodeID := chi.URLParam(r, "episodeID")

	slog.Debug("Запит для видалення епізоду:", "episodeID", episodeID)

	err := h.service.DeleteEpisode(r.Context(), episodeID)
	if err != nil {
		if errors.Is(err, domain.ErrEpisodeNotFound) {
			slog.Debug("Епізод не знайдено для видалення:", "episodeID", episodeID, "error", err.Error())
			responseHTTP.JSONError(w, "Епізод не знайдено", http.StatusNotFound)
			return
		}
		slog.Debug("Помилка видалення епізоду:", "seasonID", episodeID, "error", err.Error())
		responseHTTP.JSONError(w, "Помилка видалення епізоду", http.StatusBadRequest)
		return
	}

	responseHTTP.JSONRespMessage(w, "Епізод видалено", http.StatusOK)
}
