package integration

import (
	"context"
	"testing"
	"time"

	"taskmanager/internal/domain"
	"taskmanager/internal/repository"
)

// TestAnalyticsRepository_TeamStats проверяет запрос (а): JOIN 3+ таблиц + агрегация —
// название команды, количество участников, количество задач в статусе done за 7 дней.
func TestAnalyticsRepository_TeamStats(t *testing.T) {
	truncateAll(t)
	ctx := context.Background()
	userRepo := repository.NewUserRepository(testDB)
	teamRepo := repository.NewTeamRepository(testDB)
	taskRepo := repository.NewTaskRepository(testDB)
	analyticsRepo := repository.NewAnalyticsRepository(testDB)

	team, ownerID := seedTeamWithOwner(t, ctx, userRepo, teamRepo, "stats")
	memberID, err := userRepo.Create(ctx, &domain.User{Email: "member-stats@example.com", PasswordHash: "h", Name: "Member"})
	if err != nil {
		t.Fatalf("create member failed: %v", err)
	}
	if err := teamRepo.AddMember(ctx, team.ID, memberID, domain.RoleMember); err != nil {
		t.Fatalf("add member failed: %v", err)
	}

	recentDoneID, err := taskRepo.Create(ctx, &domain.Task{TeamID: team.ID, Title: "Recent done", Status: domain.StatusDone, CreatedBy: ownerID})
	if err != nil {
		t.Fatalf("create recent done task failed: %v", err)
	}

	oldDoneID, err := taskRepo.Create(ctx, &domain.Task{TeamID: team.ID, Title: "Old done", Status: domain.StatusDone, CreatedBy: ownerID})
	if err != nil {
		t.Fatalf("create old done task failed: %v", err)
	}
	oldTimestamp := time.Now().UTC().AddDate(0, 0, -10)
	if _, err := testDB.Exec("UPDATE tasks SET updated_at = ? WHERE id = ?", oldTimestamp, oldDoneID); err != nil {
		t.Fatalf("age old done task failed: %v", err)
	}

	if _, err := taskRepo.Create(ctx, &domain.Task{TeamID: team.ID, Title: "Still todo", Status: domain.StatusTodo, CreatedBy: ownerID}); err != nil {
		t.Fatalf("create todo task failed: %v", err)
	}

	stats, err := analyticsRepo.TeamStats(ctx)
	if err != nil {
		t.Fatalf("team stats query failed: %v", err)
	}

	var found *domain.TeamStats
	for i := range stats {
		if stats[i].TeamID == team.ID {
			found = &stats[i]
			break
		}
	}
	if found == nil {
		t.Fatalf("team %d not found in stats: %+v", team.ID, stats)
	}
	if found.MembersCount != 2 {
		t.Errorf("expected 2 members, got %d", found.MembersCount)
	}
	if found.DoneLast7d != 1 {
		t.Errorf("expected 1 task done in last 7 days, got %d", found.DoneLast7d)
	}
	_ = recentDoneID
}

// TestAnalyticsRepository_TopCreators проверяет запрос (б): оконная функция
// ROW_NUMBER() для топ-3 создателей задач в команде за месяц.
func TestAnalyticsRepository_TopCreators(t *testing.T) {
	truncateAll(t)
	ctx := context.Background()
	userRepo := repository.NewUserRepository(testDB)
	teamRepo := repository.NewTeamRepository(testDB)
	taskRepo := repository.NewTaskRepository(testDB)
	analyticsRepo := repository.NewAnalyticsRepository(testDB)

	team, ownerID := seedTeamWithOwner(t, ctx, userRepo, teamRepo, "topcreators")

	creatorTaskCounts := map[int64]int{ownerID: 5}
	for i := 1; i <= 4; i++ {
		userID, err := userRepo.Create(ctx, &domain.User{Email: "creator" + string(rune('a'+i)) + "@example.com", PasswordHash: "h", Name: "Creator"})
		if err != nil {
			t.Fatalf("create user failed: %v", err)
		}
		if err := teamRepo.AddMember(ctx, team.ID, userID, domain.RoleMember); err != nil {
			t.Fatalf("add member failed: %v", err)
		}
		creatorTaskCounts[userID] = i
	}

	for userID, count := range creatorTaskCounts {
		for i := 0; i < count; i++ {
			if _, err := taskRepo.Create(ctx, &domain.Task{TeamID: team.ID, Title: "Task", Status: domain.StatusTodo, CreatedBy: userID}); err != nil {
				t.Fatalf("create task for user %d failed: %v", userID, err)
			}
		}
	}

	result, err := analyticsRepo.TopCreators(ctx, time.Now().UTC(), &team.ID)
	if err != nil {
		t.Fatalf("top creators query failed: %v", err)
	}

	if len(result) != 3 {
		t.Fatalf("expected top 3 creators, got %d: %+v", len(result), result)
	}
	if result[0].UserID != ownerID || result[0].TasksCount != 5 {
		t.Errorf("expected owner (5 tasks) to be rank 1, got %+v", result[0])
	}
	for i, r := range result {
		if r.RankInTeam != int64(i+1) {
			t.Errorf("expected rank %d, got %d", i+1, r.RankInTeam)
		}
	}
}

// TestAnalyticsRepository_IntegrityIssues проверяет запрос (в): задачи, где
// assignee не является членом команды этой задачи.
func TestAnalyticsRepository_IntegrityIssues(t *testing.T) {
	truncateAll(t)
	ctx := context.Background()
	userRepo := repository.NewUserRepository(testDB)
	teamRepo := repository.NewTeamRepository(testDB)
	taskRepo := repository.NewTaskRepository(testDB)
	analyticsRepo := repository.NewAnalyticsRepository(testDB)

	team, ownerID := seedTeamWithOwner(t, ctx, userRepo, teamRepo, "integrity")

	outsiderID, err := userRepo.Create(ctx, &domain.User{Email: "outsider@example.com", PasswordHash: "h", Name: "Outsider"})
	if err != nil {
		t.Fatalf("create outsider failed: %v", err)
	}

	// Задача с некорректным assignee (не член команды) — нарушение целостности.
	badTaskID, err := taskRepo.Create(ctx, &domain.Task{
		TeamID: team.ID, Title: "Bad assignment", Status: domain.StatusTodo, CreatedBy: ownerID, AssigneeID: &outsiderID,
	})
	if err != nil {
		t.Fatalf("create bad task failed: %v", err)
	}

	// Корректная задача — assignee является владельцем/членом команды.
	if _, err := taskRepo.Create(ctx, &domain.Task{
		TeamID: team.ID, Title: "Good assignment", Status: domain.StatusTodo, CreatedBy: ownerID, AssigneeID: &ownerID,
	}); err != nil {
		t.Fatalf("create good task failed: %v", err)
	}

	issues, err := analyticsRepo.IntegrityIssues(ctx)
	if err != nil {
		t.Fatalf("integrity issues query failed: %v", err)
	}

	found := false
	for _, issue := range issues {
		if issue.TaskID == badTaskID {
			found = true
			if issue.AssigneeID != outsiderID {
				t.Errorf("expected assignee %d, got %d", outsiderID, issue.AssigneeID)
			}
		}
	}
	if !found {
		t.Errorf("expected task %d to be reported as integrity issue, got %+v", badTaskID, issues)
	}
}
