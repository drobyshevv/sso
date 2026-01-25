package app

import (
	"fmt"
	"log/slog"

	grpcapp "github.com/drobyshevv/sso/internal/app/app"
	"github.com/drobyshevv/sso/internal/config"
	"github.com/drobyshevv/sso/internal/storage/postgres"
)

type App struct {
	GRPCSrv *grpcapp.App
	Storage *postgres.Storage
}

func New(log *slog.Logger, grpcPort int, dbConfig config.DBConfig) *App {
	storage, err := postgres.NewStorage(dbConfig)
	if err != nil {
		panic(fmt.Sprintf("failed to init storage: %v", err))
	}
	grpcApp := grpcapp.New(log, grpcPort)

	return &App{
		GRPCSrv: grpcApp,
		Storage: storage,
	}
}
