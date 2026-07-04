package middleware

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"

	"taskmanager/internal/service"
	"taskmanager/pkg/httpresponse"
)

// RateLimit ограничивает количество запросов до limitPerMinute на пользователя
// (по user_id из JWT, если он есть) либо по IP-адресу для анонимных запросов.
// Реализовано через Redis fixed-window счётчик (INCR + EXPIRE).
func RateLimit(client *redis.Client, tokens *service.TokenManager, limitPerMinute int) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if client == nil || limitPerMinute <= 0 {
				next.ServeHTTP(w, r)
				return
			}

			identity := identify(r, tokens)
			window := time.Now().UTC().Format("200601021504")
			key := fmt.Sprintf("ratelimit:%s:%s", identity, window)

			ctx := context.Background()
			count, err := client.Incr(ctx, key).Result()
			if err != nil {
				// Redis недоступен — не блокируем трафик, деградируем без лимита.
				next.ServeHTTP(w, r)
				return
			}
			if count == 1 {
				client.Expire(ctx, key, time.Minute)
			}

			w.Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", limitPerMinute))
			remaining := limitPerMinute - int(count)
			if remaining < 0 {
				remaining = 0
			}
			w.Header().Set("X-RateLimit-Remaining", fmt.Sprintf("%d", remaining))

			if int(count) > limitPerMinute {
				httpresponse.Error(w, http.StatusTooManyRequests, "превышен лимит запросов, попробуйте позже")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func identify(r *http.Request, tokens *service.TokenManager) string {
	if tokens != nil {
		header := r.Header.Get("Authorization")
		parts := strings.SplitN(header, " ", 2)
		if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
			if claims, err := tokens.Parse(parts[1]); err == nil {
				return fmt.Sprintf("user:%d", claims.UserID)
			}
		}
	}

	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}

	return fmt.Sprintf("ip:%s", host)
}
