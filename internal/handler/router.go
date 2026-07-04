package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/redis/go-redis/v9"

	appmiddleware "taskmanager/internal/middleware"
	"taskmanager/internal/service"
)

// Handlers объединяет все HTTP-хендлеры сервиса.
type Handlers struct {
	Auth      *AuthHandler
	Teams     *TeamHandler
	Tasks     *TaskHandler
	Comments  *CommentHandler
	Analytics *AnalyticsHandler
}

// NewRouter собирает chi-роутер со всеми маршрутами и middleware.
func NewRouter(h Handlers, tokens *service.TokenManager, redisClient *redis.Client, requestsPerMinute int) http.Handler {
	r := chi.NewRouter()

	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(chimiddleware.Logger)
	r.Use(appmiddleware.Recover)
	r.Use(appmiddleware.Metrics)
	r.Use(appmiddleware.RateLimit(redisClient, tokens, requestsPerMinute))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	r.Handle("/metrics", promhttp.Handler())

	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/register", h.Auth.Register)
		r.Post("/login", h.Auth.Login)

		r.Group(func(r chi.Router) {
			r.Use(appmiddleware.Auth(tokens))

			r.Route("/teams", func(r chi.Router) {
				r.Post("/", h.Teams.Create)
				r.Get("/", h.Teams.List)
				r.Post("/{id}/invite", h.Teams.Invite)
				r.Get("/stats", h.Analytics.Stats)
				r.Get("/top-creators", h.Analytics.TopCreators)
			})

			r.Route("/tasks", func(r chi.Router) {
				r.Post("/", h.Tasks.Create)
				r.Get("/", h.Tasks.List)
				r.Put("/{id}", h.Tasks.Update)
				r.Get("/{id}/history", h.Tasks.History)
				r.Post("/{id}/comments", h.Comments.Create)
				r.Get("/{id}/comments", h.Comments.List)
				r.Get("/integrity-issues", h.Analytics.IntegrityIssues)
			})
		})
	})

	return r
}
