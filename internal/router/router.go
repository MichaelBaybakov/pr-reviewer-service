package router

import (
	"net/http"

	"github.com/MichaelBaybakov/pr-reviewer-service/internal/handlers"
	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/chi/v5"
)

func NewRouter(userHandl *handlers.UserHandler, teamHandl *handlers.TeamHandler, prHandl *handlers.PRHandler) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)

	// Состояние сервера
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	// Эндпоинты для /users
	r.Route("/users", func(r chi.Router) {
		r.Post("/setIsActive", userHandl.SetIsActive)
		r.Get("/getReview", userHandl.GetReview)
	})

	// эндпоинты для /team
	r.Route("/team", func(r chi.Router) {
		r.Post("/add", teamHandl.AddTeam)
		r.Get("/get", teamHandl.GetTeam)
	})

	// эндпоинты для PR
	r.Route("/pullRequest", func(r chi.Router) {
		r.Post("/create", prHandl.CreatePR)
		r.Post("/merge", prHandl.MergerPR)
		r.Post("/reassign", prHandl.ReassignReviewer)
	})

	// эндпоинт статистики
	r.Route("/stats", func(r chi.Router) {
		r.Get("/assignments", prHandl.GetStats)
	})
	return r
}
