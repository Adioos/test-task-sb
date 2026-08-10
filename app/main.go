package main

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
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

	srv := &http.Server{
		Addr:    ":" + cfg.AppPort,
		Handler: mux,
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Info("listening", "port", cfg.AppPort)
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			log.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	<-quit
	log.Info("shutting down")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Error("shutdown error", "error", err)
		os.Exit(1)
	}
	log.Info("server stopped")
}
