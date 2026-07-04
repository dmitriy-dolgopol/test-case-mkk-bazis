package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"taskmanager/internal/domain"
)

func TestAnalyticsService_TeamStats(t *testing.T) {
	repo := &mockAnalyticsRepository{stats: []domain.TeamStats{{TeamID: 1, TeamName: "A", MembersCount: 3, DoneLast7d: 2}}}
	svc := NewAnalyticsService(repo)

	stats, err := svc.TeamStats(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(stats) != 1 || stats[0].TeamName != "A" {
		t.Errorf("unexpected stats: %+v", stats)
	}
}

func TestAnalyticsService_TopCreators_DefaultsToCurrentMonth(t *testing.T) {
	repo := &mockAnalyticsRepository{}
	svc := NewAnalyticsService(repo)

	before := time.Now().UTC()
	if _, err := svc.TopCreators(context.Background(), "", nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if repo.lastReferenceAt.Year() != before.Year() || repo.lastReferenceAt.Month() != before.Month() {
		t.Errorf("expected reference date to default to current month, got %v", repo.lastReferenceAt)
	}
}

func TestAnalyticsService_TopCreators_ParsesMonth(t *testing.T) {
	repo := &mockAnalyticsRepository{}
	svc := NewAnalyticsService(repo)

	if _, err := svc.TopCreators(context.Background(), "2026-03", nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if repo.lastReferenceAt.Year() != 2026 || repo.lastReferenceAt.Month() != time.March {
		t.Errorf("expected March 2026, got %v", repo.lastReferenceAt)
	}
}

func TestAnalyticsService_TopCreators_InvalidMonth(t *testing.T) {
	repo := &mockAnalyticsRepository{}
	svc := NewAnalyticsService(repo)

	_, err := svc.TopCreators(context.Background(), "not-a-month", nil)
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("expected ErrValidation, got %v", err)
	}
}

func TestAnalyticsService_TopCreators_FiltersByTeam(t *testing.T) {
	repo := &mockAnalyticsRepository{}
	svc := NewAnalyticsService(repo)
	teamID := int64(7)

	if _, err := svc.TopCreators(context.Background(), "2026-01", &teamID); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if repo.lastTeamID == nil || *repo.lastTeamID != teamID {
		t.Errorf("expected teamID filter to be passed through, got %v", repo.lastTeamID)
	}
}

func TestAnalyticsService_IntegrityIssues(t *testing.T) {
	repo := &mockAnalyticsRepository{issues: []domain.IntegrityIssue{{TaskID: 1, TeamID: 2, AssigneeID: 3}}}
	svc := NewAnalyticsService(repo)

	issues, err := svc.IntegrityIssues(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(issues) != 1 {
		t.Errorf("expected 1 issue, got %d", len(issues))
	}
}
