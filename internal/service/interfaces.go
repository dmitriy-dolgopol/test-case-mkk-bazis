package service

import (
	"context"
	"time"

	"taskmanager/internal/domain"
	"taskmanager/internal/repository"
)

// UserRepository — интерфейс доступа к пользователям (реализуется repository.UserRepository).
type UserRepository interface {
	Create(ctx context.Context, u *domain.User) (int64, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	GetByID(ctx context.Context, id int64) (*domain.User, error)
}

// TeamRepository — интерфейс доступа к командам и членству.
type TeamRepository interface {
	CreateWithOwner(ctx context.Context, name string, ownerID int64) (*domain.Team, error)
	GetByID(ctx context.Context, id int64) (*domain.Team, error)
	ListForUser(ctx context.Context, userID int64) ([]domain.Team, error)
	GetMembership(ctx context.Context, teamID, userID int64) (*domain.TeamMember, error)
	AddMember(ctx context.Context, teamID, userID int64, role domain.TeamRole) error
	IsMember(ctx context.Context, teamID, userID int64) (bool, error)
}

// TaskRepository — интерфейс доступа к задачам и истории изменений.
type TaskRepository interface {
	Create(ctx context.Context, t *domain.Task) (int64, error)
	GetByID(ctx context.Context, id int64) (*domain.Task, error)
	Update(ctx context.Context, t *domain.Task) error
	List(ctx context.Context, f repository.TaskFilter) ([]domain.Task, int64, error)
	AddHistory(ctx context.Context, h *domain.TaskHistory) error
	ListHistory(ctx context.Context, taskID int64) ([]domain.TaskHistory, error)
}

// CommentRepository — интерфейс доступа к комментариям задач.
type CommentRepository interface {
	Create(ctx context.Context, c *domain.TaskComment) (int64, error)
	ListByTask(ctx context.Context, taskID int64) ([]domain.TaskComment, error)
}

// AnalyticsRepository — интерфейс доступа к аналитическим запросам.
type AnalyticsRepository interface {
	TeamStats(ctx context.Context) ([]domain.TeamStats, error)
	TopCreators(ctx context.Context, referenceDate time.Time, teamID *int64) ([]domain.TopCreator, error)
	IntegrityIssues(ctx context.Context) ([]domain.IntegrityIssue, error)
}

// EmailSender — интерфейс мок-сервиса отправки приглашений (за circuit breaker).
type EmailSender interface {
	SendInvite(ctx context.Context, toEmail, teamName string) error
}

// TaskCache — интерфейс кеша списков задач в Redis.
type TaskCache interface {
	GetList(ctx context.Context, f repository.TaskFilter) ([]domain.Task, int64, bool)
	SetList(ctx context.Context, f repository.TaskFilter, tasks []domain.Task, total int64)
	InvalidateTeam(ctx context.Context, teamID int64)
}
