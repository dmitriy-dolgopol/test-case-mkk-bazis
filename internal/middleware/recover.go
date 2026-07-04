package middleware

import (
	"log"
	"net/http"

	"taskmanager/pkg/httpresponse"
)

// Recover перехватывает панику в хендлерах, чтобы одна упавшая горутина не
// приводила к падению всего сервера.
func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("panic recovered: %v", err)
				httpresponse.Error(w, http.StatusInternalServerError, "внутренняя ошибка сервера")
			}
		}()

		next.ServeHTTP(w, r)
	})
}
