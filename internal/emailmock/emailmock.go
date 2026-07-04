// Package emailmock имитирует внешний email-сервис для отправки приглашений
// в команду. Случайно эмулирует задержки и ошибки, чтобы продемонстрировать
// работу circuit breaker при вызове внешнего сервиса.
package emailmock

import (
	"context"
	"fmt"
	"math/rand"
	"time"
)

type Client struct {
	// FailureRate — доля запросов (0..1), которые завершаются ошибкой "сервис недоступен".
	FailureRate float64
	// Latency — искусственная задержка ответа, имитирующая сетевой вызов.
	Latency time.Duration
}

func NewClient() *Client {
	return &Client{FailureRate: 0.3, Latency: 50 * time.Millisecond}
}

// SendInvite имитирует отправку email-приглашения пользователю toEmail в команду teamName.
func (c *Client) SendInvite(ctx context.Context, toEmail, teamName string) error {
	select {
	case <-time.After(c.Latency):
	case <-ctx.Done():
		return ctx.Err()
	}

	if rand.Float64() < c.FailureRate {
		return fmt.Errorf("email service: не удалось отправить письмо на %s", toEmail)
	}

	return nil
}
