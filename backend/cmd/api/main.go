package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"jobqueue/internal/config"
	"jobqueue/internal/handler"
	"jobqueue/internal/queue"
	"jobqueue/internal/redisclient"
	"jobqueue/internal/repository"
	"jobqueue/internal/service"
)

func main() {
	// Load .env file when present (ignored in Docker where env vars are injected).
	_ = godotenv.Load()

	cfg := config.Load()
	setupLogger(cfg.LogLevel)

	slog.Info("api starting", "port", cfg.ServerPort, "env", cfg.AppEnv)

	// --- Infrastructure ---
	rdb, err := redisclient.New(cfg.RedisURL, cfg.RedisPass, cfg.RedisDB)
	if err != nil {
		slog.Error("redis init failed", "error", err)
		os.Exit(1)
	}

	mqConn, err := queue.NewConnection(cfg.RabbitMQURL, cfg.RabbitMQMgmtURL)
	if err != nil {
		slog.Error("rabbitmq init failed", "error", err)
		os.Exit(1)
	}
	defer mqConn.Close()

	// --- Layers ---
	repo := repository.New(rdb)
	svc := service.New(repo, mqConn)
	jobH := handler.New(svc)
	healthH := handler.NewHealth(repo, mqConn)

	// --- Router ---
	mux := http.NewServeMux()

	// REST API routes using Go 1.22+ method-based pattern matching.
	mux.HandleFunc("POST /jobs", jobH.SubmitJob)
	mux.HandleFunc("GET /jobs/{id}", jobH.GetJob)
	mux.HandleFunc("GET /jobs", jobH.ListJobs)
	mux.HandleFunc("GET /queue/stats", jobH.QueueStats)
	mux.HandleFunc("GET /health", healthH.Health)

	// Static FileServer — Option A (Single Origin, CORS-free).
	// Blueprint §7, §13, Rules §8: WAJIB menyajikan frontend/ dari rute root.
	staticPath, err := filepath.Abs(cfg.StaticDir)
	if err != nil {
		slog.Error("failed to resolve static dir", "static_dir", cfg.StaticDir, "error", err)
		os.Exit(1)
	}
	slog.Info("serving static files", "path", staticPath)
	fs := http.FileServer(http.Dir(staticPath))
	mux.Handle("/", fs)

	// --- HTTP Server ---
	srv := &http.Server{
		Addr:         ":" + cfg.ServerPort,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown on SIGINT / SIGTERM.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		slog.Info("api listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	<-quit
	slog.Info("api shutdown signal received")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("graceful shutdown failed", "error", err)
	}
	slog.Info("api stopped")
}

func setupLogger(level string) {
	var l slog.Level
	switch level {
	case "debug":
		l = slog.LevelDebug
	case "warn":
		l = slog.LevelWarn
	case "error":
		l = slog.LevelError
	default:
		l = slog.LevelInfo
	}
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: l})))
}
