package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"gitlab.mk-dev.ru/pkg-go/audit"
	"gitlab.mk-dev.ru/service/cpg-service/cmd/cli"
	"gitlab.mk-dev.ru/service/cpg-service/internal/config"
)

func main() {
	// initial configuration
	servicesConfig := config.NewConfigurations()
	if servicesConfig == nil {
		audit.Fatal("failed to init: check is app.yml valid")
	}

	// initial configuration circuit breaker
	config.ConfigureCircuitBreaker(servicesConfig.App.Config.CircuitBreaker)

	app, err := cli.NewApp(servicesConfig)
	if err != nil {
		audit.Fatalf("failed to init NewApp: %v", err)
	}

	if app.RabbitMQ.Config.Enabled {
		app.WithSubscribes()
	}

	defer func() {
		if app.RabbitMQ.Config.Enabled {
			if errs := app.Repository.RabbitMQ.Close(); errs != nil {
				audit.Error(errs)
			}
		}
	}()

	server := app.RegisterServiceServer()

	app.RunGrpc(server)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	// для генерации rest api - restapi/readme.md
	app.RunApi(ctx)

	quit := make(chan os.Signal)

	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM) // nolint

	<-quit

	audit.Info("shutting down server...")

	app.GrpcServer.
		Server().
		GracefulStop()

	audit.Info("server exiting")
}
