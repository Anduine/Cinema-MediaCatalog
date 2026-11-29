package server

import (
	"log/slog"
	"net/http"

	"catalog-service/internal/delivery/rest"
	"catalog-service/internal/lib/responseHTTP"
	"catalog-service/pkg/jwt"
	mw "catalog-service/pkg/middleware"

	"github.com/go-chi/chi/v5"
)

func NewRouter(h *rest.MediaHandler, jwtManager *jwt.Manager) *chi.Mux {
	r := chi.NewMux()

	r.Use(mw.LoggerMiddleware)

	r.Route("/api/v1/media", func(r chi.Router) {

		r.Group(func(public chi.Router) {
			public.Use(mw.OptionalAuthMiddleware(jwtManager))

			public.Get("/health", func(w http.ResponseWriter, r *http.Request) {
				responseHTTP.JSONRespMessage(w, "Healthy", http.StatusOK)
			})

			public.Get("/", h.GetMediaList)

			public.Route("/categories", func(catg chi.Router) {
				catg.Get("/", h.GetCategories)
				catg.Get("/{category}/genres", h.GetGenresByCategory)
			})

			public.Route("/genres", func(genre chi.Router) {
				genre.Get("/", h.GetGenres)
				genre.Get("/dictionary", h.GetAllGenresDictionary)
				genre.Get("/id/{id}", h.GetGenreByID)
			})

			// Отдельный эндпоинт для автокомплита в строке поиска: ?q=Интерстеллар
			// public.Get("/media/search", h.SearchMedia)

			public.Route("/slug/{slug}", func(media chi.Router) {
				media.Get("/", h.GetMediaBySlug)

				// Актеры и персонажи (кто кого играет)
				// media.Get("/characters", h.GetMediaCharacters)

				// Франшиза / Связанные картины (сиквелы, приквелы)
				// media.Get("/related", h.GetRelatedMedia)
			})

			public.Route("/id/{id}", func(mId chi.Router) {
				mId.Get("/", h.GetMediaByID)

				mId.Get("/tree", h.GetMediaTree)
			})
		})

		r.Route("/admin", func(admin chi.Router) {
			admin.Use(mw.AuthMiddleware(jwtManager))
			admin.Use(mw.AdminOnlyMiddleware)

			admin.Route("/media", func(m chi.Router) {
				m.Post("/", h.CreateMedia)

				m.Route("/{mediaID}", func(mId chi.Router) {
					mId.Put("/", h.UpdateMedia)
					mId.Delete("/", h.DeleteMedia)

					mId.Route("/seasons", func(s chi.Router) {
						s.Post("/", h.CreateSeason)
						s.Put("/{seasonID}", h.UpdateSeason)
						s.Delete("/{seasonID}", h.DeleteSeason)
					})

					mId.Route("/episodes", func(e chi.Router) {
						e.Post("/", h.CreateEpisode)
						e.Put("/{episodeID}", h.UpdateEpisode)
						e.Delete("/{episodeID}", h.DeleteEpisode)
					})
				})
			})

			admin.Route("/streams", func(s chi.Router) {
				// s.Get("/{id}", h.GetStreamByID)
				s.Put("/{id}", h.UpdateStream)
				s.Delete("/{id}", h.DeleteStream)
			})

			admin.Route("/video", func(v chi.Router) {
				v.Post("/upload-url", h.GetVideoUploadURL)
				v.Post("/upload-complete", h.CompleteVideoUpload)
				v.Post("/upload", h.UploadVideo)
			})

			admin.Route("/genres", func(ag chi.Router) {
				ag.Post("/", h.CreateGenre)
				ag.Put("/{genreID}", h.UpdateGenre)
				ag.Delete("/{genreID}", h.DeleteGenre)
			})

			admin.Route("/translations", func(at chi.Router) {
				at.Get("/", h.GetAllTranslations)
				at.Get("/{tranID}", h.GetTranslationByID)
				at.Post("/", h.CreateTranslation)
				at.Put("/{tranID}", h.UpdateTranslation)
				at.Delete("/{tranID}", h.DeleteTranslation)
			})

		})
	})

	r.Route("/internal", func(internal chi.Router) {
		internal.Post("/streams/status", h.TranscoderWebhook)
	})

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		responseHTTP.JSONRespMessage(w, "Healthy", http.StatusOK)
	})

	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		slog.Debug("Маршрут не знайдено:", "method", r.Method, "path", r.URL.Path)
		responseHTTP.JSONError(w, "Маршрут не знайдено", http.StatusNotFound)
	})

	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		slog.Debug("Заборонений метод:", "method", r.Method, "path", r.URL.Path)
		responseHTTP.JSONError(w, "Заборонений метод", http.StatusMethodNotAllowed)
	})

	return r
}
