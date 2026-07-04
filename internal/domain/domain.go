// Package domain содержит модели предметной области сервиса.
package domain

import "time"

type User struct {
	ID           int64     `db:"id" json:"id"`
	Email        string    `db:"email" json:"email"`
	PasswordHash string    `db:"password_hash" json:"-"`
	Name         string    `db:"name" json:"name"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
}

type TeamRole string

const (
	RoleOwner  TeamRole = "owner"
	RoleAdmin  TeamRole = "admin"
	RoleMember TeamRole = "member"
)

type Team struct {
	ID        int64     `db:"id" json:"id"`
	Name      string    `db:"name" json:"name"`
	CreatedBy int64     `db:"created_by" json:"created_by"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

type TeamMember struct {
	ID       int64     `db:"id" json:"id"`
	TeamID   int64     `db:"team_id" json:"team_id"`
	UserID   int64     `db:"user_id" json:"user_id"`
	Role     TeamRole  `db:"role" json:"role"`
	JoinedAt time.Time `db:"joined_at" json:"joined_at"`
}

type TaskStatus string

const (
	StatusTodo       TaskStatus = "todo"
	StatusInProgress TaskStatus = "in_progress"
	StatusDone       TaskStatus = "done"
)

type Task struct {
	ID          int64      `db:"id" json:"id"`
	TeamID      int64      `db:"team_id" json:"team_id"`
	Title       string     `db:"title" json:"title"`
	Description string     `db:"description" json:"description"`
	Status      TaskStatus `db:"status" json:"status"`
	AssigneeID  *int64     `db:"assignee_id" json:"assignee_id,omitempty"`
	CreatedBy   int64      `db:"created_by" json:"created_by"`
	CreatedAt   time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time  `db:"updated_at" json:"updated_at"`
}

type TaskHistory struct {
	ID        int64     `db:"id" json:"id"`
	TaskID    int64     `db:"task_id" json:"task_id"`
	ChangedBy int64     `db:"changed_by" json:"changed_by"`
	Field     string    `db:"field" json:"field"`
	OldValue  *string   `db:"old_value" json:"old_value,omitempty"`
	NewValue  *string   `db:"new_value" json:"new_value,omitempty"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

type TaskComment struct {
	ID        int64     `db:"id" json:"id"`
	TaskID    int64     `db:"task_id" json:"task_id"`
	UserID    int64     `db:"user_id" json:"user_id"`
	Body      string    `db:"body" json:"body"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

// TeamStats — результат запроса (а): агрегация по команде.
type TeamStats struct {
	TeamID       int64  `db:"team_id" json:"team_id"`
	TeamName     string `db:"team_name" json:"team_name"`
	MembersCount int64  `db:"members_count" json:"members_count"`
	DoneLast7d   int64  `db:"done_last_7d" json:"done_last_7d_days"`
}

// TopCreator — результат запроса (б): топ создателей задач в команде.
type TopCreator struct {
	TeamID     int64  `db:"team_id" json:"team_id"`
	UserID     int64  `db:"user_id" json:"user_id"`
	UserName   string `db:"user_name" json:"user_name"`
	TasksCount int64  `db:"tasks_count" json:"tasks_count"`
	RankInTeam int64  `db:"rank_in_team" json:"rank_in_team"`
}

// IntegrityIssue — результат запроса (в): задачи с некорректным assignee.
type IntegrityIssue struct {
	TaskID     int64  `db:"task_id" json:"task_id"`
	TaskTitle  string `db:"task_title" json:"task_title"`
	TeamID     int64  `db:"team_id" json:"team_id"`
	AssigneeID int64  `db:"assignee_id" json:"assignee_id"`
}
