package rest

import (
	"catalog-service/internal/domain"
	"catalog-service/internal/lib/responseHTTP"
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func (h *MediaHandler) UpdateStream(w http.ResponseWriter, r *http.Request) {
	// id := chi.URLParam(r, "id")

}

func (h *MediaHandler) DeleteStream(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	err := h.service.DeleteStream(r.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrStreamNotFound) {
			slog.Debug("DeleteStream: Відео потік не знайдено для видалення:", "id", id, "error", err.Error())
			responseHTTP.JSONError(w, "Відео потік не знайдено", http.StatusNotFound)
			return
		}

		slog.Debug("DeleteStream: Помилка видалення потоку:", "streamID", id, "error", err.Error())
		responseHTTP.JSONError(w, "Помилка видалення потоку", http.StatusInternalServerError)
		return
	}

	responseHTTP.JSONRespMessage(w, "Відео потік видалено", http.StatusOK)
}
