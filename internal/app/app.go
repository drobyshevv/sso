package app

import (
	"log/slog"

	grpcapp "github.com/drobyshevv/sso/internal/app/app"
)

type App struct {
	GRPCSrv *grpcapp.App
}

func New(log *slog.Logger, grpcPort int) *App {

	grpcApp := grpcapp.New(log, grpcPort)

	return &App{
		GRPCSrv: grpcApp,
	}
}

func MustRun() {

}

func Run() {
	//Listenner
	//Grpc Serve
}

func Stop() {
	//Graseful stop
}
