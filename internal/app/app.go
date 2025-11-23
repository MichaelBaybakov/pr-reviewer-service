// Логика инициализации и запуска приложения
package app

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/MichaelBaybakov/pr-reviewer-service/internal/handlers"
	"github.com/MichaelBaybakov/pr-reviewer-service/internal/logger"
	"github.com/MichaelBaybakov/pr-reviewer-service/internal/repository"
	"github.com/MichaelBaybakov/pr-reviewer-service/internal/router"
	"github.com/MichaelBaybakov/pr-reviewer-service/internal/service"
)

func Run() {

	// Инциализация логгера и БД
	logger.Init()

	db := initDB()

	userReposit := repository.NewUserRepository(db)
	teamReposit := repository.NewTeamRepository(db)
	prReposit := repository.NewPullRequestRepository(db)

	userServ := service.NewUserService(userReposit)
	teamServ := service.NewTeamService(teamReposit, userReposit)
	prServ := service.NewPullRequestService(prReposit, userReposit)

	userHandl := handlers.NewUserHandler(userServ, prServ)
	teamHandl := handlers.NewTeamHandler(teamServ)
	prHandl := handlers.NewPRHandler(prServ)

	// Создаем новый роутер
	r := router.NewRouter(userHandl, teamHandl, prHandl /*nil*/)

	// Читаем порт из env
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	address := fmt.Sprintf(":%s", port)
	logger.Log.Info("Start server", "address", address)

	if err := http.ListenAndServe(address, r); err != nil {
		logger.Log.Error("Server failed", "error", err)
		log.Fatal(err)
	}
}

func initDB() *sql.DB {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:misha@localhost:5432/prdb?sslmode=disable"
	}

	// Создаем соединине с БД
	db, err := sql.Open("pgx", dbURL)
	if err != nil {
		logger.Log.Error("failed to open db", "error", err)
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)

	defer cancel()

	// Проверка соединиения
	if err := db.PingContext(ctx); err != nil {
		logger.Log.Error("failed to ping db", "error", err)
		log.Fatal(err)
	}

	// Запуск миграций
	if err := runMigrate(db); err != nil {
		logger.Log.Error("failed to run migrate", "error", err)
		log.Fatal(err)
	}
	logger.Log.Info("migration db completed")

	return db
}

func runMigrate(db *sql.DB) error {
	tables := []string{
		"./migrations/001_create_team.sql",
		"./migrations/002_create_users.sql",
		"./migrations/003_create_pull_requests.sql",
	}
	ctx := context.Background()

	for _, t := range tables {
		pgByte, err := os.ReadFile(t)
		if err != nil {
			return fmt.Errorf("read migrations %s: %w", t, err)
		}
		if _, err := db.ExecContext(ctx, string(pgByte)); err != nil {
			return fmt.Errorf("exec migrations %s: %w", t, err)
		}
	}
	return nil
}
