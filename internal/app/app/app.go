package grpcapp

import (
	"log/slog"

	"github.com/drobyshevv/sso/internal/grpc/auth"
	"google.golang.org/grpc"
)

type App struct {
	log  *slog.Logger
	grpc *grpc.Server
	port int
}

func New(log *slog.Logger, port int) *App {
	grpcServer := grpc.NewServer()

	auth.Register(grpcServer)

	return &App{
		log:  log,
		grpc: grpcServer,
		port: port,
	}
}
