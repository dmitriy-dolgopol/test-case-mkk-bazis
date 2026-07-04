package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/jmoiron/sqlx"

	"taskmanager/internal/domain"
)

type TaskRepository struct {
	db *sqlx.DB
}

func NewTaskRepository(db *sqlx.DB) *TaskRepository {
	return &TaskRepository{db: db}
}

func (r *TaskRepository) Create(ctx context.Context, t *domain.Task) (int64, error) {
	const query = `
		INSERT INTO tasks (team_id, title, description, status, assignee_id, created_by)
		VALUES (?, ?, ?, ?, ?, ?)`

	res, err := r.db.ExecContext(ctx, query, t.TeamID, t.Title, t.Description, t.Status, t.AssigneeID, t.CreatedBy)
	if err != nil {
		return 0, fmt.Errorf("insert task: %w", err)
	}

	return res.LastInsertId()
}

func (r *TaskRepository) GetByID(ctx context.Context, id int64) (*domain.Task, error) {
	const query = `
		SELECT id, team_id, title, description, status, assignee_id, created_by, created_at, updated_at
		FROM tasks WHERE id = ?`

	var t domain.Task
	if err := r.db.GetContext(ctx, &t, query, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get task by id: %w", err)
	}

	return &t, nil
}

// Update обновляет изменяемые поля задачи.
func (r *TaskRepository) Update(ctx context.Context, t *domain.Task) error {
	const query = `
		UPDATE tasks SET title = ?, description = ?, status = ?, assignee_id = ?
		WHERE id = ?`

	res, err := r.db.ExecContext(ctx, query, t.Title, t.Description, t.Status, t.AssigneeID, t.ID)
	if err != nil {
		return fmt.Errorf("update task: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// TaskFilter описывает параметры фильтрации и пагинации списка задач.
type TaskFilter struct {
	TeamID     int64
	Status     string
	AssigneeID *int64
	Page       int
	PageSize   int
}

func (f TaskFilter) offset() int {
	return (f.Page - 1) * f.PageSize
}

// List возвращает задачи команды с фильтрами и пагинацией (LIMIT/OFFSET на уровне БД),
// а также общее количество записей, соответствующих фильтру.
func (r *TaskRepository) List(ctx context.Context, f TaskFilter) ([]domain.Task, int64, error) {
	var conditions []string
	var args []interface{}

	conditions = append(conditions, "team_id = ?")
	args = append(args, f.TeamID)

	if f.Status != "" {
		conditions = append(conditions, "status = ?")
		args = append(args, f.Status)
	}

	if f.AssigneeID != nil {
		conditions = append(conditions, "assignee_id = ?")
		args = append(args, *f.AssigneeID)
	}

	where := strings.Join(conditions, " AND ")

	countQuery := "SELECT COUNT(*) FROM tasks WHERE " + where
	var total int64
	if err := r.db.GetContext(ctx, &total, countQuery, args...); err != nil {
		return nil, 0, fmt.Errorf("count tasks: %w", err)
	}

	listQuery := fmt.Sprintf(`
		SELECT id, team_id, title, description, status, assignee_id, created_by, created_at, updated_at
		FROM tasks WHERE %s
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?`, where)

	listArgs := append(append([]interface{}{}, args...), f.PageSize, f.offset())

	tasks := make([]domain.Task, 0)
	if err := r.db.SelectContext(ctx, &tasks, listQuery, listArgs...); err != nil {
		return nil, 0, fmt.Errorf("list tasks: %w", err)
	}

	return tasks, total, nil
}

func (r *TaskRepository) AddHistory(ctx context.Context, h *domain.TaskHistory) error {
	const query = `
		INSERT INTO task_history (task_id, changed_by, field, old_value, new_value)
		VALUES (?, ?, ?, ?, ?)`

	if _, err := r.db.ExecContext(ctx, query, h.TaskID, h.ChangedBy, h.Field, h.OldValue, h.NewValue); err != nil {
		return fmt.Errorf("insert task history: %w", err)
	}

	return nil
}

func (r *TaskRepository) ListHistory(ctx context.Context, taskID int64) ([]domain.TaskHistory, error) {
	const query = `
		SELECT id, task_id, changed_by, field, old_value, new_value, created_at
		FROM task_history WHERE task_id = ?
		ORDER BY created_at DESC`

	history := make([]domain.TaskHistory, 0)
	if err := r.db.SelectContext(ctx, &history, query, taskID); err != nil {
		return nil, fmt.Errorf("list task history: %w", err)
	}

	return history, nil
}
