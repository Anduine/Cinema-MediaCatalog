package rest

import (
	"catalog-service/internal/domain"
	"catalog-service/internal/lib/responseHTTP"
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func (h *MediaHandler) CreateSeason(w http.ResponseWriter, r *http.Request) {
	// mediaID := chi.URLParam(r, "id")
	var input domain.SeasonInput

	if err := responseHTTP.DecodeJSONBody(r, &input); err != nil {
		slog.Debug("CreateSeason: Помилка декодування запиту для оновлення сезону:", "error", err.Error())
		responseHTTP.JSONError(w, "Невірний формат даних", http.StatusBadRequest)
		return
	}

	slog.Debug("CreateSeason: Запит для створення сезону:", "SeasonInput", input)

	seasonID, err := h.service.CreateSeason(r.Context(), &input)
	if err != nil {
		slog.Debug("CreateSeason: Помилка створення сезону:", "error", err.Error())
		responseHTTP.JSONError(w, "Помилка створення сезону", http.StatusInternalServerError)
		return
	}

	responseHTTP.JSONRespMessage(w, "Сезон створено id: "+seasonID, http.StatusCreated)
}

func (h *MediaHandler) UpdateSeason(w http.ResponseWriter, r *http.Request) {
	// mediaID := chi.URLParam(r, "id")
	seasonID := chi.URLParam(r, "seasonID")
	var input domain.SeasonInput

	if err := responseHTTP.DecodeJSONBody(r, &input); err != nil {
		slog.Debug("CreateSeason: Помилка декодування запиту для оновлення сезону:", "error", err.Error())
		responseHTTP.JSONError(w, "Невірний формат даних", http.StatusBadRequest)
		return
	}

	slog.Debug("CreateSeason: Запит для оновлення сезону:", "SeasonInput", input)

	err := h.service.UpdateSeason(r.Context(), &input)
	if err != nil {
		if errors.Is(err, domain.ErrSeasonNotFound) {
			slog.Debug("CreateSeason: Сезон не знайдено для оновлення:", "seasonID", seasonID, "error", err.Error())
			responseHTTP.JSONError(w, "Сезон не знайдено", http.StatusNotFound)
			return
		}
		slog.Debug("CreateSeason: Помилка створення сезону:", "error", err.Error())
		responseHTTP.JSONError(w, "Помилка створення сезону", http.StatusInternalServerError)
		return
	}

	responseHTTP.JSONRespMessage(w, "Сезон оновленно id: "+seasonID, http.StatusCreated)
}

func (h *MediaHandler) DeleteSeason(w http.ResponseWriter, r *http.Request) {
	// mediaID := chi.URLParam(r, "id")
	seasonID := chi.URLParam(r, "seasonID")

	slog.Debug("Запит для видалення сезон:", "seasonID", seasonID)

	err := h.service.DeleteSeason(r.Context(), seasonID)
	if err != nil {
		if errors.Is(err, domain.ErrSeasonNotFound) {
			slog.Debug("Сезон не знайдено для видалення:", "seasonID", seasonID, "error", err.Error())
			responseHTTP.JSONError(w, "Сезон не знайдено", http.StatusNotFound)
			return
		}
		slog.Debug("Помилка видалення сезону:", "seasonID", seasonID, "error", err.Error())
		responseHTTP.JSONError(w, "Помилка видалення сезону", http.StatusBadRequest)
		return
	}

	responseHTTP.JSONRespMessage(w, "Сезон видалено", http.StatusOK)
}
