package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"

	"taskmanager/internal/domain"
)

type TeamRepository struct {
	db *sqlx.DB
}

func NewTeamRepository(db *sqlx.DB) *TeamRepository {
	return &TeamRepository{db: db}
}

// CreateWithOwner создаёт команду и добавляет создателя как owner в одной транзакции.
func (r *TeamRepository) CreateWithOwner(ctx context.Context, name string, ownerID int64) (*domain.Team, error) {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, `INSERT INTO teams (name, created_by) VALUES (?, ?)`, name, ownerID)
	if err != nil {
		return nil, fmt.Errorf("insert team: %w", err)
	}

	teamID, err := res.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("team last insert id: %w", err)
	}

	_, err = tx.ExecContext(ctx,
		`INSERT INTO team_members (team_id, user_id, role) VALUES (?, ?, ?)`,
		teamID, ownerID, domain.RoleOwner,
	)
	if err != nil {
		return nil, fmt.Errorf("insert owner membership: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit tx: %w", err)
	}

	return r.GetByID(ctx, teamID)
}

func (r *TeamRepository) GetByID(ctx context.Context, id int64) (*domain.Team, error) {
	const query = `SELECT id, name, created_by, created_at FROM teams WHERE id = ?`

	var t domain.Team
	if err := r.db.GetContext(ctx, &t, query, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get team by id: %w", err)
	}

	return &t, nil
}

// ListForUser возвращает все команды, в которых состоит пользователь.
func (r *TeamRepository) ListForUser(ctx context.Context, userID int64) ([]domain.Team, error) {
	const query = `
		SELECT t.id, t.name, t.created_by, t.created_at
		FROM teams t
		INNER JOIN team_members tm ON tm.team_id = t.id
		WHERE tm.user_id = ?
		ORDER BY t.created_at DESC`

	teams := make([]domain.Team, 0)
	if err := r.db.SelectContext(ctx, &teams, query, userID); err != nil {
		return nil, fmt.Errorf("list teams for user: %w", err)
	}

	return teams, nil
}

func (r *TeamRepository) GetMembership(ctx context.Context, teamID, userID int64) (*domain.TeamMember, error) {
	const query = `SELECT id, team_id, user_id, role, joined_at FROM team_members WHERE team_id = ? AND user_id = ?`

	var m domain.TeamMember
	if err := r.db.GetContext(ctx, &m, query, teamID, userID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get membership: %w", err)
	}

	return &m, nil
}

func (r *TeamRepository) AddMember(ctx context.Context, teamID, userID int64, role domain.TeamRole) error {
	const query = `INSERT INTO team_members (team_id, user_id, role) VALUES (?, ?, ?)`

	if _, err := r.db.ExecContext(ctx, query, teamID, userID, role); err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return ErrDuplicate
		}
		return fmt.Errorf("add member: %w", err)
	}

	return nil
}

func (r *TeamRepository) IsMember(ctx context.Context, teamID, userID int64) (bool, error) {
	const query = `SELECT COUNT(*) FROM team_members WHERE team_id = ? AND user_id = ?`

	var count int
	if err := r.db.GetContext(ctx, &count, query, teamID, userID); err != nil {
		return false, fmt.Errorf("check membership: %w", err)
	}

	return count > 0, nil
}
