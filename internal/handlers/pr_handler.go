package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/MichaelBaybakov/pr-reviewer-service/internal/domain"
	"github.com/MichaelBaybakov/pr-reviewer-service/internal/logger"
	"github.com/MichaelBaybakov/pr-reviewer-service/internal/service"
)

type PRHandler struct {
	prService *service.PullRequestService
}

func NewPRHandler(prService *service.PullRequestService) *PRHandler {
	return &PRHandler{
		prService: prService,
	}
}

func (h *PRHandler) CreatePR(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PullRequestID   string `json:"pull_request_id"`
		PullRequestName string `json:"pull_request_name"`
		AuthorID        string `json:"author_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Log.Error("CreatePR decode error", "error", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	pr := &domain.PullRequest{
		PullRequestID:   req.PullRequestID,
		PullRequestName: req.PullRequestName,
		AuthorID:        req.AuthorID,
	}

	if err := h.prService.CreatePR(r.Context(), pr); err != nil {
		http.Error(w, err.Error(), http.StatusConflict) // Какая тут ошибка, уточнить?
		return
	}

	resp := map[string]interface{}{"pr": pr}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(resp)
}

func (h *PRHandler) MergerPR(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PullRequestID string `json:"pull_request_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Log.Error("MergerPR decode error", "error", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	pr, err := h.prService.MergePR(r.Context(), req.PullRequestID)
	if err != nil {
		if err == service.ErrPRNotFound {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"error": map[string]string{
					"code":    "NOT_FOUND",
					"message": "PR not found",
				},
			})
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	resp := map[string]interface{}{"pr": pr}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (h *PRHandler) ReassignReviewer(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PullRequestID string `json:"pull_request_id"`
		OldUserID     string `json:"old_user_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Log.Error("ReassignReviewer decode error", "error", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	pr, newReviewer, err := h.prService.ReassignReviewer(r.Context(), req.PullRequestID, req.OldUserID)
	if err != nil {
		var msg, code string
		switch err {
		case service.ErrPRNotFound:
			code, msg = "NOT_FOUND", "PR or User not found"
		case service.ErrPRMerged:
			code, msg = "PR_MERGED", "cannot reassing on merged PR"
		case service.ErrReviewerNotAssigned:
			code, msg = "NOT_ASSIGNED", "reviewer is not assigned to this PR"
		case service.ErrNoCandidate:
			code, msg = "NO_CANDIDATE", "no active replacement candidate in team"
		default:
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusConflict)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error": map[string]string{
				"code": code,
				"msg":  msg,
			},
		})
		return

	}
	resp := map[string]interface{}{
		"pr":          pr,
		"replaced_by": newReviewer,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (h *PRHandler) GetStats(w http.ResponseWriter, r *http.Request) {

	// Получаем статистику по PR
	stats, err := h.prService.GetStats(r.Context())
	if err != nil {
		http.Error(w, "failed to get PR stats: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	// Кодируем в JSON и пишем в ответ
	if err := json.NewEncoder(w).Encode(stats); err != nil {
		http.Error(w, "failed to encode response: "+err.Error(), http.StatusInternalServerError)
		return
	}
}
