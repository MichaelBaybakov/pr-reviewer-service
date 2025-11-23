package service

import (
	"context"
	"errors"

	"github.com/MichaelBaybakov/pr-reviewer-service/internal/domain"
	"github.com/MichaelBaybakov/pr-reviewer-service/internal/logger"
	"github.com/MichaelBaybakov/pr-reviewer-service/internal/repository"
)

var (
	ErrUserNotFound = errors.New("user not found")
)

type UserService struct {
	usersRepo repository.Userer
}

func NewUserService(usersRepo repository.Userer) *UserService {
	return &UserService{
		usersRepo: usersRepo,
	}
}

// Установка флага юзера
func (s *UserService) SetIsActive(ctx context.Context, userID string, isActive bool) (*domain.User, error) {
	user, err := s.usersRepo.SetIsActive(ctx, userID, isActive)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, ErrUserNotFound
		}
		logger.Log.Error("SetUserActive failed", "error", err, "user_id", userID)
		return nil, err
	}
	return user, nil
}

func (s *UserService) CreateUpdateUser(ctx context.Context, u *domain.User) error {
	if err := s.usersRepo.CreateUpdate(ctx, u); err != nil {
		logger.Log.Error("CreateUpdate users failed", "error", err, "user_id", u.UserID)
		return err
	}
	return nil
}

// Получение юзера по ID
func (s *UserService) GetUserByID(ctx context.Context, userID string) (*domain.User, error) {
	user, err := s.usersRepo.GetByID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, ErrUserNotFound
		}
		logger.Log.Error("GetUserByID failed", "error", err, "user_id", userID)
		return nil, err
	}
	return user, nil
}

// получить всех пользователей команды
func (s *UserService) GetUsersByTeam(ctx context.Context, teamName string) ([]domain.User, error) {
	users, err := s.usersRepo.GetByTeam(ctx, teamName)
	if err != nil {
		logger.Log.Error("GetUsersByTeam failed", "error", err, "team_name", teamName)
		return nil, err
	}
	return users, nil
}
