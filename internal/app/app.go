package app

import (
	"fmt"
	"log/slog"

	grpcapp "github.com/drobyshevv/sso/internal/app/app"
	"github.com/drobyshevv/sso/internal/config"
	authservice "github.com/drobyshevv/sso/internal/services/auth"
	"github.com/drobyshevv/sso/internal/storage/postgres"
)

type App struct {
	GRPCSrv *grpcapp.App
	Storage *postgres.Storage
}

func New(log *slog.Logger, cfg *config.Config) *App {
	storage, err := postgres.NewStorage(cfg.DB)
	if err != nil {
		panic(fmt.Sprintf("failed to init storage: %v", err))
	}

	service := authservice.New(log, storage, storage, storage, cfg.TokenTTl)

	grpcApp := grpcapp.New(log, cfg.Grpc.Port, service)

	return &App{
		GRPCSrv: grpcApp,
		Storage: storage,
	}
}
