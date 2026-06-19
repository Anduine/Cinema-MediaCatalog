package rest

import (
	"catalog-service/internal/domain"
	"catalog-service/internal/lib/responseHTTP"
	"log/slog"
	"net/http"
)

func (h *MediaHandler) TranscoderWebhook(w http.ResponseWriter, r *http.Request) {
	resMsg := domain.TranscodeResultMessage{}
	responseHTTP.DecodeJSONBody(r, &resMsg)

	if resMsg.ErrorMessage != "" {
		slog.Debug("TranscoderWebhook: Помилка на сервері Transcoder:", "ErrorMessage", resMsg.ErrorMessage)
		return
	}

	slog.Debug("TranscoderWebhook: Результат від Transcoder:", "resMsg", resMsg)

	h.uploadService.HandleTranscoderResult(r.Context(), &resMsg)
}
