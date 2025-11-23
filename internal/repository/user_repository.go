package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/MichaelBaybakov/pr-reviewer-service/internal/domain"
)

// Создание ошибок
var (
	ErrUserNotFound = errors.New("user not found")
	ErrUserHasTeam  = errors.New("user already assigned to another team")
)

type userRepository struct {
	db *sql.DB
}

// Интерфейс для юзера
type Userer interface {
	SetIsActive(ctx context.Context, userID string, isActive bool) (*domain.User, error)
	GetByTeam(ctx context.Context, teamName string) ([]domain.User, error)
	GetByIDs(ctx context.Context, UserIDs []string) ([]domain.User, error)
	CreateUpdate(ctx context.Context, u *domain.User) error
	GetByID(ctx context.Context, userID string) (*domain.User, error)
}

// Конструктор
func NewUserRepository(db *sql.DB) Userer {
	return &userRepository{db: db}
}

// Установить флаг активности юзера
func (r *userRepository) SetIsActive(ctx context.Context, userID string, isActive bool) (*domain.User, error) {
	_, err := r.db.ExecContext(ctx, `UPDATE users SET is_active=$1 WHERE user_id=$2`, isActive, userID)

	if err != nil {
		return nil, err
	}

	return r.GetByID(ctx, userID)
}

// Получение бзера по его ID
func (r *userRepository) GetByID(ctx context.Context, userID string) (*domain.User, error) {
	row := r.db.QueryRowContext(ctx, `SELECT user_id, username, team_name, is_active FROM users WHERE user_id=$1`, userID)

	var u domain.User
	err := row.Scan(&u.UserID, &u.Username, &u.TeamName, &u.IsActive)
	if err != nil {
		return nil, err
	}
	if err == sql.ErrNoRows {
		return nil, ErrUserNotFound
	}

	return &u, nil
}

// Получение всех юзеров в команде
func (r *userRepository) GetByTeam(ctx context.Context, teamName string) ([]domain.User, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT user_id, username, team_name, is_active FROM users WHERE team_name=$1`, teamName)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	users := []domain.User{}

	for rows.Next() {
		var u domain.User
		if err := rows.Scan(&u.UserID, &u.Username, &u.TeamName, &u.IsActive); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}

// Создает или обновляет пользователя
func (r *userRepository) CreateUpdate(ctx context.Context, u *domain.User) error {
	var exist string
	err := r.db.QueryRowContext(ctx, `SELECT team_name FROM users WHERE user_id=$1`, u.UserID).Scan(&exist)

	switch {
	case err == sql.ErrNoRows:
		_, err := r.db.ExecContext(ctx, `INSERT INTO users (user_id, username, team_name, is_active)
		VALUES ($1, $2, $3, $4)`, u.UserID, u.Username, u.TeamName, u.IsActive)
		return err

	case err != nil:
		return err
	default:
		if exist != u.TeamName {
			return ErrUserHasTeam
		}

		_, err := r.db.ExecContext(ctx, `UPDATE users SET username = $1, is_active = $2 WHERE user_id = $3`, u.Username, u.IsActive, u.UserID)
		return err
	}
}

// Возвращает пользователя по ID
func (r *userRepository) GetByIDs(ctx context.Context, userIDs []string) ([]domain.User, error) {
	if len(userIDs) == 0 {
		return []domain.User{}, nil
	}

	rows, err := r.db.QueryContext(ctx, `SELECT user_id, username, team_name, is_active FROM users WHERE user_id = ANY($1)`, userIDs)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var users []domain.User
	for rows.Next() {
		var u domain.User
		if err := rows.Scan(&u.UserID, &u.Username, &u.TeamName, &u.IsActive); err != nil {
			return nil, err
		}
		users = append(users, u)
	}

	return users, nil
}
