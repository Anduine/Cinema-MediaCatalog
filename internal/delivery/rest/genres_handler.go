package rest

import (
	"log/slog"
	"net/http"
	"strconv"

	"catalog-service/internal/domain"
	"catalog-service/internal/lib/responseHTTP"

	"github.com/go-chi/chi/v5"
)

func (h *MediaHandler) GetGenres(w http.ResponseWriter, r *http.Request) {
	genres, err := h.service.GetAllGenres(r.Context())
	if err != nil {
		slog.Debug("Помилка отримання жанрів:", "error", err.Error())
		responseHTTP.JSONError(w, "Помилка отримання жанрів", http.StatusInternalServerError)
		return
	}

	response := &domain.GenresResponse{
		Data:  genres,
		Total: len(genres),
	}

	responseHTTP.JSONResp(w, response, http.StatusOK)
}

func (h *MediaHandler) GetGenresByCategory(w http.ResponseWriter, r *http.Request) {
	categoryParam := chi.URLParam(r, "category")

	genres, err := h.service.GetGenresByCategory(r.Context(), categoryParam)
	if err != nil {
		slog.Debug("Помилка отримання жанрів для категорії:", "error", err.Error(), "categoryParam", categoryParam)
		responseHTTP.JSONError(w, "Помилка отримання жанрів", http.StatusInternalServerError)
		return
	}

	response := &domain.GenresResponse{
		Data:  genres,
		Total: len(genres),
	}

	responseHTTP.JSONResp(w, response, http.StatusOK)
}

func (h *MediaHandler) GetAllGenresDictionary(w http.ResponseWriter, r *http.Request) {
	genresDict, err := h.service.GetAllGenresDictionary(r.Context())
	if err != nil {
		slog.Debug("Помилка отримання словника жанрів:", "error", err.Error())
		responseHTTP.JSONError(w, "Помилка отримання словника жанрів", http.StatusInternalServerError)
		return
	}

	response := &domain.GenreDictResponse{
		Data: genresDict,
	}

	responseHTTP.JSONResp(w, response, http.StatusOK)
}

func (h *MediaHandler) GetGenreByID(w http.ResponseWriter, r *http.Request) {
	genreIDParam := chi.URLParam(r, "id")

	genreID, err := strconv.Atoi(genreIDParam)
	if err != nil {
		slog.Debug("Неправильний формат ID жанру:", "idParam", genreIDParam, "error", err.Error())
		responseHTTP.JSONError(w, "Неправильний формат ID жанру", http.StatusBadRequest)
		return
	}

	genre, err := h.service.GetGenreByID(r.Context(), genreID)
	if err != nil {
		slog.Debug("Помилка отримання жанру за ID:", "error", err.Error(), "genreID", genreID)
		responseHTTP.JSONError(w, "Помилка отримання жанру", http.StatusInternalServerError)
		return
	}

	response := &domain.GenreResponse{
		Data: genre,
	}

	responseHTTP.JSONResp(w, response, http.StatusOK)
}

func (h *MediaHandler) CreateGenre(w http.ResponseWriter, r *http.Request) {
	var input domain.GenreInput

	if err := responseHTTP.DecodeJSONBody(r, &input); err != nil {
		slog.Debug("Помилка декодування запиту для створення жанру:", "error", err.Error())
		responseHTTP.JSONError(w, "Невірний формат даних", http.StatusBadRequest)
		return
	}

	slog.Debug("Отримано запит на створення жанру:", "input", input)

	genreID, err := h.service.CreateGenre(r.Context(), &input)
	if err != nil {
		slog.Debug("Помилка створення жанру:", "error", err.Error())
		responseHTTP.JSONError(w, "Помилка створення жанру", http.StatusInternalServerError)
		return
	}

	responseHTTP.JSONRespMessage(w, "Жанр створено id: "+strconv.Itoa(genreID), http.StatusCreated)
}

func (h *MediaHandler) UpdateGenre(w http.ResponseWriter, r *http.Request) {
	genreIDParam := chi.URLParam(r, "genreID")

	genreID, err := strconv.Atoi(genreIDParam)
	if err != nil {
		slog.Debug("Неправильний формат ID жанру:", "idParam", genreIDParam, "error", err.Error())
		responseHTTP.JSONError(w, "Неправильний формат ID жанру", http.StatusBadRequest)
		return
	}

	input := domain.GenreInput{
		ID: genreID,
	}

	if err := responseHTTP.DecodeJSONBody(r, &input); err != nil {
		slog.Debug("Помилка декодування запиту для оновлення жанру:", "error", err.Error())
		responseHTTP.JSONError(w, "Невірний формат даних", http.StatusBadRequest)
		return
	}

	err = h.service.UpdateGenre(r.Context(), &input)
	if err != nil {
		if err == domain.ErrGenreNotFound {
			slog.Debug("Жанр не знайдено для оновлення:", "id", input.ID, "error", err.Error())
			responseHTTP.JSONError(w, "Жанр не знайдено", http.StatusNotFound)
			return
		}
		slog.Debug("Помилка оновлення жанру:", "error", err.Error())
		responseHTTP.JSONError(w, "Помилка оновлення жанру", http.StatusInternalServerError)
		return
	}

	responseHTTP.JSONRespMessage(w, "Жанр оновлено", http.StatusOK)
}

func (h *MediaHandler) DeleteGenre(w http.ResponseWriter, r *http.Request) {
	idParam := chi.URLParam(r, "genreID")

	genreID, err := strconv.Atoi(idParam)
	if err != nil {
		slog.Debug("Неправильний формат ID жанру для видалення:", "id", idParam, "error", err.Error())
		responseHTTP.JSONError(w, "Неправильний формат ID жанру", http.StatusBadRequest)
		return
	}

	err = h.service.DeleteGenre(r.Context(), genreID)
	if err != nil {
		if err == domain.ErrGenreNotFound {
			slog.Debug("Жанр не знайдено для видалення:", "id", idParam, "error", err.Error())
			responseHTTP.JSONError(w, "Жанр не знайдено", http.StatusNotFound)
			return
		}
		slog.Debug("Помилка видалення жанру:", "id", genreID, "error", err.Error())
		responseHTTP.JSONError(w, "Помилка видалення жанру", http.StatusInternalServerError)
		return
	}

	responseHTTP.JSONRespMessage(w, "Жанр видалено", http.StatusOK)
}
