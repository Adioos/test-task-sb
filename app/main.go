package main

import (
	"database/sql"
	"log/slog"
	"net/http"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	_ "github.com/Adioos/test-task-sb/docs"
	"github.com/Adioos/test-task-sb/internal/config"
	"github.com/Adioos/test-task-sb/internal/handler"
	"github.com/Adioos/test-task-sb/internal/repository"
	"github.com/Adioos/test-task-sb/internal/router"
)

// @title			Subscription Service API
// @version		1.0
// @description	API для учёта подписок пользователей на платные сервисы.
// @BasePath		/api
func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(log)

	cfg, err := config.Load()
	if err != nil {
		log.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	db, err := sql.Open("pgx", cfg.DBURL)
	if err != nil {
		log.Error("failed to open db", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		log.Error("failed to connect to db", "error", err)
		os.Exit(1)
	}

	subscriptionRepo := repository.NewSubscriptionPostgresRepository(db)
	subscriptionHandler := handler.NewSubscriptionHandler(subscriptionRepo, log)
	mux := router.New(subscriptionHandler, log)

	log.Info("listening", "port", cfg.AppPort)
	if err := http.ListenAndServe(":"+cfg.AppPort, mux); err != nil {
		log.Error("server stopped", "error", err)
		os.Exit(1)
	}
}
