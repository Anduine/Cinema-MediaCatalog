package rest

import (
	"log/slog"
	"net/http"

	"catalog-service/internal/domain"
	"catalog-service/internal/lib/responseHTTP"
)

func (h *MediaHandler) GetCategories(w http.ResponseWriter, r *http.Request) {
	categories, err := h.service.GetCategories(r.Context())
	if err != nil {
		slog.Debug("Помилка отримання категорій:", "error", err.Error())
		responseHTTP.JSONError(w, "Помилка отримання категорій", http.StatusInternalServerError)
		return
	}

	response := &domain.CategoriesResponse{
		Data:  categories,
		Total: len(categories),
	}

	responseHTTP.JSONResp(w, response, http.StatusOK)
}
