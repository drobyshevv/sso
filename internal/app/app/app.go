package grpcapp

import (
	"fmt"
	"log/slog"
	"net"

	authgrpc "github.com/drobyshevv/sso/internal/grpc/auth"
	"github.com/drobyshevv/sso/internal/storage/postgres"
	"google.golang.org/grpc"
)

type App struct {
	log        *slog.Logger
	gRPCServer *grpc.Server
	Storage    *postgres.Storage
	port       int
}

func New(log *slog.Logger, port int, authService authgrpc.Auth) *App {
	grpcServer := grpc.NewServer()

	authgrpc.RegisterServ(grpcServer, authService)

	return &App{
		log:        log,
		gRPCServer: grpcServer,
		port:       port,
	}
}

func (a *App) MustRun() {
	if err := a.Run(); err != nil {
		panic(err)
	}
}

func (a *App) Run() error {
	const op = "grpcapp.Run"

	log := a.log.With(
		slog.String("op", op),
		slog.Int("port", a.port),
	)

	l, err := net.Listen("tcp", fmt.Sprintf(":%d", a.port))
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	log.Info("grpc server is running", slog.String("addr", l.Addr().String()))

	if err := a.gRPCServer.Serve(l); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (a *App) Stop() {
	const op = "grpcapp.Stop"

	if a.gRPCServer != nil {
		a.gRPCServer.Stop()
	}

	if a.Storage != nil {
		if err := a.Storage.Close(); err != nil {
			fmt.Printf("failed to close storage: %v\n", err)
		}
	}
}
