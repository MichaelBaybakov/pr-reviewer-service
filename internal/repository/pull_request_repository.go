package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/MichaelBaybakov/pr-reviewer-service/internal/domain"
)

// Создаем новые ошибки
var (
	ErrPullRequestNotFound = errors.New("pull request not found")
	ErrPullRequestExists   = errors.New("pull request already exist")
)

// Интерфейс для PR
type PullRequester interface {
	CreatePR(ctx context.Context, pr *domain.PullRequest) error
	GetByID(ctx context.Context, id string) (*domain.PullRequest, error)
	Update(ctx context.Context, pr *domain.PullRequest) error
	GetByReviewer(ctx context.Context, userID string) ([]domain.PullRequest, error)
	GetStatsByUser(ctx context.Context) ([]domain.PRStats, error)
	GetStatsByPR(ctx context.Context) ([]domain.PRStats, error)
}

type pullRequestRepository struct {
	db *sql.DB
}

// Конструктор
func NewPullRequestRepository(db *sql.DB) PullRequester {
	return &pullRequestRepository{db: db}
}

// Создание нового PR
func (r *pullRequestRepository) CreatePR(ctx context.Context, pr *domain.PullRequest) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback()
	}()

	if _, err := tx.ExecContext(ctx, `INSERT INTO pull_requests (pull_request_id, pull_request_name, author_id, status, created_at)
	VALUES ($1, $2, $3, $4, NOW())`, pr.PullRequestID, pr.PullRequestName, pr.AuthorID, pr.Status); err != nil {
		return err
	}

	for _, reviewerID := range pr.AssignedReviewers {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO pr_reviewers (pull_request_id, reviewer_id)
			VALUES ($1, $2)
		`, pr.PullRequestID, reviewerID)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

// Возвращение PR по его ID
func (r *pullRequestRepository) GetByID(ctx context.Context, id string) (*domain.PullRequest, error) {
	row := r.db.QueryRowContext(ctx, `SELECT pull_request_id, pull_request_name, author_id, status, created_at, merged_at
	FROM pull_requests WHERE pull_request_id=$1`, id)

	var pr domain.PullRequest
	//var assignedReviewers []string

	err := row.Scan(
		&pr.PullRequestID,
		&pr.PullRequestName,
		&pr.AuthorID,
		&pr.Status,
		&pr.CreatedAt,
		&pr.MergedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrPullRequestNotFound
		}
		return nil, err
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT reviewer_id FROM pr_reviewers WHERE pull_request_id=$1
	`, id)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var reviewers []string
	for rows.Next() {
		var reviewerID string
		if err := rows.Scan(&reviewerID); err != nil {
			return nil, err
		}
		reviewers = append(reviewers, reviewerID)
	}
	pr.AssignedReviewers = reviewers

	return &pr, nil

}

// Обновление существующего PR
func (r *pullRequestRepository) Update(ctx context.Context, pr *domain.PullRequest) error {
	_, err := r.db.ExecContext(ctx, `UPDATE pull_requests SET status=$1, merged_at=$2 WHERE pull_request_id=$3`,
		pr.Status, pr.MergedAt, pr.PullRequestID)

	return err
}

// Возвращение PR где пользователь является ревьюером
func (r *pullRequestRepository) GetByReviewer(ctx context.Context, userID string) ([]domain.PullRequest, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT pr.pull_request_id, pr.pull_request_name, pr.author_id, pr.status, pr.created_at, pr.merged_at
		FROM pull_requests pr
		JOIN pr_reviewers rv ON pr.pull_request_id = rv.pull_request_id
		WHERE rv.reviewer_id=$1
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var prs []domain.PullRequest
	for rows.Next() {
		var pr domain.PullRequest
		//var assignedReviewers []string
		if err := rows.Scan(&pr.PullRequestID, &pr.PullRequestName, &pr.AuthorID, &pr.Status,
			&pr.CreatedAt, &pr.MergedAt); err != nil {
			return nil, err
		}
		rvRows, err := r.db.QueryContext(ctx, `SELECT reviewer_id FROM pr_reviewers WHERE pull_request_id=$1`, pr.PullRequestID)
		if err != nil {
			return nil, err
		}
		var reviewers []string
		for rvRows.Next() {
			var rID string
			if err := rvRows.Scan(&rID); err != nil {
				rvRows.Close()
				return nil, err
			}
			reviewers = append(reviewers, rID)
		}
		rvRows.Close()
		pr.AssignedReviewers = reviewers

		prs = append(prs, pr)
	}
	return prs, nil
}

// Статистика по юзерам
func (r *pullRequestRepository) GetStatsByUser(ctx context.Context) ([]domain.PRStats, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT reviewer_id, COUNT(pull_request_id) AS assign_count FROM pr_reviewers GROUP BY reviewer_id`)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var result []domain.PRStats

	for rows.Next() {
		var row domain.PRStats
		if err := rows.Scan(&row.PrID, &row.Count); err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, nil
}

// Статистика по PR
func (r *pullRequestRepository) GetStatsByPR(ctx context.Context) ([]domain.PRStats, error) {

	rows, err := r.db.QueryContext(ctx, `
		SELECT pull_request_id, COUNT(reviewer_id) AS assign_count
		FROM pr_reviewers GROUP BY pull_request_id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []domain.PRStats

	for rows.Next() {
		var row domain.PRStats
		if err := rows.Scan(&row.PrID, &row.Count); err != nil {
			return nil, err
		}
		result = append(result, row)
	}

	return result, nil
}
