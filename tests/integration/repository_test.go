package integration

import (
	"context"
	"testing"

	"taskmanager/internal/domain"
	"taskmanager/internal/repository"
)

func TestUserRepository_CreateAndGet(t *testing.T) {
	truncateAll(t)
	ctx := context.Background()
	repo := repository.NewUserRepository(testDB)

	id, err := repo.Create(ctx, &domain.User{Email: "user1@example.com", PasswordHash: "hash", Name: "User One"})
	if err != nil {
		t.Fatalf("create user failed: %v", err)
	}

	byID, err := repo.GetByID(ctx, id)
	if err != nil {
		t.Fatalf("get by id failed: %v", err)
	}
	if byID.Email != "user1@example.com" {
		t.Errorf("unexpected email: %s", byID.Email)
	}

	byEmail, err := repo.GetByEmail(ctx, "user1@example.com")
	if err != nil {
		t.Fatalf("get by email failed: %v", err)
	}
	if byEmail.ID != id {
		t.Errorf("expected id %d, got %d", id, byEmail.ID)
	}
}

func TestUserRepository_DuplicateEmail(t *testing.T) {
	truncateAll(t)
	ctx := context.Background()
	repo := repository.NewUserRepository(testDB)

	if _, err := repo.Create(ctx, &domain.User{Email: "dup@example.com", PasswordHash: "h", Name: "A"}); err != nil {
		t.Fatalf("first create failed: %v", err)
	}

	_, err := repo.Create(ctx, &domain.User{Email: "dup@example.com", PasswordHash: "h", Name: "B"})
	if err != repository.ErrDuplicate {
		t.Fatalf("expected ErrDuplicate, got %v", err)
	}
}

func TestUserRepository_NotFound(t *testing.T) {
	truncateAll(t)
	ctx := context.Background()
	repo := repository.NewUserRepository(testDB)

	if _, err := repo.GetByID(ctx, 999999); err != repository.ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestTeamRepository_CreateWithOwnerAndMembership(t *testing.T) {
	truncateAll(t)
	ctx := context.Background()
	userRepo := repository.NewUserRepository(testDB)
	teamRepo := repository.NewTeamRepository(testDB)

	ownerID, err := userRepo.Create(ctx, &domain.User{Email: "owner@example.com", PasswordHash: "h", Name: "Owner"})
	if err != nil {
		t.Fatalf("create owner failed: %v", err)
	}

	team, err := teamRepo.CreateWithOwner(ctx, "Engineering", ownerID)
	if err != nil {
		t.Fatalf("create team failed: %v", err)
	}

	membership, err := teamRepo.GetMembership(ctx, team.ID, ownerID)
	if err != nil {
		t.Fatalf("get membership failed: %v", err)
	}
	if membership.Role != domain.RoleOwner {
		t.Errorf("expected owner role, got %s", membership.Role)
	}

	isMember, err := teamRepo.IsMember(ctx, team.ID, ownerID)
	if err != nil {
		t.Fatalf("is member failed: %v", err)
	}
	if !isMember {
		t.Errorf("expected owner to be a member")
	}

	teams, err := teamRepo.ListForUser(ctx, ownerID)
	if err != nil {
		t.Fatalf("list for user failed: %v", err)
	}
	if len(teams) != 1 || teams[0].ID != team.ID {
		t.Errorf("expected 1 team for owner, got %+v", teams)
	}
}

func TestTeamRepository_AddMemberDuplicate(t *testing.T) {
	truncateAll(t)
	ctx := context.Background()
	userRepo := repository.NewUserRepository(testDB)
	teamRepo := repository.NewTeamRepository(testDB)

	ownerID, _ := userRepo.Create(ctx, &domain.User{Email: "owner2@example.com", PasswordHash: "h", Name: "Owner"})
	memberID, _ := userRepo.Create(ctx, &domain.User{Email: "member2@example.com", PasswordHash: "h", Name: "Member"})
	team, err := teamRepo.CreateWithOwner(ctx, "Team", ownerID)
	if err != nil {
		t.Fatalf("create team failed: %v", err)
	}

	if err := teamRepo.AddMember(ctx, team.ID, memberID, domain.RoleMember); err != nil {
		t.Fatalf("add member failed: %v", err)
	}

	if err := teamRepo.AddMember(ctx, team.ID, memberID, domain.RoleMember); err != repository.ErrDuplicate {
		t.Fatalf("expected ErrDuplicate, got %v", err)
	}
}

func seedTeamWithOwner(t *testing.T, ctx context.Context, userRepo *repository.UserRepository, teamRepo *repository.TeamRepository, emailSuffix string) (*domain.Team, int64) {
	t.Helper()
	ownerID, err := userRepo.Create(ctx, &domain.User{Email: "owner-" + emailSuffix + "@example.com", PasswordHash: "h", Name: "Owner"})
	if err != nil {
		t.Fatalf("create owner failed: %v", err)
	}
	team, err := teamRepo.CreateWithOwner(ctx, "Team "+emailSuffix, ownerID)
	if err != nil {
		t.Fatalf("create team failed: %v", err)
	}
	return team, ownerID
}

func TestTaskRepository_CreateGetUpdateAndFilterPagination(t *testing.T) {
	truncateAll(t)
	ctx := context.Background()
	userRepo := repository.NewUserRepository(testDB)
	teamRepo := repository.NewTeamRepository(testDB)
	taskRepo := repository.NewTaskRepository(testDB)

	team, ownerID := seedTeamWithOwner(t, ctx, userRepo, teamRepo, "tasks")

	for i := 0; i < 5; i++ {
		status := domain.StatusTodo
		if i%2 == 0 {
			status = domain.StatusDone
		}
		id, err := taskRepo.Create(ctx, &domain.Task{
			TeamID: team.ID, Title: "Task", Description: "desc", Status: status, CreatedBy: ownerID,
		})
		if err != nil {
			t.Fatalf("create task %d failed: %v", i, err)
		}
		if status == domain.StatusTodo {
			continue
		}
		if err := taskRepo.Update(ctx, &domain.Task{ID: id, Title: "Task", Description: "desc", Status: status}); err != nil {
			t.Fatalf("update task %d failed: %v", i, err)
		}
	}

	doneTasks, doneTotal, err := taskRepo.List(ctx, repository.TaskFilter{TeamID: team.ID, Status: string(domain.StatusDone), Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("list done tasks failed: %v", err)
	}
	if doneTotal != 3 || len(doneTasks) != 3 {
		t.Errorf("expected 3 done tasks, got total=%d len=%d", doneTotal, len(doneTasks))
	}

	page1, total, err := taskRepo.List(ctx, repository.TaskFilter{TeamID: team.ID, Page: 1, PageSize: 2})
	if err != nil {
		t.Fatalf("list page1 failed: %v", err)
	}
	if total != 5 || len(page1) != 2 {
		t.Errorf("expected total=5 len=2 for page1, got total=%d len=%d", total, len(page1))
	}

	page3, _, err := taskRepo.List(ctx, repository.TaskFilter{TeamID: team.ID, Page: 3, PageSize: 2})
	if err != nil {
		t.Fatalf("list page3 failed: %v", err)
	}
	if len(page3) != 1 {
		t.Errorf("expected 1 task on last page, got %d", len(page3))
	}
}

func TestTaskRepository_HistoryTracking(t *testing.T) {
	truncateAll(t)
	ctx := context.Background()
	userRepo := repository.NewUserRepository(testDB)
	teamRepo := repository.NewTeamRepository(testDB)
	taskRepo := repository.NewTaskRepository(testDB)

	team, ownerID := seedTeamWithOwner(t, ctx, userRepo, teamRepo, "history")

	taskID, err := taskRepo.Create(ctx, &domain.Task{TeamID: team.ID, Title: "T", Status: domain.StatusTodo, CreatedBy: ownerID})
	if err != nil {
		t.Fatalf("create task failed: %v", err)
	}

	oldVal := "todo"
	newVal := "in_progress"
	if err := taskRepo.AddHistory(ctx, &domain.TaskHistory{TaskID: taskID, ChangedBy: ownerID, Field: "status", OldValue: &oldVal, NewValue: &newVal}); err != nil {
		t.Fatalf("add history failed: %v", err)
	}

	history, err := taskRepo.ListHistory(ctx, taskID)
	if err != nil {
		t.Fatalf("list history failed: %v", err)
	}
	if len(history) != 1 || history[0].Field != "status" {
		t.Errorf("unexpected history: %+v", history)
	}
}

func TestCommentRepository_CreateAndList(t *testing.T) {
	truncateAll(t)
	ctx := context.Background()
	userRepo := repository.NewUserRepository(testDB)
	teamRepo := repository.NewTeamRepository(testDB)
	taskRepo := repository.NewTaskRepository(testDB)
	commentRepo := repository.NewCommentRepository(testDB)

	team, ownerID := seedTeamWithOwner(t, ctx, userRepo, teamRepo, "comments")
	taskID, err := taskRepo.Create(ctx, &domain.Task{TeamID: team.ID, Title: "T", Status: domain.StatusTodo, CreatedBy: ownerID})
	if err != nil {
		t.Fatalf("create task failed: %v", err)
	}

	if _, err := commentRepo.Create(ctx, &domain.TaskComment{TaskID: taskID, UserID: ownerID, Body: "first"}); err != nil {
		t.Fatalf("create comment failed: %v", err)
	}
	if _, err := commentRepo.Create(ctx, &domain.TaskComment{TaskID: taskID, UserID: ownerID, Body: "second"}); err != nil {
		t.Fatalf("create comment failed: %v", err)
	}

	comments, err := commentRepo.ListByTask(ctx, taskID)
	if err != nil {
		t.Fatalf("list comments failed: %v", err)
	}
	if len(comments) != 2 {
		t.Fatalf("expected 2 comments, got %d", len(comments))
	}
	if comments[0].Body != "first" || comments[1].Body != "second" {
		t.Errorf("unexpected order: %+v", comments)
	}
}
