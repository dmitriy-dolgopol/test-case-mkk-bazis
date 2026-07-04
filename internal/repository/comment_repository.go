package repository

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"

	"taskmanager/internal/domain"
)

type CommentRepository struct {
	db *sqlx.DB
}

func NewCommentRepository(db *sqlx.DB) *CommentRepository {
	return &CommentRepository{db: db}
}

func (r *CommentRepository) Create(ctx context.Context, c *domain.TaskComment) (int64, error) {
	const query = `INSERT INTO task_comments (task_id, user_id, body) VALUES (?, ?, ?)`

	res, err := r.db.ExecContext(ctx, query, c.TaskID, c.UserID, c.Body)
	if err != nil {
		return 0, fmt.Errorf("insert comment: %w", err)
	}

	return res.LastInsertId()
}

func (r *CommentRepository) ListByTask(ctx context.Context, taskID int64) ([]domain.TaskComment, error) {
	const query = `
		SELECT id, task_id, user_id, body, created_at
		FROM task_comments WHERE task_id = ?
		ORDER BY created_at ASC`

	comments := make([]domain.TaskComment, 0)
	if err := r.db.SelectContext(ctx, &comments, query, taskID); err != nil {
		return nil, fmt.Errorf("list comments: %w", err)
	}

	return comments, nil
}
