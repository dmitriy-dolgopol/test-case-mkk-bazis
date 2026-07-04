package service

import (
	"context"
	"errors"
	"testing"

	"taskmanager/internal/domain"
)

func newTestCommentService() (*CommentService, *mockTaskRepository, *mockTeamRepository) {
	comments := newMockCommentRepository()
	tasks := newMockTaskRepository()
	teams := newMockTeamRepository()
	return NewCommentService(comments, tasks, teams), tasks, teams
}

func TestCommentService_AddComment_Success(t *testing.T) {
	svc, taskRepo, teams := newTestCommentService()
	teamID := setupTeamWithMember(t, teams)
	ctx := context.Background()

	taskID, err := taskRepo.Create(ctx, &domain.Task{TeamID: teamID, Title: "T", Status: domain.StatusTodo, CreatedBy: ownerID})
	if err != nil {
		t.Fatalf("seed task failed: %v", err)
	}

	comment, err := svc.AddComment(ctx, taskID, memberID, "  Looks good  ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if comment.Body != "Looks good" {
		t.Errorf("expected trimmed body, got %q", comment.Body)
	}
}

func TestCommentService_AddComment_EmptyBody(t *testing.T) {
	svc, taskRepo, teams := newTestCommentService()
	teamID := setupTeamWithMember(t, teams)
	ctx := context.Background()

	taskID, err := taskRepo.Create(ctx, &domain.Task{TeamID: teamID, Title: "T", Status: domain.StatusTodo, CreatedBy: ownerID})
	if err != nil {
		t.Fatalf("seed task failed: %v", err)
	}

	_, err = svc.AddComment(ctx, taskID, ownerID, "   ")
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("expected ErrValidation, got %v", err)
	}
}

func TestCommentService_AddComment_TaskNotFound(t *testing.T) {
	svc, _, _ := newTestCommentService()

	_, err := svc.AddComment(context.Background(), 999999, ownerID, "hello")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestCommentService_AddComment_NotMember(t *testing.T) {
	svc, taskRepo, teams := newTestCommentService()
	teamID := setupTeamWithMember(t, teams)
	ctx := context.Background()

	taskID, err := taskRepo.Create(ctx, &domain.Task{TeamID: teamID, Title: "T", Status: domain.StatusTodo, CreatedBy: ownerID})
	if err != nil {
		t.Fatalf("seed task failed: %v", err)
	}

	_, err = svc.AddComment(ctx, taskID, outsider, "hello")
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
}

func TestCommentService_ListComments_Success(t *testing.T) {
	svc, taskRepo, teams := newTestCommentService()
	teamID := setupTeamWithMember(t, teams)
	ctx := context.Background()

	taskID, err := taskRepo.Create(ctx, &domain.Task{TeamID: teamID, Title: "T", Status: domain.StatusTodo, CreatedBy: ownerID})
	if err != nil {
		t.Fatalf("seed task failed: %v", err)
	}

	if _, err := svc.AddComment(ctx, taskID, ownerID, "first"); err != nil {
		t.Fatalf("add comment failed: %v", err)
	}
	if _, err := svc.AddComment(ctx, taskID, memberID, "second"); err != nil {
		t.Fatalf("add comment failed: %v", err)
	}

	comments, err := svc.ListComments(ctx, taskID, memberID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(comments) != 2 {
		t.Fatalf("expected 2 comments, got %d", len(comments))
	}
}

func TestCommentService_AddComment_MembershipCheckError(t *testing.T) {
	svc, taskRepo, teams := newTestCommentService()
	teamID := setupTeamWithMember(t, teams)
	ctx := context.Background()

	taskID, err := taskRepo.Create(ctx, &domain.Task{TeamID: teamID, Title: "T", Status: domain.StatusTodo, CreatedBy: ownerID})
	if err != nil {
		t.Fatalf("seed task failed: %v", err)
	}

	teams.isMemberErr = errors.New("db down")
	_, err = svc.AddComment(ctx, taskID, ownerID, "hi")
	if err == nil {
		t.Fatalf("expected error from membership check")
	}
}

func TestCommentService_ListComments_TaskNotFound(t *testing.T) {
	svc, _, _ := newTestCommentService()

	_, err := svc.ListComments(context.Background(), 999999, ownerID)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestCommentService_ListComments_MembershipCheckError(t *testing.T) {
	svc, taskRepo, teams := newTestCommentService()
	teamID := setupTeamWithMember(t, teams)
	ctx := context.Background()

	taskID, err := taskRepo.Create(ctx, &domain.Task{TeamID: teamID, Title: "T", Status: domain.StatusTodo, CreatedBy: ownerID})
	if err != nil {
		t.Fatalf("seed task failed: %v", err)
	}

	teams.isMemberErr = errors.New("db down")
	_, err = svc.ListComments(ctx, taskID, ownerID)
	if err == nil {
		t.Fatalf("expected error from membership check")
	}
}

func TestCommentService_ListComments_Forbidden(t *testing.T) {
	svc, taskRepo, teams := newTestCommentService()
	teamID := setupTeamWithMember(t, teams)
	ctx := context.Background()

	taskID, err := taskRepo.Create(ctx, &domain.Task{TeamID: teamID, Title: "T", Status: domain.StatusTodo, CreatedBy: ownerID})
	if err != nil {
		t.Fatalf("seed task failed: %v", err)
	}

	_, err = svc.ListComments(ctx, taskID, outsider)
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
}
