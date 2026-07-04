// Package circuitbreaker оборачивает вызовы внешних сервисов (например, мок
// email-сервиса) в защитный circuit breaker на базе sony/gobreaker.
package circuitbreaker

import (
	"context"
	"fmt"
	"time"

	"github.com/sony/gobreaker"
)

// EmailSender — интерфейс внешнего сервиса, оборачиваемого circuit breaker'ом.
type EmailSender interface {
	SendInvite(ctx context.Context, toEmail, teamName string) error
}

// EmailBreaker оборачивает EmailSender, переходя в состояние "open" после
// серии ошибок и временно отклоняя запросы, не дожидаясь таймаута нижестоящего сервиса.
type EmailBreaker struct {
	inner   EmailSender
	breaker *gobreaker.CircuitBreaker
}

func NewEmailBreaker(inner EmailSender, maxFailures uint32, timeout time.Duration) *EmailBreaker {
	settings := gobreaker.Settings{
		Name:        "email-service",
		MaxRequests: 1,
		Interval:    0,
		Timeout:     timeout,
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			return counts.ConsecutiveFailures >= maxFailures
		},
	}

	return &EmailBreaker{
		inner:   inner,
		breaker: gobreaker.NewCircuitBreaker(settings),
	}
}

func (b *EmailBreaker) SendInvite(ctx context.Context, toEmail, teamName string) error {
	_, err := b.breaker.Execute(func() (interface{}, error) {
		return nil, b.inner.SendInvite(ctx, toEmail, teamName)
	})
	if err != nil {
		return fmt.Errorf("email breaker: %w", err)
	}

	return nil
}

// State возвращает текущее состояние circuit breaker (для мониторинга/отладки).
func (b *EmailBreaker) State() string {
	return b.breaker.State().String()
}
