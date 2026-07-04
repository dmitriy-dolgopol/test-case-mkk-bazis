// Package repository: AnalyticsRepository содержит три обязательных по ТЗ
// сложных SQL-запроса (JOIN 3+ таблиц с агрегацией, оконная функция, проверка
// целостности связанных таблиц).
package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"

	"taskmanager/internal/domain"
)

type AnalyticsRepository struct {
	db *sqlx.DB
}

func NewAnalyticsRepository(db *sqlx.DB) *AnalyticsRepository {
	return &AnalyticsRepository{db: db}
}

// TeamStats — запрос (а): для каждой команды название, количество участников
// и количество задач в статусе done за последние 7 дней. JOIN трёх таблиц
// (teams, team_members, tasks) + агрегация.
func (r *AnalyticsRepository) TeamStats(ctx context.Context) ([]domain.TeamStats, error) {
	const query = `
		SELECT
			t.id AS team_id,
			t.name AS team_name,
			COUNT(DISTINCT tm.user_id) AS members_count,
			COUNT(DISTINCT CASE
				WHEN tk.status = 'done' AND tk.updated_at >= NOW() - INTERVAL 7 DAY
				THEN tk.id
			END) AS done_last_7d
		FROM teams t
		LEFT JOIN team_members tm ON tm.team_id = t.id
		LEFT JOIN tasks tk ON tk.team_id = t.id
		GROUP BY t.id, t.name
		ORDER BY t.id`

	stats := make([]domain.TeamStats, 0)
	if err := r.db.SelectContext(ctx, &stats, query); err != nil {
		return nil, fmt.Errorf("team stats query: %w", err)
	}

	return stats, nil
}

// TopCreators — запрос (б): топ-3 пользователя по количеству созданных задач
// в каждой команде за месяц referenceDate. Реализован через CTE с оконной
// функцией ROW_NUMBER() OVER (PARTITION BY team_id ORDER BY cnt DESC).
// Если teamID != nil, результат ограничивается одной командой.
func (r *AnalyticsRepository) TopCreators(ctx context.Context, referenceDate time.Time, teamID *int64) ([]domain.TopCreator, error) {
	monthStart := time.Date(referenceDate.Year(), referenceDate.Month(), 1, 0, 0, 0, 0, time.UTC)
	monthEnd := monthStart.AddDate(0, 1, 0)

	query := `
		WITH counts AS (
			SELECT team_id, created_by AS user_id, COUNT(*) AS cnt
			FROM tasks
			WHERE created_at >= ? AND created_at < ?
			GROUP BY team_id, created_by
		),
		ranked AS (
			SELECT team_id, user_id, cnt,
				ROW_NUMBER() OVER (PARTITION BY team_id ORDER BY cnt DESC, user_id ASC) AS rn
			FROM counts
		)
		SELECT r.team_id, r.user_id, u.name AS user_name, r.cnt AS tasks_count, r.rn AS rank_in_team
		FROM ranked r
		INNER JOIN users u ON u.id = r.user_id
		WHERE r.rn <= 3`

	args := []interface{}{monthStart, monthEnd}

	if teamID != nil {
		query += " AND r.team_id = ?"
		args = append(args, *teamID)
	}

	query += " ORDER BY r.team_id, r.rn"

	result := make([]domain.TopCreator, 0)
	if err := r.db.SelectContext(ctx, &result, query, args...); err != nil {
		return nil, fmt.Errorf("top creators query: %w", err)
	}

	return result, nil
}

// IntegrityIssues — запрос (в): задачи, у которых assignee не является членом
// команды этой задачи (нарушение целостности данных).
func (r *AnalyticsRepository) IntegrityIssues(ctx context.Context) ([]domain.IntegrityIssue, error) {
	const query = `
		SELECT tk.id AS task_id, tk.title AS task_title, tk.team_id, tk.assignee_id
		FROM tasks tk
		LEFT JOIN team_members tm ON tm.team_id = tk.team_id AND tm.user_id = tk.assignee_id
		WHERE tk.assignee_id IS NOT NULL AND tm.user_id IS NULL
		ORDER BY tk.id`

	issues := make([]domain.IntegrityIssue, 0)
	if err := r.db.SelectContext(ctx, &issues, query); err != nil {
		return nil, fmt.Errorf("integrity issues query: %w", err)
	}

	return issues, nil
}
