package middleware

import (
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"taskmanager/internal/metrics"
)

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

// Metrics собирает Prometheus-метрики: количество запросов, ошибок и время ответа.
func Metrics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(rec, r)

		routePattern := chi.RouteContext(r.Context()).RoutePattern()
		if routePattern == "" {
			routePattern = r.URL.Path
		}

		status := strconv.Itoa(rec.status)
		metrics.RequestsTotal.WithLabelValues(r.Method, routePattern, status).Inc()
		metrics.RequestDuration.WithLabelValues(r.Method, routePattern).Observe(time.Since(start).Seconds())
		if rec.status >= 400 {
			metrics.ErrorsTotal.WithLabelValues(r.Method, routePattern, status).Inc()
		}
	})
}
