package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"taskmanager/internal/domain"
	"taskmanager/internal/repository"
)

type TaskService struct {
	tasks TaskRepository
	teams TeamRepository
	cache TaskCache
}

func NewTaskService(tasks TaskRepository, teams TeamRepository, cache TaskCache) *TaskService {
	return &TaskService{tasks: tasks, teams: teams, cache: cache}
}

type CreateTaskInput struct {
	TeamID      int64
	Title       string
	Description string
	AssigneeID  *int64
	CreatedBy   int64
}

// CreateTask создаёт задачу. Разрешено только членам команды. Если указан
// assignee, он также должен быть членом команды (проверка целостности на
// этапе создания).
func (s *TaskService) CreateTask(ctx context.Context, in CreateTaskInput) (*domain.Task, error) {
	title := strings.TrimSpace(in.Title)
	if title == "" {
		return nil, fmt.Errorf("%w: заголовок задачи обязателен", ErrValidation)
	}

	isMember, err := s.teams.IsMember(ctx, in.TeamID, in.CreatedBy)
	if err != nil {
		return nil, fmt.Errorf("check membership: %w", err)
	}
	if !isMember {
		return nil, fmt.Errorf("%w: только члены команды могут создавать задачи", ErrForbidden)
	}

	if in.AssigneeID != nil {
		assigneeIsMember, err := s.teams.IsMember(ctx, in.TeamID, *in.AssigneeID)
		if err != nil {
			return nil, fmt.Errorf("check assignee membership: %w", err)
		}
		if !assigneeIsMember {
			return nil, fmt.Errorf("%w: назначаемый исполнитель должен быть членом команды", ErrValidation)
		}
	}

	task := &domain.Task{
		TeamID:      in.TeamID,
		Title:       title,
		Description: in.Description,
		Status:      domain.StatusTodo,
		AssigneeID:  in.AssigneeID,
		CreatedBy:   in.CreatedBy,
	}

	id, err := s.tasks.Create(ctx, task)
	if err != nil {
		return nil, fmt.Errorf("create task: %w", err)
	}
	task.ID = id

	created, err := s.tasks.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get created task: %w", err)
	}

	if s.cache != nil {
		s.cache.InvalidateTeam(ctx, in.TeamID)
	}

	return created, nil
}

// ListTasks возвращает страницу задач команды с фильтрами; кешируется в Redis на TTL,
// заданный конфигурацией. Разрешено только членам команды.
func (s *TaskService) ListTasks(ctx context.Context, f repository.TaskFilter, requesterID int64) ([]domain.Task, int64, error) {
	isMember, err := s.teams.IsMember(ctx, f.TeamID, requesterID)
	if err != nil {
		return nil, 0, fmt.Errorf("check membership: %w", err)
	}
	if !isMember {
		return nil, 0, fmt.Errorf("%w: только члены команды могут просматривать задачи", ErrForbidden)
	}

	if f.Page <= 0 {
		f.Page = 1
	}
	if f.PageSize <= 0 || f.PageSize > 100 {
		f.PageSize = 20
	}

	if s.cache != nil {
		if tasks, total, ok := s.cache.GetList(ctx, f); ok {
			return tasks, total, nil
		}
	}

	tasks, total, err := s.tasks.List(ctx, f)
	if err != nil {
		return nil, 0, fmt.Errorf("list tasks: %w", err)
	}

	if s.cache != nil {
		s.cache.SetList(ctx, f, tasks, total)
	}

	return tasks, total, nil
}

type UpdateTaskInput struct {
	TaskID        int64
	UpdaterID     int64
	Title         *string
	Description   *string
	Status        *domain.TaskStatus
	AssigneeID    *int64
	ClearAssignee bool
}

// UpdateTask обновляет задачу с проверкой прав: owner/admin команды может
// менять любую задачу, member — только созданную им или назначенную на него.
// Каждое изменённое поле фиксируется в task_history.
func (s *TaskService) UpdateTask(ctx context.Context, in UpdateTaskInput) (*domain.Task, error) {
	task, err := s.tasks.GetByID(ctx, in.TaskID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, fmt.Errorf("%w: задача не найдена", ErrNotFound)
		}
		return nil, fmt.Errorf("get task: %w", err)
	}

	membership, err := s.teams.GetMembership(ctx, task.TeamID, in.UpdaterID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, fmt.Errorf("%w: вы не состоите в команде этой задачи", ErrForbidden)
		}
		return nil, fmt.Errorf("get membership: %w", err)
	}

	isPrivileged := membership.Role == domain.RoleOwner || membership.Role == domain.RoleAdmin
	isOwnerOfTask := task.CreatedBy == in.UpdaterID || (task.AssigneeID != nil && *task.AssigneeID == in.UpdaterID)
	if !isPrivileged && !isOwnerOfTask {
		return nil, fmt.Errorf("%w: недостаточно прав для изменения задачи", ErrForbidden)
	}

	if in.AssigneeID != nil {
		assigneeIsMember, err := s.teams.IsMember(ctx, task.TeamID, *in.AssigneeID)
		if err != nil {
			return nil, fmt.Errorf("check assignee membership: %w", err)
		}
		if !assigneeIsMember {
			return nil, fmt.Errorf("%w: назначаемый исполнитель должен быть членом команды", ErrValidation)
		}
	}

	var history []domain.TaskHistory

	if in.Title != nil && *in.Title != task.Title {
		history = append(history, historyEntry(task.ID, in.UpdaterID, "title", task.Title, *in.Title))
		task.Title = *in.Title
	}
	if in.Description != nil && *in.Description != task.Description {
		history = append(history, historyEntry(task.ID, in.UpdaterID, "description", task.Description, *in.Description))
		task.Description = *in.Description
	}
	if in.Status != nil && *in.Status != task.Status {
		history = append(history, historyEntry(task.ID, in.UpdaterID, "status", string(task.Status), string(*in.Status)))
		task.Status = *in.Status
	}
	if in.ClearAssignee && task.AssigneeID != nil {
		history = append(history, historyEntry(task.ID, in.UpdaterID, "assignee_id", fmt.Sprintf("%d", *task.AssigneeID), ""))
		task.AssigneeID = nil
	} else if in.AssigneeID != nil && (task.AssigneeID == nil || *task.AssigneeID != *in.AssigneeID) {
		old := "none"
		if task.AssigneeID != nil {
			old = fmt.Sprintf("%d", *task.AssigneeID)
		}
		history = append(history, historyEntry(task.ID, in.UpdaterID, "assignee_id", old, fmt.Sprintf("%d", *in.AssigneeID)))
		task.AssigneeID = in.AssigneeID
	}

	if len(history) == 0 {
		return task, nil
	}

	if err := s.tasks.Update(ctx, task); err != nil {
		return nil, fmt.Errorf("update task: %w", err)
	}

	for i := range history {
		if err := s.tasks.AddHistory(ctx, &history[i]); err != nil {
			return nil, fmt.Errorf("add history: %w", err)
		}
	}

	if s.cache != nil {
		s.cache.InvalidateTeam(ctx, task.TeamID)
	}

	updated, err := s.tasks.GetByID(ctx, task.ID)
	if err != nil {
		return nil, fmt.Errorf("get updated task: %w", err)
	}

	return updated, nil
}

func historyEntry(taskID, changedBy int64, field, oldValue, newValue string) domain.TaskHistory {
	return domain.TaskHistory{
		TaskID:    taskID,
		ChangedBy: changedBy,
		Field:     field,
		OldValue:  &oldValue,
		NewValue:  &newValue,
	}
}

// GetHistory возвращает историю изменений задачи. Разрешено только членам команды задачи.
func (s *TaskService) GetHistory(ctx context.Context, taskID, requesterID int64) ([]domain.TaskHistory, error) {
	task, err := s.tasks.GetByID(ctx, taskID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, fmt.Errorf("%w: задача не найдена", ErrNotFound)
		}
		return nil, fmt.Errorf("get task: %w", err)
	}

	isMember, err := s.teams.IsMember(ctx, task.TeamID, requesterID)
	if err != nil {
		return nil, fmt.Errorf("check membership: %w", err)
	}
	if !isMember {
		return nil, fmt.Errorf("%w: только члены команды могут просматривать историю", ErrForbidden)
	}

	history, err := s.tasks.ListHistory(ctx, taskID)
	if err != nil {
		return nil, fmt.Errorf("list history: %w", err)
	}

	return history, nil
}
