// Работа с http запросами
package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/MichaelBaybakov/pr-reviewer-service/internal/domain"
	"github.com/MichaelBaybakov/pr-reviewer-service/internal/logger"
	"github.com/MichaelBaybakov/pr-reviewer-service/internal/service"
)

type TeamHandler struct {
	teamService *service.TeamService
}

// Создание хендлера
func NewTeamHandler(teamService *service.TeamService) *TeamHandler {
	return &TeamHandler{
		teamService: teamService,
	}
}

func (h *TeamHandler) AddTeam(w http.ResponseWriter, r *http.Request) {
	var req domain.Team
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Log.Error("add team decode error", "error", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := h.teamService.AddTeam(r.Context(), &req); err != nil {
		if err == service.ErrTeamExists {
			w.WriteHeader(http.StatusBadRequest)
			// Ошибка команда уже существует
			json.NewEncoder(w).Encode(map[string]interface{}{
				"error": map[string]string{
					"code":    "TEAM_EXISTS",
					"message": "team_name already exists",
				},
			})
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	resp := map[string]interface{}{"team": req}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(resp)
}

func (h *TeamHandler) GetTeam(w http.ResponseWriter, r *http.Request) {
	tName := chi.URLParam(r, "team_name")
	if tName == "" {
		tName = r.URL.Query().Get("team_name")
	}
	if tName == "" {
		http.Error(w, "team_name required", http.StatusBadRequest)
		return
	}

	t, err := h.teamService.GetTeam(r.Context(), tName)
	if err != nil {
		if err == service.ErrTeamNotFound {
			w.WriteHeader(http.StatusNotFound)
			// Команда не найдена
			json.NewEncoder(w).Encode(map[string]interface{}{
				"error": map[string]string{
					"code":    "NOT_FOUND",
					"message": "team not found",
				},
			})
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(t)
}
