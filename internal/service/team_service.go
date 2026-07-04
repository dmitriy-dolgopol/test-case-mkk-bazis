package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"

	"taskmanager/internal/domain"
	"taskmanager/internal/repository"
)

type TeamService struct {
	teams TeamRepository
	users UserRepository
	email EmailSender
}

func NewTeamService(teams TeamRepository, users UserRepository, email EmailSender) *TeamService {
	return &TeamService{teams: teams, users: users, email: email}
}

// CreateTeam создаёт команду; создатель автоматически становится owner.
func (s *TeamService) CreateTeam(ctx context.Context, name string, ownerID int64) (*domain.Team, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("%w: название команды обязательно", ErrValidation)
	}

	team, err := s.teams.CreateWithOwner(ctx, name, ownerID)
	if err != nil {
		return nil, fmt.Errorf("create team: %w", err)
	}

	return team, nil
}

// ListTeams возвращает команды, в которых состоит пользователь.
func (s *TeamService) ListTeams(ctx context.Context, userID int64) ([]domain.Team, error) {
	teams, err := s.teams.ListForUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list teams: %w", err)
	}

	return teams, nil
}

// InviteResult описывает итог операции приглашения.
type InviteResult struct {
	Member    *domain.TeamMember
	EmailSent bool
}

// InviteMember добавляет пользователя по email в команду. Разрешено только
// owner/admin команды. Отправка письма выполняется через circuit breaker и
// не блокирует успешное приглашение при недоступности email-сервиса.
func (s *TeamService) InviteMember(ctx context.Context, teamID, inviterID int64, inviteeEmail string, role domain.TeamRole) (*InviteResult, error) {
	inviterMembership, err := s.teams.GetMembership(ctx, teamID, inviterID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, fmt.Errorf("%w: вы не состоите в этой команде", ErrForbidden)
		}
		return nil, fmt.Errorf("get inviter membership: %w", err)
	}

	if inviterMembership.Role != domain.RoleOwner && inviterMembership.Role != domain.RoleAdmin {
		return nil, fmt.Errorf("%w: приглашать могут только owner или admin", ErrForbidden)
	}

	if role == "" {
		role = domain.RoleMember
	}
	if role == domain.RoleOwner {
		return nil, fmt.Errorf("%w: нельзя назначить роль owner через приглашение", ErrValidation)
	}
	if role == domain.RoleAdmin && inviterMembership.Role != domain.RoleOwner {
		return nil, fmt.Errorf("%w: назначать роль admin может только owner", ErrForbidden)
	}

	invitee, err := s.users.GetByEmail(ctx, strings.ToLower(strings.TrimSpace(inviteeEmail)))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, fmt.Errorf("%w: пользователь с таким email не зарегистрирован", ErrValidation)
		}
		return nil, fmt.Errorf("get invitee: %w", err)
	}

	team, err := s.teams.GetByID(ctx, teamID)
	if err != nil {
		return nil, fmt.Errorf("get team: %w", err)
	}

	if err := s.teams.AddMember(ctx, teamID, invitee.ID, role); err != nil {
		if errors.Is(err, repository.ErrDuplicate) {
			return nil, fmt.Errorf("%w: пользователь уже состоит в команде", ErrConflict)
		}
		return nil, fmt.Errorf("add member: %w", err)
	}

	membership, err := s.teams.GetMembership(ctx, teamID, invitee.ID)
	if err != nil {
		return nil, fmt.Errorf("get new membership: %w", err)
	}

	emailSent := true
	if s.email != nil {
		if err := s.email.SendInvite(ctx, invitee.Email, team.Name); err != nil {
			log.Printf("не удалось отправить письмо-приглашение %s: %v", invitee.Email, err)
			emailSent = false
		}
	}

	return &InviteResult{Member: membership, EmailSent: emailSent}, nil
}
