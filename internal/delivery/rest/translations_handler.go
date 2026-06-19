package rest

import (
	"catalog-service/internal/domain"
	"catalog-service/internal/lib/responseHTTP"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

func (h *MediaHandler) GetAllTranslations(w http.ResponseWriter, r *http.Request) {
	translations, err := h.service.GetAllTranslations(r.Context())
	if err != nil {
		slog.Debug("GetAllTranslations: Помилка отримання всіх озвучек:", "error", err.Error())
		responseHTTP.JSONError(w, "Помилка отримання озвучек", http.StatusInternalServerError)
		return
	}

	response := domain.TranslationsResponse{
		Data:  translations,
		Total: len(translations),
	}

	responseHTTP.JSONResp(w, response, http.StatusOK)
}

func (h *MediaHandler) GetTranslationByID(w http.ResponseWriter, r *http.Request) {
	tranID, _ := strconv.Atoi(chi.URLParam(r, "tranID"))

	translation, err := h.service.GetTranslationByID(r.Context(), tranID)
	if err != nil {
		slog.Debug("GetAllTranslations: Помилка отримання всіх озвучек:", "error", err.Error())
		responseHTTP.JSONError(w, "Помилка отримання озвучек", http.StatusInternalServerError)
		return
	}

	response := domain.TranslationResponse{
		Data: translation,
	}

	responseHTTP.JSONResp(w, response, http.StatusOK)
}

func (h *MediaHandler) CreateTranslation(w http.ResponseWriter, r *http.Request) {
	input := domain.TranslationInput{}

	err := responseHTTP.DecodeJSONBody(r, &input)
	if err != nil {
		slog.Debug("CreateTranslation: Помилка декодування запиту для створення озвучки:", "error", err.Error())
		responseHTTP.JSONError(w, "Помилка при створені озвучки", http.StatusInternalServerError)
		return
	}

	transId, err := h.service.CreateTranslation(r.Context(), &input)
	if err != nil {
		slog.Debug("CreateTranslation: Помилка створення озвучки:", "error", err.Error())
		responseHTTP.JSONError(w, "Помилка при створені озвучки", http.StatusInternalServerError)
		return
	}

	responseHTTP.JSONRespMessage(w, "Озвучка створена: "+strconv.Itoa(transId), http.StatusCreated)
}

func (h *MediaHandler) UpdateTranslation(w http.ResponseWriter, r *http.Request) {
	idParam, err := strconv.Atoi(chi.URLParam(r, "tranID"))
	if err != nil {
		slog.Debug("Неправильний формат ID озвучки:", "idParam", idParam, "error", err.Error())
		responseHTTP.JSONError(w, "Неправильний формат ID озвучки", http.StatusBadRequest)
		return
	}

	input := domain.TranslationInput{
		ID: idParam,
	}

	err = responseHTTP.DecodeJSONBody(r, &input)
	if err != nil {
		slog.Debug("UpdateTranslation: Помилка декодування запиту для оновлення озвучки:", "error", err.Error())
		responseHTTP.JSONError(w, "Помилка при оновленні озвучки", http.StatusInternalServerError)
		return
	}

	if idParam != input.ID {
		slog.Debug("UpdateTranslation: ID озвучки не співпадають:", "idParam", idParam, "formID", input.ID)
		responseHTTP.JSONError(w, "Невірний ID", http.StatusBadRequest)
		return
	}

	err = h.service.UpdateTranslation(r.Context(), &input)
	if err != nil {
		slog.Debug("UpdateTranslation: Помилка оновлення озвучки:", "error", err.Error())
		responseHTTP.JSONError(w, "Помилка при оновленні озвучки", http.StatusInternalServerError)
		return
	}

	responseHTTP.JSONRespMessage(w, "Озвучка оновлена", http.StatusCreated)
}

func (h *MediaHandler) DeleteTranslation(w http.ResponseWriter, r *http.Request) {
	tranID, _ := strconv.Atoi(chi.URLParam(r, "tranID"))

	err := h.service.DeleteTranslation(r.Context(), tranID)
	if err != nil {
		if errors.Is(err, domain.ErrTranslationNotFound) {
			slog.Debug("DeleteTranslation: Озвучка не знайдена для видалення:", "id", tranID, "error", err.Error())
			responseHTTP.JSONError(w, "Озвучка не знайдена", http.StatusNotFound)
			return
		}
		slog.Debug("DeleteTranslation: Помилка видалення медіа:", "id", tranID, "error", err.Error())
		responseHTTP.JSONError(w, "Помилка видалення озвучки", http.StatusBadRequest)
		return
	}

	responseHTTP.JSONRespMessage(w, "Озвучка видалена", http.StatusOK)
}
