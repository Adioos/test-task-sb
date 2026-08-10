package router

import (
	"log/slog"
	"net/http"
	"time"

	httpSwagger "github.com/swaggo/http-swagger/v2"

	"github.com/Adioos/test-task-sb/internal/handler"
	"github.com/Adioos/test-task-sb/internal/middleware"
)

func New(subscriptionHandler *handler.SubscriptionHandler, log *slog.Logger) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/swagger/index.html", http.StatusFound)
	})

	mux.HandleFunc("POST /api/subscriptions", subscriptionHandler.Create)
	mux.HandleFunc("GET /api/subscriptions", subscriptionHandler.List)
	mux.HandleFunc("GET /api/subscriptions/total", subscriptionHandler.Total)
	mux.HandleFunc("GET /api/subscriptions/{id}", subscriptionHandler.Get)
	mux.HandleFunc("PUT /api/subscriptions/{id}", subscriptionHandler.Update)
	mux.HandleFunc("DELETE /api/subscriptions/{id}", subscriptionHandler.Delete)

	mux.Handle("GET /swagger/", httpSwagger.WrapHandler)

	return withLogging(log, middleware.RateLimit(10, 20)(mux))
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func withLogging(log *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(rec, r)

		log.Info("http request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"duration", time.Since(start),
		)
	})
}
