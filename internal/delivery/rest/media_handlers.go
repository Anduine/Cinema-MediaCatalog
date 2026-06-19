package rest

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"catalog-service/internal/domain"
	"catalog-service/internal/lib/responseHTTP"
	"catalog-service/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type MediaHandler struct {
	service       domain.IMediaService
	uploadService *service.UploadService
}

func NewMediaHandler(service domain.IMediaService, uploadService *service.UploadService) *MediaHandler {
	return &MediaHandler{
		service:       service,
		uploadService: uploadService,
	}
}

func (h *MediaHandler) GetMediaList(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 {
		page = 1
	}

	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit < 1 || limit > 100 {
		limit = 20
	}

	filter := domain.MediaFilter{
		CategorySlug: q.Get("category"),
		GenresSlug:   q.Get("genres"),
		Sort:         q.Get("sort"),
		Status:       q.Get("status"),
		SearchQuery:  q.Get("q"),
		Page:         page,
		Limit:        limit,
	}

	mediaList, totalItems, err := h.service.GetMediaList(r.Context(), filter)
	if err != nil {
		slog.Debug("GetMediaList: Помилка отримання каталогу медіа:", "error", err.Error())
		responseHTTP.JSONError(w, "Помилка отримання каталогу медіа", http.StatusInternalServerError)
		return
	}

	response := domain.MediaListResponse{
		Data:       mediaList,
		TotalItems: totalItems,
		TotalPages: totalItems / limit,
		Page:       page,
		Limit:      limit,
	}

	responseHTTP.JSONResp(w, response, http.StatusOK)
}

func (h *MediaHandler) GetMediaBySlug(w http.ResponseWriter, r *http.Request) {
	slugParam := chi.URLParam(r, "slug")

	if slugParam == "" {
		slog.Debug("GetMediaBySlug: Неправильний формат slug для медіа:", "slugParam", slugParam)
		responseHTTP.JSONError(w, "Неправильний формат slug для медіа", http.StatusBadRequest)
		return
	}

	media, err := h.service.GetMediaBySlug(r.Context(), slugParam)
	if err != nil {
		slog.Debug("GetMediaBySlug: Медіа не знайдено:", "slug", slugParam, "error", err.Error())
		responseHTTP.JSONError(w, "Медіа не знайдено", http.StatusNotFound)
		return
	}

	response := domain.MediaDetailsResponse{
		Data: media,
	}

	responseHTTP.JSONResp(w, response, http.StatusOK)
}

func (h *MediaHandler) GetMediaByID(w http.ResponseWriter, r *http.Request) {
	idParam := chi.URLParam(r, "id")

	mediaID, err := uuid.Parse(idParam)
	if err != nil {
		slog.Debug("GetMediaByID: Неправильний формат ID медіа:", "id", idParam, "error", err.Error())
		responseHTTP.JSONError(w, "Неправильний формат ID медіа", http.StatusBadRequest)
		return
	}

	media, err := h.service.GetMediaByID(r.Context(), mediaID)
	if err != nil {
		if errors.Is(err, domain.ErrMediaNotFound) {
			slog.Debug("GetMediaByID: Медіа не знайдено:", "id", idParam, "error", err.Error())
			responseHTTP.JSONError(w, "Медіа не знайдено", http.StatusNotFound)
			return
		}
		slog.Debug("GetMediaByID: Помилка отримання медіа за ID:", "id", idParam, "error", err.Error())
		responseHTTP.JSONError(w, "Помилка отримання медіа", http.StatusInternalServerError)
		return
	}

	response := domain.MediaDetailsResponse{
		Data: media,
	}

	responseHTTP.JSONResp(w, response, http.StatusOK)
}

func (h *MediaHandler) GetMediaTree(w http.ResponseWriter, r *http.Request) {
	idParam := chi.URLParam(r, "id")

	mediaID, err := uuid.Parse(idParam)
	if err != nil {
		slog.Debug("GetMediaTree: Неправильний формат ID медіа:", "id", idParam, "error", err.Error())
		responseHTTP.JSONError(w, "Неправильний формат ID медіа", http.StatusBadRequest)
		return
	}

	mediaTree, err := h.service.GetMediaTree(r.Context(), mediaID)
	if err != nil {
		if errors.Is(err, domain.ErrMediaNotFound) {
			slog.Debug("GetMediaTree: Медіа не знайдено:", "id", idParam, "error", err.Error())
			responseHTTP.JSONError(w, "Медіа не знайдено", http.StatusNotFound)
			return
		}
		slog.Debug("GetMediaTree: Помилка отримання дерева сезонів та серій медіа:", "id", idParam, "error", err.Error())
		responseHTTP.JSONError(w, "Помилка отримання медіа", http.StatusInternalServerError)
		return
	}

	response := domain.MediaTreeResponse{
		Data: mediaTree,
	}

	responseHTTP.JSONResp(w, response, http.StatusOK)
}

func (h *MediaHandler) CreateMedia(w http.ResponseWriter, r *http.Request) {
	var input domain.MediaInput

	err := responseHTTP.DecodeJSONBody(r, &input)
	if err != nil {
		slog.Debug("CreateMedia: Помилка декодування запиту для створення медіа:", "error", err.Error())
		responseHTTP.JSONError(w, "Невірний формат даних", http.StatusBadRequest)
		return
	}

	slog.Debug("CreateMedia: Запит для створення медіа:", "MediaInput", input)

	mediaID, err := h.service.CreateMedia(r.Context(), &input)
	if err != nil {
		slog.Debug("CreateMedia: Помилка створення медіа:", "error", err.Error())
		responseHTTP.JSONError(w, "Помилка створення медіа", http.StatusInternalServerError)
		return
	}

	responseHTTP.JSONRespMessage(w, "Медіа створено id: "+mediaID, http.StatusCreated)
}

func (h *MediaHandler) UpdateMedia(w http.ResponseWriter, r *http.Request) {
	idParam := chi.URLParam(r, "mediaID")

	mediaID, err := uuid.Parse(idParam)
	if err != nil {
		slog.Debug("UpdateMedia: Неправильний формат ID медіа:", "id", idParam, "error", err.Error())
		responseHTTP.JSONError(w, "Неправильний формат ID медіа", http.StatusBadRequest)
		return
	}

	input := domain.MediaInput{
		ID: mediaID,
	}

	err = responseHTTP.DecodeJSONBody(r, &input)
	if err != nil {
		slog.Debug("UpdateMedia: Помилка декодування запиту для оновлення медіа:", "error", err.Error())
		responseHTTP.JSONError(w, "Невірний формат даних", http.StatusBadRequest)
		return
	}

	slog.Debug("UpdateMedia: Запит для оновлення медіа:", "MediaInput", input)

	err = h.service.UpdateMedia(r.Context(), &input)
	if err != nil {
		if errors.Is(err, domain.ErrMediaNotFound) {
			slog.Debug("UpdateMedia: Медіа не знайдено для оновлення:", "id", input.ID, "error", err.Error())
			responseHTTP.JSONError(w, "Медіа не знайдено", http.StatusNotFound)
			return
		}
		slog.Debug("UpdateMedia: Помилка оновлення медіа:", "error", err.Error())
		responseHTTP.JSONError(w, "Помилка оновлення медіа", http.StatusInternalServerError)
		return
	}

	responseHTTP.JSONRespMessage(w, "Медіа оновлено", http.StatusOK)
}

func (h *MediaHandler) DeleteMedia(w http.ResponseWriter, r *http.Request) {
	idParam := chi.URLParam(r, "mediaID")

	mediaID, err := uuid.Parse(idParam)
	if err != nil {
		slog.Debug("DeleteMedia: Неправильний формат ID медіа для видалення:", "id", idParam, "error", err.Error())
		responseHTTP.JSONError(w, "Неправильний формат ID медіа", http.StatusBadRequest)
		return
	}

	slog.Debug("DeleteMedia: Запит для видалення медіа:", "mediaID", mediaID)

	err = h.service.DeleteMedia(r.Context(), mediaID)
	if err != nil {
		if errors.Is(err, domain.ErrMediaNotFound) {
			slog.Debug("DeleteMedia: Медіа не знайдено для видалення:", "id", mediaID, "error", err.Error())
			responseHTTP.JSONError(w, "Медіа не знайдено", http.StatusNotFound)
			return
		}
		slog.Debug("DeleteMedia: Помилка видалення медіа:", "id", mediaID, "error", err.Error())
		responseHTTP.JSONError(w, "Помилка видалення медіа", http.StatusBadRequest)
		return
	}

	responseHTTP.JSONRespMessage(w, "Медіа видалено", http.StatusOK)
}
