package service

import (
	"context"
	"errors"
	"testing"

	"taskmanager/internal/domain"
)

func newTestTeamService(email EmailSender) (*TeamService, *mockTeamRepository, *mockUserRepository) {
	teams := newMockTeamRepository()
	users := newMockUserRepository()
	return NewTeamService(teams, users, email), teams, users
}

func TestTeamService_CreateTeam_Success(t *testing.T) {
	svc, _, _ := newTestTeamService(nil)

	team, err := svc.CreateTeam(context.Background(), "  My Team  ", 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if team.Name != "My Team" {
		t.Errorf("expected trimmed name, got %q", team.Name)
	}
	if team.CreatedBy != 1 {
		t.Errorf("expected created_by=1, got %d", team.CreatedBy)
	}
}

func TestTeamService_CreateTeam_RepositoryError(t *testing.T) {
	svc, teams, _ := newTestTeamService(nil)
	teams.createErr = errors.New("db down")

	_, err := svc.CreateTeam(context.Background(), "Team", 1)
	if err == nil {
		t.Fatalf("expected error from CreateWithOwner")
	}
}

func TestTeamService_CreateTeam_EmptyName(t *testing.T) {
	svc, _, _ := newTestTeamService(nil)

	_, err := svc.CreateTeam(context.Background(), "   ", 1)
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("expected ErrValidation, got %v", err)
	}
}

func TestTeamService_ListTeams(t *testing.T) {
	svc, _, _ := newTestTeamService(nil)
	ctx := context.Background()

	if _, err := svc.CreateTeam(ctx, "Team A", 1); err != nil {
		t.Fatalf("create team failed: %v", err)
	}
	if _, err := svc.CreateTeam(ctx, "Team B", 2); err != nil {
		t.Fatalf("create team failed: %v", err)
	}

	teams, err := svc.ListTeams(ctx, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(teams) != 1 || teams[0].Name != "Team A" {
		t.Errorf("expected only Team A for user 1, got %+v", teams)
	}
}

func setupInviteScenario(t *testing.T) (*TeamService, *mockTeamRepository, *mockUserRepository, int64) {
	svc, teams, users := newTestTeamService(&mockEmailSender{})
	ctx := context.Background()

	ownerUserID, err := users.Create(ctx, &domain.User{Email: "owner@example.com", Name: "Owner"})
	if err != nil {
		t.Fatalf("create owner failed: %v", err)
	}

	team, err := svc.CreateTeam(ctx, "Team", ownerUserID)
	if err != nil {
		t.Fatalf("create team failed: %v", err)
	}

	if _, err := users.Create(ctx, &domain.User{Email: "invitee@example.com", Name: "Invitee"}); err != nil {
		t.Fatalf("create invitee failed: %v", err)
	}

	return svc, teams, users, team.ID
}

func TestTeamService_ListTeams_RepositoryError(t *testing.T) {
	svc, teams, _ := newTestTeamService(nil)
	teams.listForUserErr = errors.New("db down")

	_, err := svc.ListTeams(context.Background(), 1)
	if err == nil {
		t.Fatalf("expected error from ListForUser")
	}
}

func TestTeamService_InviteMember_MembershipCheckGenericError(t *testing.T) {
	svc, teams, _, teamID := setupInviteScenario(t)
	teams.getMembershipErr = errors.New("db down")

	_, err := svc.InviteMember(context.Background(), teamID, 1, "invitee@example.com", domain.RoleMember)
	if err == nil || errors.Is(err, ErrForbidden) {
		t.Fatalf("expected generic wrapped error, got %v", err)
	}
}

func TestTeamService_InviteMember_AddMemberGenericError(t *testing.T) {
	svc, teams, _, teamID := setupInviteScenario(t)
	teams.addMemberErr = errors.New("db down")

	_, err := svc.InviteMember(context.Background(), teamID, 1, "invitee@example.com", domain.RoleMember)
	if err == nil || errors.Is(err, ErrConflict) {
		t.Fatalf("expected generic wrapped error, got %v", err)
	}
}

func TestTeamService_InviteMember_Success(t *testing.T) {
	svc, _, _, teamID := setupInviteScenario(t)

	result, err := svc.InviteMember(context.Background(), teamID, 1, "invitee@example.com", domain.RoleMember)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Member.Role != domain.RoleMember {
		t.Errorf("expected role member, got %s", result.Member.Role)
	}
}

func TestTeamService_InviteMember_NotAMember(t *testing.T) {
	svc, _, _, teamID := setupInviteScenario(t)

	_, err := svc.InviteMember(context.Background(), teamID, 999, "invitee@example.com", domain.RoleMember)
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
}

func TestTeamService_InviteMember_MemberCannotInvite(t *testing.T) {
	svc, teams, users, teamID := setupInviteScenario(t)
	ctx := context.Background()

	memberID, err := users.Create(ctx, &domain.User{Email: "member@example.com", Name: "Member"})
	if err != nil {
		t.Fatalf("create member failed: %v", err)
	}
	if err := teams.AddMember(ctx, teamID, memberID, domain.RoleMember); err != nil {
		t.Fatalf("add member failed: %v", err)
	}

	_, err = svc.InviteMember(ctx, teamID, memberID, "invitee@example.com", domain.RoleMember)
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden for plain member inviting, got %v", err)
	}
}

func TestTeamService_InviteMember_AdminCannotAssignAdminRole(t *testing.T) {
	svc, teams, users, teamID := setupInviteScenario(t)
	ctx := context.Background()

	adminID, err := users.Create(ctx, &domain.User{Email: "admin@example.com", Name: "Admin"})
	if err != nil {
		t.Fatalf("create admin failed: %v", err)
	}
	if err := teams.AddMember(ctx, teamID, adminID, domain.RoleAdmin); err != nil {
		t.Fatalf("add admin failed: %v", err)
	}

	_, err = svc.InviteMember(ctx, teamID, adminID, "invitee@example.com", domain.RoleAdmin)
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden when admin assigns admin role, got %v", err)
	}
}

func TestTeamService_InviteMember_UnknownEmail(t *testing.T) {
	svc, _, _, teamID := setupInviteScenario(t)

	_, err := svc.InviteMember(context.Background(), teamID, 1, "unknown@example.com", domain.RoleMember)
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("expected ErrValidation for unknown email, got %v", err)
	}
}

func TestTeamService_InviteMember_AlreadyMember(t *testing.T) {
	svc, _, _, teamID := setupInviteScenario(t)
	ctx := context.Background()

	if _, err := svc.InviteMember(ctx, teamID, 1, "invitee@example.com", domain.RoleMember); err != nil {
		t.Fatalf("first invite failed: %v", err)
	}

	_, err := svc.InviteMember(ctx, teamID, 1, "invitee@example.com", domain.RoleMember)
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("expected ErrConflict for already existing member, got %v", err)
	}
}

func TestTeamService_InviteMember_GetTeamError(t *testing.T) {
	svc, teams, _, teamID := setupInviteScenario(t)
	teams.getByIDErr = errors.New("db down")

	_, err := svc.InviteMember(context.Background(), teamID, 1, "invitee@example.com", domain.RoleMember)
	if err == nil {
		t.Fatalf("expected error from GetByID(team)")
	}
}

func TestTeamService_InviteMember_EmailFailureDoesNotBlockInvite(t *testing.T) {
	teams := newMockTeamRepository()
	users := newMockUserRepository()
	failingEmail := &mockEmailSender{err: errors.New("email service down")}
	svc := NewTeamService(teams, users, failingEmail)
	ctx := context.Background()

	ownerUserID, err := users.Create(ctx, &domain.User{Email: "owner@example.com", Name: "Owner"})
	if err != nil {
		t.Fatalf("create owner failed: %v", err)
	}

	team, err := svc.CreateTeam(ctx, "Team", ownerUserID)
	if err != nil {
		t.Fatalf("create team failed: %v", err)
	}
	if _, err := users.Create(ctx, &domain.User{Email: "invitee@example.com", Name: "Invitee"}); err != nil {
		t.Fatalf("create invitee failed: %v", err)
	}

	result, err := svc.InviteMember(ctx, team.ID, ownerUserID, "invitee@example.com", domain.RoleMember)
	if err != nil {
		t.Fatalf("expected invite to succeed despite email failure, got %v", err)
	}
	if result.EmailSent {
		t.Errorf("expected EmailSent=false when email service fails")
	}
	if failingEmail.calls != 1 {
		t.Errorf("expected email service to be called once, got %d", failingEmail.calls)
	}
}
