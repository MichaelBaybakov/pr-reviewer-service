package service

import (
	"context"
	"errors"

	"github.com/MichaelBaybakov/pr-reviewer-service/internal/domain"
	"github.com/MichaelBaybakov/pr-reviewer-service/internal/logger"
	"github.com/MichaelBaybakov/pr-reviewer-service/internal/repository"
)

var (
	ErrTeamExists   = errors.New("team already exists")
	ErrTeamNotFound = errors.New("team not found")
)

type TeamService struct {
	teamRepo repository.Teamer
	userRepo repository.Userer
}

func NewTeamService(tr repository.Teamer, ur repository.Userer) *TeamService {
	return &TeamService{
		teamRepo: tr,
		userRepo: ur,
	}
}

// СОздание команды и пользователей команды
func (s *TeamService) AddTeam(ctx context.Context, team *domain.Team) error {
	_, err := s.teamRepo.GetByName(ctx, team.TeamName)
	if err == nil {
		return ErrTeamExists
	}
	if !errors.Is(err, repository.ErrTeamNotFound) {
		logger.Log.Error("CreateTeam failed on GetByName", "error", err)
		return err
	}

	if err := s.teamRepo.Create(ctx, team); err != nil {
		logger.Log.Error("CreateTeam failed on Create", "error", err, "team_name", team.TeamName)
	}

	for _, v := range team.Members {
		user := &domain.User{
			UserID:   v.UserID,
			Username: v.Username,
			TeamName: team.TeamName,
			IsActive: v.IsActive,
		}

		if err := s.userRepo.CreateUpdate(ctx, user); err != nil {
			logger.Log.Error("CreateTeam failed on CreateOrUpdate user", "error", err, "user_id", v.UserID)
			return err
		}

	}
	return nil
}

// Получить пользователей команды
func (s *TeamService) GetTeam(ctx context.Context, name string) (*domain.Team, error) {
	team, err := s.teamRepo.GetByName(ctx, name)
	if err != nil {
		if errors.Is(err, repository.ErrTeamNotFound) {
			return nil, ErrTeamNotFound
		}
		logger.Log.Error("GetTeamWithMembers failed on GetByName", "error", err, "team_name", name)
		return nil, err
	}

	users, err := s.userRepo.GetByTeam(ctx, name)
	if err != nil {
		logger.Log.Error("GetTeamWithMembers failed on GetByTeam", "error", err, "team_name", name)
		return nil, err
	}

	var memb []domain.TeamMember
	for _, u := range users {
		memb = append(memb, domain.TeamMember{
			UserID:   u.UserID,
			Username: u.Username,
			IsActive: u.IsActive,
		})
	}

	team.Members = memb
	return team, nil
}
