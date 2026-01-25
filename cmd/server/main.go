package main

import (
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/drobyshevv/sso/internal/app"
	"github.com/drobyshevv/sso/internal/config"
)

const (
	envLocal = "local"
	envDev   = "dev"
	envProd  = "prod"
)

func main() {
	cfg := config.MustLoad()

	log := setupLogger(cfg.Env)

	log.Info("startinf application", slog.String("config", cfg.Env))

	application := app.New(log, cfg.Grpc.Port, cfg.DB)

	go func() {
		if err := application.GRPCSrv.Run(); err != nil {
			log.Error("failed to run gRPC server", slog.String("error", err.Error()))
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)

	sign := <-stop
	log.Info("shutting down application",
		slog.String("signal", sign.String()),
		slog.String("time", time.Now().Format(time.RFC3339)))

	done := make(chan bool, 1)
	go func() {
		application.GRPCSrv.Stop()
		done <- true
	}()

	select {
	case <-done:
		log.Info("application shutdown completed")
	case <-time.After(30 * time.Second):
		log.Warn("graceful shutdown timeout exceeded, forcing exit")
	}

	log.Info("application stopped")
}

func setupLogger(env string) *slog.Logger {
	var log *slog.Logger

	switch env {
	case envLocal:
		log = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))

	case envDev:
		log = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))

	case envProd:
		log = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	}

	return log
}
