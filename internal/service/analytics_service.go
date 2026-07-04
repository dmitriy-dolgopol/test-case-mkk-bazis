package service

import (
	"context"
	"time"

	"taskmanager/internal/domain"
)

type AnalyticsService struct {
	analytics AnalyticsRepository
}

func NewAnalyticsService(analytics AnalyticsRepository) *AnalyticsService {
	return &AnalyticsService{analytics: analytics}
}

// TeamStats — запрос (а): название команды, количество участников, количество задач
// в статусе done за последние 7 дней.
func (s *AnalyticsService) TeamStats(ctx context.Context) ([]domain.TeamStats, error) {
	return s.analytics.TeamStats(ctx)
}

// TopCreators — запрос (б): топ-3 пользователя по количеству созданных задач в
// каждой команде за месяц. Если month пуст, используется текущий месяц.
// Формат month: "YYYY-MM".
func (s *AnalyticsService) TopCreators(ctx context.Context, month string, teamID *int64) ([]domain.TopCreator, error) {
	reference := time.Now().UTC()
	if month != "" {
		parsed, err := time.Parse("2006-01", month)
		if err != nil {
			return nil, ErrValidation
		}
		reference = parsed
	}

	return s.analytics.TopCreators(ctx, reference, teamID)
}

// IntegrityIssues — запрос (в): задачи, где assignee не является членом команды задачи.
func (s *AnalyticsService) IntegrityIssues(ctx context.Context) ([]domain.IntegrityIssue, error) {
	return s.analytics.IntegrityIssues(ctx)
}
