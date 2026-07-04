package service

import (
	"context"
	"errors"
	"testing"

	"taskmanager/internal/domain"
	"taskmanager/internal/repository"
)

var (
	ownerID  int64 = 1
	memberID int64 = 2
	outsider int64 = 999
)

func newTestTaskService() (*TaskService, *mockTaskRepository, *mockTeamRepository, *mockTaskCache) {
	tasks := newMockTaskRepository()
	teams := newMockTeamRepository()
	taskCache := newMockTaskCache()
	return NewTaskService(tasks, teams, taskCache), tasks, teams, taskCache
}

func setupTeamWithMember(t *testing.T, teams *mockTeamRepository) int64 {
	ctx := context.Background()
	team, err := teams.CreateWithOwner(ctx, "Team", ownerID)
	if err != nil {
		t.Fatalf("create team failed: %v", err)
	}
	if err := teams.AddMember(ctx, team.ID, memberID, domain.RoleMember); err != nil {
		t.Fatalf("add member failed: %v", err)
	}
	return team.ID
}

func TestTaskService_CreateTask_Success(t *testing.T) {
	svc, _, teams, _ := newTestTaskService()
	teamID := setupTeamWithMember(t, teams)

	task, err := svc.CreateTask(context.Background(), CreateTaskInput{
		TeamID: teamID, Title: "Do something", CreatedBy: ownerID,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if task.Status != domain.StatusTodo {
		t.Errorf("expected default status todo, got %s", task.Status)
	}
}

func TestTaskService_CreateTask_NotMember(t *testing.T) {
	svc, _, teams, _ := newTestTaskService()
	teamID := setupTeamWithMember(t, teams)

	_, err := svc.CreateTask(context.Background(), CreateTaskInput{
		TeamID: teamID, Title: "Do something", CreatedBy: outsider,
	})
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
}

func TestTaskService_CreateTask_EmptyTitle(t *testing.T) {
	svc, _, teams, _ := newTestTaskService()
	teamID := setupTeamWithMember(t, teams)

	_, err := svc.CreateTask(context.Background(), CreateTaskInput{
		TeamID: teamID, Title: "   ", CreatedBy: ownerID,
	})
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("expected ErrValidation, got %v", err)
	}
}

func TestTaskService_CreateTask_AssigneeNotMember(t *testing.T) {
	svc, _, teams, _ := newTestTaskService()
	teamID := setupTeamWithMember(t, teams)
	badAssignee := outsider

	_, err := svc.CreateTask(context.Background(), CreateTaskInput{
		TeamID: teamID, Title: "Task", CreatedBy: ownerID, AssigneeID: &badAssignee,
	})
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("expected ErrValidation for non-member assignee, got %v", err)
	}
}

func TestTaskService_ListTasks_UsesCache(t *testing.T) {
	svc, taskRepo, teams, taskCache := newTestTaskService()
	teamID := setupTeamWithMember(t, teams)
	ctx := context.Background()

	if _, err := taskRepo.Create(ctx, &domain.Task{TeamID: teamID, Title: "T1", Status: domain.StatusTodo, CreatedBy: ownerID}); err != nil {
		t.Fatalf("seed task failed: %v", err)
	}

	filter := repository.TaskFilter{TeamID: teamID, Page: 1, PageSize: 20}

	tasks, total, err := svc.ListTasks(ctx, filter, ownerID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if total != 1 || len(tasks) != 1 {
		t.Fatalf("expected 1 task, got %d/%d", len(tasks), total)
	}

	if _, err := taskRepo.Create(ctx, &domain.Task{TeamID: teamID, Title: "T2", Status: domain.StatusTodo, CreatedBy: ownerID}); err != nil {
		t.Fatalf("seed second task failed: %v", err)
	}

	cachedTasks, cachedTotal, err := svc.ListTasks(ctx, filter, ownerID)
	if err != nil {
		t.Fatalf("unexpected error on cached call: %v", err)
	}
	if cachedTotal != 1 || len(cachedTasks) != 1 {
		t.Fatalf("expected cached result to still report 1 task, got %d/%d", len(cachedTasks), cachedTotal)
	}

	_ = taskCache // ensures cache instance used by service is the one we inspect if needed
}

func TestTaskService_ListTasks_NotMember(t *testing.T) {
	svc, _, teams, _ := newTestTaskService()
	teamID := setupTeamWithMember(t, teams)

	_, _, err := svc.ListTasks(context.Background(), repository.TaskFilter{TeamID: teamID}, outsider)
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
}

func TestTaskService_UpdateTask_OwnerCanUpdateAnyTask(t *testing.T) {
	svc, taskRepo, teams, _ := newTestTaskService()
	teamID := setupTeamWithMember(t, teams)
	ctx := context.Background()

	taskID, err := taskRepo.Create(ctx, &domain.Task{TeamID: teamID, Title: "Old", Status: domain.StatusTodo, CreatedBy: memberID})
	if err != nil {
		t.Fatalf("seed task failed: %v", err)
	}

	newTitle := "New title"
	newStatus := domain.StatusInProgress
	updated, err := svc.UpdateTask(ctx, UpdateTaskInput{
		TaskID: taskID, UpdaterID: ownerID, Title: &newTitle, Status: &newStatus,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if updated.Title != newTitle || updated.Status != newStatus {
		t.Errorf("update did not apply: %+v", updated)
	}

	history, err := svc.GetHistory(ctx, taskID, ownerID)
	if err != nil {
		t.Fatalf("get history failed: %v", err)
	}
	if len(history) != 2 {
		t.Errorf("expected 2 history entries (title+status), got %d", len(history))
	}
}

func TestTaskService_UpdateTask_MemberCannotUpdateOthersTask(t *testing.T) {
	svc, taskRepo, teams, _ := newTestTaskService()
	teamID := setupTeamWithMember(t, teams)
	ctx := context.Background()

	otherMemberID := int64(3)
	if err := teams.AddMember(ctx, teamID, otherMemberID, domain.RoleMember); err != nil {
		t.Fatalf("add other member failed: %v", err)
	}

	taskID, err := taskRepo.Create(ctx, &domain.Task{TeamID: teamID, Title: "Old", Status: domain.StatusTodo, CreatedBy: memberID})
	if err != nil {
		t.Fatalf("seed task failed: %v", err)
	}

	newTitle := "Hacked title"
	_, err = svc.UpdateTask(ctx, UpdateTaskInput{TaskID: taskID, UpdaterID: otherMemberID, Title: &newTitle})
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
}

func TestTaskService_UpdateTask_AssigneeCanUpdateOwnTask(t *testing.T) {
	svc, taskRepo, teams, _ := newTestTaskService()
	teamID := setupTeamWithMember(t, teams)
	ctx := context.Background()

	taskID, err := taskRepo.Create(ctx, &domain.Task{TeamID: teamID, Title: "Old", Status: domain.StatusTodo, CreatedBy: ownerID, AssigneeID: &memberID})
	if err != nil {
		t.Fatalf("seed task failed: %v", err)
	}

	newStatus := domain.StatusDone
	updated, err := svc.UpdateTask(ctx, UpdateTaskInput{TaskID: taskID, UpdaterID: memberID, Status: &newStatus})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if updated.Status != domain.StatusDone {
		t.Errorf("expected status done, got %s", updated.Status)
	}
}

func TestTaskService_UpdateTask_NotFound(t *testing.T) {
	svc, _, _, _ := newTestTaskService()

	newTitle := "X"
	_, err := svc.UpdateTask(context.Background(), UpdateTaskInput{TaskID: 12345, UpdaterID: ownerID, Title: &newTitle})
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestTaskService_UpdateTask_NoChanges(t *testing.T) {
	svc, taskRepo, teams, _ := newTestTaskService()
	teamID := setupTeamWithMember(t, teams)
	ctx := context.Background()

	taskID, err := taskRepo.Create(ctx, &domain.Task{TeamID: teamID, Title: "Same", Status: domain.StatusTodo, CreatedBy: ownerID})
	if err != nil {
		t.Fatalf("seed task failed: %v", err)
	}

	sameTitle := "Same"
	updated, err := svc.UpdateTask(ctx, UpdateTaskInput{TaskID: taskID, UpdaterID: ownerID, Title: &sameTitle})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if updated.Title != "Same" {
		t.Errorf("unexpected title: %s", updated.Title)
	}

	history, err := svc.GetHistory(ctx, taskID, ownerID)
	if err != nil {
		t.Fatalf("get history failed: %v", err)
	}
	if len(history) != 0 {
		t.Errorf("expected no history entries for no-op update, got %d", len(history))
	}
}

func TestTaskService_CreateTask_MembershipCheckError(t *testing.T) {
	svc, _, teams, _ := newTestTaskService()
	teamID := setupTeamWithMember(t, teams)
	teams.isMemberErr = errors.New("db down")

	_, err := svc.CreateTask(context.Background(), CreateTaskInput{TeamID: teamID, Title: "T", CreatedBy: ownerID})
	if err == nil || errors.Is(err, ErrForbidden) {
		t.Fatalf("expected wrapped generic error, got %v", err)
	}
}

func TestTaskService_ListTasks_RepositoryError(t *testing.T) {
	svc, taskRepo, teams, _ := newTestTaskService()
	teamID := setupTeamWithMember(t, teams)
	taskRepo.listErr = errors.New("db down")

	_, _, err := svc.ListTasks(context.Background(), repository.TaskFilter{TeamID: teamID}, ownerID)
	if err == nil {
		t.Fatalf("expected error from repository")
	}
}

func TestTaskService_ListTasks_MembershipCheckError(t *testing.T) {
	svc, _, teams, _ := newTestTaskService()
	teamID := setupTeamWithMember(t, teams)
	teams.isMemberErr = errors.New("db down")

	_, _, err := svc.ListTasks(context.Background(), repository.TaskFilter{TeamID: teamID}, ownerID)
	if err == nil {
		t.Fatalf("expected error from membership check")
	}
}

func TestTaskService_UpdateTask_DescriptionAndAssigneeChanges(t *testing.T) {
	svc, taskRepo, teams, _ := newTestTaskService()
	teamID := setupTeamWithMember(t, teams)
	ctx := context.Background()

	otherMember := int64(5)
	if err := teams.AddMember(ctx, teamID, otherMember, domain.RoleMember); err != nil {
		t.Fatalf("add member failed: %v", err)
	}

	taskID, err := taskRepo.Create(ctx, &domain.Task{TeamID: teamID, Title: "T", Description: "old-desc", Status: domain.StatusTodo, CreatedBy: ownerID})
	if err != nil {
		t.Fatalf("seed task failed: %v", err)
	}

	newDesc := "new-desc"
	updated, err := svc.UpdateTask(ctx, UpdateTaskInput{TaskID: taskID, UpdaterID: ownerID, Description: &newDesc, AssigneeID: &otherMember})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if updated.Description != newDesc {
		t.Errorf("expected description updated, got %q", updated.Description)
	}
	if updated.AssigneeID == nil || *updated.AssigneeID != otherMember {
		t.Errorf("expected assignee set to %d, got %v", otherMember, updated.AssigneeID)
	}

	cleared, err := svc.UpdateTask(ctx, UpdateTaskInput{TaskID: taskID, UpdaterID: ownerID, ClearAssignee: true})
	if err != nil {
		t.Fatalf("unexpected error clearing assignee: %v", err)
	}
	if cleared.AssigneeID != nil {
		t.Errorf("expected assignee cleared, got %v", cleared.AssigneeID)
	}
}

func TestTaskService_UpdateTask_AssigneeNotMember(t *testing.T) {
	svc, taskRepo, teams, _ := newTestTaskService()
	teamID := setupTeamWithMember(t, teams)
	ctx := context.Background()

	taskID, err := taskRepo.Create(ctx, &domain.Task{TeamID: teamID, Title: "T", Status: domain.StatusTodo, CreatedBy: ownerID})
	if err != nil {
		t.Fatalf("seed task failed: %v", err)
	}

	badAssignee := outsider
	_, err = svc.UpdateTask(ctx, UpdateTaskInput{TaskID: taskID, UpdaterID: ownerID, AssigneeID: &badAssignee})
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("expected ErrValidation, got %v", err)
	}
}

func TestTaskService_UpdateTask_GetTaskGenericError(t *testing.T) {
	svc, taskRepo, _, _ := newTestTaskService()
	taskRepo.getByIDErr = errors.New("db down")

	newTitle := "T"
	_, err := svc.UpdateTask(context.Background(), UpdateTaskInput{TaskID: 1, UpdaterID: ownerID, Title: &newTitle})
	if err == nil || errors.Is(err, ErrNotFound) {
		t.Fatalf("expected generic wrapped error, got %v", err)
	}
}

func TestTaskService_UpdateTask_MembershipGenericError(t *testing.T) {
	svc, taskRepo, teams, _ := newTestTaskService()
	teamID := setupTeamWithMember(t, teams)
	ctx := context.Background()

	taskID, err := taskRepo.Create(ctx, &domain.Task{TeamID: teamID, Title: "T", Status: domain.StatusTodo, CreatedBy: ownerID})
	if err != nil {
		t.Fatalf("seed task failed: %v", err)
	}

	teams.getMembershipErr = errors.New("db down")
	newTitle := "T2"
	_, err = svc.UpdateTask(ctx, UpdateTaskInput{TaskID: taskID, UpdaterID: ownerID, Title: &newTitle})
	if err == nil || errors.Is(err, ErrForbidden) {
		t.Fatalf("expected generic wrapped error, got %v", err)
	}
}

func TestTaskService_UpdateTask_AssigneeMembershipCheckError(t *testing.T) {
	svc, taskRepo, teams, _ := newTestTaskService()
	teamID := setupTeamWithMember(t, teams)
	ctx := context.Background()

	taskID, err := taskRepo.Create(ctx, &domain.Task{TeamID: teamID, Title: "T", Status: domain.StatusTodo, CreatedBy: ownerID})
	if err != nil {
		t.Fatalf("seed task failed: %v", err)
	}

	teams.isMemberErr = errors.New("db down")
	someAssignee := memberID
	_, err = svc.UpdateTask(ctx, UpdateTaskInput{TaskID: taskID, UpdaterID: ownerID, AssigneeID: &someAssignee})
	if err == nil {
		t.Fatalf("expected error from assignee membership check")
	}
}

func TestTaskService_UpdateTask_UpdateRepositoryError(t *testing.T) {
	svc, taskRepo, teams, _ := newTestTaskService()
	teamID := setupTeamWithMember(t, teams)
	ctx := context.Background()

	taskID, err := taskRepo.Create(ctx, &domain.Task{TeamID: teamID, Title: "T", Status: domain.StatusTodo, CreatedBy: ownerID})
	if err != nil {
		t.Fatalf("seed task failed: %v", err)
	}

	taskRepo.updateErr = errors.New("db down")
	newTitle := "T2"
	_, err = svc.UpdateTask(ctx, UpdateTaskInput{TaskID: taskID, UpdaterID: ownerID, Title: &newTitle})
	if err == nil {
		t.Fatalf("expected error from Update")
	}
}

func TestTaskService_UpdateTask_AddHistoryError(t *testing.T) {
	svc, taskRepo, teams, _ := newTestTaskService()
	teamID := setupTeamWithMember(t, teams)
	ctx := context.Background()

	taskID, err := taskRepo.Create(ctx, &domain.Task{TeamID: teamID, Title: "T", Status: domain.StatusTodo, CreatedBy: ownerID})
	if err != nil {
		t.Fatalf("seed task failed: %v", err)
	}

	taskRepo.addHistErr = errors.New("db down")
	newTitle := "T2"
	_, err = svc.UpdateTask(ctx, UpdateTaskInput{TaskID: taskID, UpdaterID: ownerID, Title: &newTitle})
	if err == nil {
		t.Fatalf("expected error from AddHistory")
	}
}

func TestTaskService_UpdateTask_FinalGetByIDError(t *testing.T) {
	svc, taskRepo, teams, _ := newTestTaskService()
	teamID := setupTeamWithMember(t, teams)
	ctx := context.Background()

	taskID, err := taskRepo.Create(ctx, &domain.Task{TeamID: teamID, Title: "T", Status: domain.StatusTodo, CreatedBy: ownerID})
	if err != nil {
		t.Fatalf("seed task failed: %v", err)
	}

	// Первый вызов GetByID происходит в начале UpdateTask; второй — после
	// сохранения изменений. Сбоим именно на втором вызове.
	taskRepo.getByIDFailOnCall = 2
	newTitle := "T2"
	_, err = svc.UpdateTask(ctx, UpdateTaskInput{TaskID: taskID, UpdaterID: ownerID, Title: &newTitle})
	if err == nil {
		t.Fatalf("expected error from final GetByID call")
	}
}

func TestTaskService_GetHistory_NotFound(t *testing.T) {
	svc, _, _, _ := newTestTaskService()

	_, err := svc.GetHistory(context.Background(), 999999, ownerID)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestTaskService_GetHistory_MembershipCheckError(t *testing.T) {
	svc, taskRepo, teams, _ := newTestTaskService()
	teamID := setupTeamWithMember(t, teams)
	ctx := context.Background()

	taskID, err := taskRepo.Create(ctx, &domain.Task{TeamID: teamID, Title: "T", Status: domain.StatusTodo, CreatedBy: ownerID})
	if err != nil {
		t.Fatalf("seed task failed: %v", err)
	}

	teams.isMemberErr = errors.New("db down")
	_, err = svc.GetHistory(ctx, taskID, ownerID)
	if err == nil {
		t.Fatalf("expected error from membership check")
	}
}

func TestTaskService_GetHistory_RepositoryError(t *testing.T) {
	svc, taskRepo, teams, _ := newTestTaskService()
	teamID := setupTeamWithMember(t, teams)
	ctx := context.Background()

	taskID, err := taskRepo.Create(ctx, &domain.Task{TeamID: teamID, Title: "T", Status: domain.StatusTodo, CreatedBy: ownerID})
	if err != nil {
		t.Fatalf("seed task failed: %v", err)
	}

	taskRepo.listHistErr = errors.New("db down")
	_, err = svc.GetHistory(ctx, taskID, ownerID)
	if err == nil {
		t.Fatalf("expected error from ListHistory")
	}
}

func TestTaskService_GetHistory_Forbidden(t *testing.T) {
	svc, taskRepo, teams, _ := newTestTaskService()
	teamID := setupTeamWithMember(t, teams)
	ctx := context.Background()

	taskID, err := taskRepo.Create(ctx, &domain.Task{TeamID: teamID, Title: "T", Status: domain.StatusTodo, CreatedBy: ownerID})
	if err != nil {
		t.Fatalf("seed task failed: %v", err)
	}

	_, err = svc.GetHistory(ctx, taskID, outsider)
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
}
