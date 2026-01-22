package cli

import (
	"context"
	"flag"
	"gitlab.mk-dev.ru/service/cpg-service/internal/infrastructure/repository"
	"gitlab.mk-dev.ru/service/cpg-service/internal/infrastructure/service"
	eventshandler "gitlab.mk-dev.ru/service/cpg-service/pkg/subscribers/handler"
	"net"
	"net/http"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	cpgapiapi "gitlab.mk-dev.ru/go-proto/proto-cpg/pkg/go/cpgapi/auth"
	"gitlab.mk-dev.ru/pkg-go/audit"
	coregrpc "gitlab.mk-dev.ru/pkg-go/grpc"
	"gitlab.mk-dev.ru/pkg-go/grpc/gateway"
	"gitlab.mk-dev.ru/pkg-go/middlewares"
	"gitlab.mk-dev.ru/service/cpg-service/internal/application/auth"
	"gitlab.mk-dev.ru/service/cpg-service/internal/application/websocket"
	"gitlab.mk-dev.ru/service/cpg-service/internal/config"
	"gitlab.mk-dev.ru/service/cpg-service/internal/interfaces/grpc/handler"
	"gitlab.mk-dev.ru/service/cpg-service/pkg/events"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/reflection"
)

type (
	App struct {
		UseCases     *config.UseCases
		Subscribes   []config.Subscriber
		Middlewares  *config.Middlewares
		restDialOpts []grpc.DialOption
		EventBroker  *events.Broker
		*config.Services
	}
)

func NewApp(servicesConfig *config.Services) (_ *App, err error) {
	repositories := &config.Repositories{
		Registry:      servicesConfig.Registry,
		Broker:        servicesConfig.Broker,
		ClientService: servicesConfig.ClientServices,
		Auth:          repository.NewAuthRepository(servicesConfig.Repository),
		EntityRepository: config.EntityRepository{
			MainLogs: repository.NewMainLogRepository(
				servicesConfig.Repository,
			),
			EventLogs: repository.NewEventLogRepository(
				servicesConfig.Repository,
			),
			Auth: repository.NewAuthRepository(
				servicesConfig.Repository,
			),
		},
		DomainService: config.DomainService{
			MainLogs: service.NewMainLogsService(
				servicesConfig.Repository,
			),
			EventLogs: service.NewEventLogsService(
				servicesConfig.Repository,
			),
		},
	}

	err = servicesConfig.BorrowerGrpcClient.Connect()
	if err != nil {
		return nil, err
	}

	useCases := &config.UseCases{
		Auth:      auth.NewUseCases(repositories),
		Websocket: websocket.NewUseCases(servicesConfig.Websocket),
	}

	mws := &config.Middlewares{
		Cors: middlewares.CorsMiddleware{},
	}

	app := &App{
		UseCases:     useCases,
		Services:     servicesConfig,
		Middlewares:  mws,
		restDialOpts: []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())},
	}
	repositories.EventDispatcher = app.GetEventDispatcher()

	return app, nil
}

func (app *App) WithFlags() *App {
	flag.Parse()

	return app
}

// WithSubscribes подписывает на события, приходящие в rabbit consumer
func (app *App) WithSubscribes() *App {
	for _, v := range app.Subscribes {
		if err := v.Subscribe(); err != nil {
			audit.Error(err)
		}
	}

	return app
}

func (app *App) RegisterServiceServer() *grpc.Server {
	server := app.GrpcServer.Server()

	cpgapiapi.RegisterCpgServiceServer(server, handler.NewAuthHandler(app.UseCases.Auth, app.EventBroker))
	coregrpc.RegisterHealthServer(
		server,
		app.Services.GrpcServer,
	)

	reflection.Register(server)

	return server
}

// RegisterServerRestEndPoint start grpc-api-gateway listener
func (app *App) RegisterServerRestEndPoint(ctx context.Context, server *config.GrpcServer) (mux *runtime.ServeMux, err error) {
	defer audit.Defer()

	audit.Infof("restApi server start listening at %s", app.GrpcServer.ApiGatewayAddress())
	mux = runtime.NewServeMux(
		runtime.WithWriteContentLength(),
		runtime.WithErrorHandler(gateway.DefaultErrorHandlerFunc()),
		runtime.WithMiddlewares(
			app.Middlewares.Cors.CorsMiddleware,
		))

	if err = cpgapiapi.RegisterCpgServiceHandlerFromEndpoint(ctx, mux, server.Address(), app.restDialOpts); err != nil {
		audit.Errorf("failed register borrower grpc-api-gateway: %v", err)
		return nil, err
	}

	return mux, nil
}

func (app *App) RunGrpc(server *grpc.Server) {
	go func() {
		defer audit.Defer()

		listener, err := net.Listen("tcp", app.GrpcServer.Address())

		if err != nil {
			audit.Errorf("failed to listen: %v", err)
		}

		audit.Infof("grpc server listening at %v", listener.Addr())

		if err = server.Serve(listener); err != nil {
			audit.Errorf("failed to serve: %v", err)
		}
	}()
}

// RunApi запускает сервер restapi
func (app *App) RunApi(ctx context.Context) {
	go func() {
		serviceEndpointServer, err := app.RegisterServerRestEndPoint(ctx, app.GrpcServer)
		if err != nil {
			audit.Errorf("Error register endpoint rest sevices: %v", err)
		}

		if err := http.ListenAndServe(app.GrpcServer.ApiGatewayAddress(), serviceEndpointServer); err != nil {
			audit.Errorf("Error to start listener rest server: %v", err)
		}
	}()
}

// GetEventDispatcher возвращает сервис событийной модели
func (app *App) GetEventDispatcher() events.EventDispatcher {
	eventBroker := events.NewBroker()
	subscriberManager := events.NewSubscriberManager(eventBroker)

	// регистрируем модели событий
	subscriberManager.Register(eventshandler.NewLoggerSubscriber(app.Services.Repository.DB))
	subscriberManager.Start(context.Background())

	return events.NewEventDispatcher(eventBroker)
}
