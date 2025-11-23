package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/MichaelBaybakov/pr-reviewer-service/internal/domain"
)

// Создаем ошибки
var (
	ErrTeamExists   = errors.New("team already exists")
	ErrTeamNotFound = errors.New("teams not found")
)

// Интерфейс для команды
type Teamer interface {
	Create(ctx context.Context, team *domain.Team) error
	GetByName(ctx context.Context, name string) (*domain.Team, error)
	GetMembers(ctx context.Context, teamName string) ([]domain.TeamMember, error)
}

type teamRepository struct {
	db *sql.DB
}

// Конструктор
func NewTeamRepository(db *sql.DB) Teamer {
	return &teamRepository{db: db}
}

// Создание команды
func (r *teamRepository) Create(ctx context.Context, team *domain.Team) error {
	var exist string
	err := r.db.QueryRowContext(ctx, `SELECT team_name FROM teams WHERE team_name = $1`, team.TeamName).Scan(&exist)
	if err != nil && err != sql.ErrNoRows {
		return err
	}

	if exist != "" {
		return ErrTeamExists
	}

	_, err = r.db.ExecContext(ctx, `INSERT INTO teams (team_name) VALUES ($1)`, team.TeamName)

	return err

}

// Получить название команды
func (r *teamRepository) GetByName(ctx context.Context, name string) (*domain.Team, error) {
	row := r.db.QueryRowContext(ctx, `SELECT team_name FROM teams  WHERE team_name=$1`, name)

	var member domain.Team
	if err := row.Scan(&member.TeamName); err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrTeamNotFound
		}
		return nil, err
	}
	return &member, nil
}

// Получить членов команды
func (r *teamRepository) GetMembers(ctx context.Context, teamName string) ([]domain.TeamMember, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT user_id, team_name FROM users WHERE team_name = $1`, teamName)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	memb := []domain.TeamMember{}

	for rows.Next() {
		var mem domain.TeamMember

		err := rows.Scan(&mem.UserID, &mem.Username, &mem.IsActive)
		if err != nil {
			return nil, err
		}
		memb = append(memb, mem)

	}
	return memb, nil
}
