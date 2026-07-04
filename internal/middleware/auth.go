// Package middleware содержит HTTP middleware: аутентификацию, rate limiting,
// сбор метрик и восстановление после паники.
package middleware

import (
	"context"
	"net/http"
	"strings"

	"taskmanager/internal/service"
	"taskmanager/pkg/httpresponse"
)

type contextKey string

const userIDContextKey contextKey = "user_id"
const userEmailContextKey contextKey = "user_email"

// Auth проверяет JWT из заголовка Authorization: Bearer <token> и кладёт
// идентификатор пользователя в контекст запроса.
func Auth(tokens *service.TokenManager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if header == "" {
				httpresponse.Error(w, http.StatusUnauthorized, "отсутствует заголовок Authorization")
				return
			}

			parts := strings.SplitN(header, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
				httpresponse.Error(w, http.StatusUnauthorized, "некорректный формат заголовка Authorization")
				return
			}

			claims, err := tokens.Parse(parts[1])
			if err != nil {
				httpresponse.Error(w, http.StatusUnauthorized, "невалидный или истёкший токен")
				return
			}

			ctx := context.WithValue(r.Context(), userIDContextKey, claims.UserID)
			ctx = context.WithValue(ctx, userEmailContextKey, claims.Email)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// UserIDFromContext извлекает идентификатор аутентифицированного пользователя.
func UserIDFromContext(ctx context.Context) (int64, bool) {
	id, ok := ctx.Value(userIDContextKey).(int64)
	return id, ok
}
