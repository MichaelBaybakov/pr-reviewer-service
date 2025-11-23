package service

import (
	"context"
	"errors"
	"math/rand"
	"time"

	"github.com/MichaelBaybakov/pr-reviewer-service/internal/domain"
	"github.com/MichaelBaybakov/pr-reviewer-service/internal/logger"
	"github.com/MichaelBaybakov/pr-reviewer-service/internal/repository"
)

var (
	ErrPRNotFound          = errors.New("PR not found")
	ErrPRMerged            = errors.New("cannot modify merged PR")
	ErrReviewerNotAssigned = errors.New("reviewer is not assigned to this PR")
	ErrNoCandidate         = errors.New("no active replacement candidate in team")
)

type PullRequestService struct {
	prRepo    repository.PullRequester
	usersRepo repository.Userer
}

func NewPullRequestService(prRepo repository.PullRequester, usersRepo repository.Userer) *PullRequestService {
	return &PullRequestService{
		prRepo:    prRepo,
		usersRepo: usersRepo,
	}
}

// Создает PR и назначает до 2 ревьюеров из команды автора, исключая самого автора
func (s *PullRequestService) CreatePR(ctx context.Context, pr *domain.PullRequest) error {
	author, err := s.usersRepo.GetByID(ctx, pr.AuthorID)
	if err != nil {
		logger.Log.Error("CreatePR failed: author not found", "error", err, "author_id", pr.AuthorID)
		return err
	}

	if !author.IsActive {
		return errors.New("inactive users cannot create pull requests")
	}

	activeUsers, err := s.usersRepo.GetByTeam(ctx, author.TeamName)
	if err != nil {
		logger.Log.Error("CreatePR failed: GetByTeam error", "error", err, "team_name", author.TeamName)
		return err
	}

	candidates := []string{}
	for _, u := range activeUsers {
		if u.UserID != pr.AuthorID && u.IsActive {
			candidates = append(candidates, u.UserID)
		}
	}

	rand.Shuffle(len(candidates), func(i, j int) { candidates[i], candidates[j] = candidates[j], candidates[i] })
	if len(candidates) > 2 {
		pr.AssignedReviewers = candidates[:2]
	} else {
		pr.AssignedReviewers = candidates
	}

	pr.Status = "OPEN"
	pr.CreatedAt = time.Now()

	if err := s.prRepo.CreatePR(ctx, pr); err != nil {
		logger.Log.Error("CreatePR failed on repository Create", "error", err, "pr_id", pr.PullRequestID)
		return err
	}

	return nil

}

// Мерджим PR (идемпотентная операция)
func (s *PullRequestService) MergePR(ctx context.Context, prID string) (*domain.PullRequest, error) {
	pr, err := s.prRepo.GetByID(ctx, prID)
	if err != nil {
		return nil, ErrPRNotFound
	}

	if pr.Status == "MERGED" {
		return pr, nil
	}

	pr.Status = "MERGED"
	t := time.Now()
	pr.MergedAt = &t

	if err := s.prRepo.Update(ctx, pr); err != nil {
		logger.Log.Error("MergePR failed on Update", "error", err, "pr_id", prID)
		return nil, err
	}
	return pr, nil
}

// заменяем одного из ревьюеров в PR, исключая автора,
func (s *PullRequestService) ReassignReviewer(ctx context.Context, prID, oldUserID string) (*domain.PullRequest, string, error) {
	pr, err := s.prRepo.GetByID(ctx, prID)
	if err != nil {
		return nil, "", ErrPRNotFound
	}

	if pr.Status == "MERGED" {
		return nil, "", ErrPRMerged
	}

	found := false
	for _, uid := range pr.AssignedReviewers {
		if uid == oldUserID {
			found = true
			break
		}
	}
	if !found {
		return nil, "", ErrReviewerNotAssigned
	}

	oldUser, err := s.usersRepo.GetByID(ctx, oldUserID)
	if err != nil {
		return nil, "", ErrReviewerNotAssigned
	}

	activeUser, err := s.usersRepo.GetByTeam(ctx, oldUser.TeamName)
	if err != nil {
		return pr, "", err
	}

	contains := func(arr []string, val string) bool {
		for _, v := range arr {
			if v == val {
				return true
			}
		}
		return false
	}

	candidates := []string{}
	for _, u := range activeUser {
		if u.UserID != oldUserID && u.IsActive && u.UserID != pr.AuthorID && !contains(pr.AssignedReviewers, u.UserID) {
			candidates = append(candidates, u.UserID)
		}
	}

	if len(candidates) == 0 {
		return pr, "", ErrNoCandidate
	}

	newReviewer := candidates[rand.Intn(len(candidates))]

	for i, v := range pr.AssignedReviewers {
		if v == oldUserID {
			pr.AssignedReviewers[i] = newReviewer
			break
		}
	}

	if err := s.prRepo.Update(ctx, pr); err != nil {
		logger.Log.Error("ReassignReviewer failed on Update", "error", err, "pr_id", prID)
		return nil, "", err
	}

	return pr, newReviewer, nil
}

func (s *PullRequestService) GetPRsForReviewer(ctx context.Context, userID string) ([]domain.PullRequest, error) {
	prs, err := s.prRepo.GetByReviewer(ctx, userID)
	if err != nil {
		logger.Log.Error("GetPRsForReviewer failed", "error", err, "user_id", userID)
		return nil, err
	}
	return prs, nil
}

func (s *PullRequestService) GetStats(ctx context.Context) (map[string]interface{}, error) {

	byUsers, err := s.prRepo.GetStatsByUser(ctx)
	if err != nil {
		return nil, err
	}

	byPR, err := s.prRepo.GetStatsByPR(ctx)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"by_user": byUsers,
		"by_pr":   byPR,
	}, nil
}
