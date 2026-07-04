package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"taskmanager/internal/domain"
	"taskmanager/internal/repository"
)

type CommentService struct {
	comments CommentRepository
	tasks    TaskRepository
	teams    TeamRepository
}

func NewCommentService(comments CommentRepository, tasks TaskRepository, teams TeamRepository) *CommentService {
	return &CommentService{comments: comments, tasks: tasks, teams: teams}
}

// AddComment добавляет комментарий к задаче. Разрешено только членам команды задачи.
func (s *CommentService) AddComment(ctx context.Context, taskID, userID int64, body string) (*domain.TaskComment, error) {
	body = strings.TrimSpace(body)
	if body == "" {
		return nil, fmt.Errorf("%w: комментарий не может быть пустым", ErrValidation)
	}

	task, err := s.tasks.GetByID(ctx, taskID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, fmt.Errorf("%w: задача не найдена", ErrNotFound)
		}
		return nil, fmt.Errorf("get task: %w", err)
	}

	isMember, err := s.teams.IsMember(ctx, task.TeamID, userID)
	if err != nil {
		return nil, fmt.Errorf("check membership: %w", err)
	}
	if !isMember {
		return nil, fmt.Errorf("%w: только члены команды могут комментировать задачи", ErrForbidden)
	}

	comment := &domain.TaskComment{TaskID: taskID, UserID: userID, Body: body}

	id, err := s.comments.Create(ctx, comment)
	if err != nil {
		return nil, fmt.Errorf("create comment: %w", err)
	}
	comment.ID = id
	comment.CreatedAt = time.Now().UTC()

	return comment, nil
}

// ListComments возвращает комментарии задачи. Разрешено только членам команды задачи.
func (s *CommentService) ListComments(ctx context.Context, taskID, userID int64) ([]domain.TaskComment, error) {
	task, err := s.tasks.GetByID(ctx, taskID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, fmt.Errorf("%w: задача не найдена", ErrNotFound)
		}
		return nil, fmt.Errorf("get task: %w", err)
	}

	isMember, err := s.teams.IsMember(ctx, task.TeamID, userID)
	if err != nil {
		return nil, fmt.Errorf("check membership: %w", err)
	}
	if !isMember {
		return nil, fmt.Errorf("%w: только члены команды могут просматривать комментарии", ErrForbidden)
	}

	comments, err := s.comments.ListByTask(ctx, taskID)
	if err != nil {
		return nil, fmt.Errorf("list comments: %w", err)
	}

	return comments, nil
}
