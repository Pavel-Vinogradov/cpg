package config

import (
	"errors"

	"gitlab.mk-dev.ru/pkg-go/audit"
	pgwrapper "gitlab.mk-dev.ru/pkg-go/go-pg-wrapper/pkg"
	"gitlab.mk-dev.ru/pkg-go/services"
)

type (
	Services struct {
		App                *AppService
		GrpcServer         *GrpcServer
		BorrowerGrpcClient *BorrowerGrpcClient
		Repository         *RepositoryService
		Broker             *BrokerService
		Registry           *RegistryService
		Logger             *services.LoggerService
		Viper              *services.ViperService
		Redis              *services.RedisService
		RabbitMQ           *services.RabbitMQService
		Websocket          *services.WebsocketService
		Validate           *services.ValidateService
		ClientServices     *ClientService
		Warnings           []string
		PGWrapper          *pgwrapper.DBService
		ProviderService    *ProviderService
	}
	union struct {
		External *services.Services
		*Services
	}
	configurator[T members] struct {
		member T
		union  *union
	}
	members interface {
		*ServiceChainMember | *services.ServiceChainMember
	}
	serviceConfigurator interface {
		Health() error
		setupMember(s *Services) error
		appendMemberToServices(*Services)
	}
	ServiceChainMember struct {
		serviceConfigurator
	}
	memberHandler func()
)

// NewConfigurations implemented dependency injection through the chain of responsibility,
// the order of the arguments is important.
func NewConfigurations() (s *Services) {
	unions := newUnion()
	handlers := []memberHandler{
		func() { // an anonymous function is needed in order to be able to handle a panic
			runServiceChain([]configurator[*services.ServiceChainMember]{
				newServiceChainMember(services.NewViperService(), unions),
			}...)
		},
		func() {
			runServiceChain([]configurator[*ServiceChainMember]{
				newServiceChainMember(NewAppService(), unions),
			}...)
		},
		func() {
			runServiceChain([]configurator[*services.ServiceChainMember]{
				newServiceChainMember(services.NewValidateService(), unions),
				newServiceChainMember(services.NewLoggerService(unions.App.Config.Audit), unions),
				newServiceChainMember(services.NewRedisService(unions.App.Config.Redis), unions),
				newServiceChainMember(services.NewRabbitMQService(unions.App.Config.RabbitMQ), unions),
			}...)
		},
		func() {
			runServiceChain([]configurator[*ServiceChainMember]{
				newServiceChainMember(NewProviderService(unions.External.Viper, unions.App.Config.Providers), unions),
			}...)
		},
		func() {
			runServiceChain([]configurator[*ServiceChainMember]{
				newServiceChainMember(NewGrpcServer(unions.External.Viper), unions),
				newServiceChainMember(NewBorrowerGrpcClient(unions.External.Viper, unions.App.Config.BorrowerGrpcClient), unions),
				newServiceChainMember(NewRegistryService(unions.External.Redis), unions),
				newServiceChainMember(NewRepositoryService(
					unions.External.RabbitMQ,
					unions.PGWrapper,
					unions.ProviderService,
				), unions),
				newServiceChainMember(NewBrokerService(), unions),
				newServiceChainMember(NewClientService(unions.External.Viper), unions),
				newServiceChainMember(NewPostgresService(unions.External.Viper), unions),
			}...)
		},
		func() {
			runServiceChain([]configurator[*services.ServiceChainMember]{
				// подклюяение вебсокет сервис хандлера (по пусти публикатора)
				newServiceChainMember(services.NewWebsocketService(unions.External.Viper, unions.App.Config.Websocket), unions),
			}...)
		},
	}

	return unions.withServicesChainHandler(handlers...)
}

// newUnion constructor create an object with combined internal and external services
func newUnion() *union {
	return &union{
		Services: &Services{},
		External: &services.Services{},
	}
}

// newServiceChainMember is a constructor allowing interface serviceConfigurator methods to be executed.
func newServiceChainMember[T members](m T, u *union) configurator[T] {
	return configurator[T]{
		member: m,
		union:  u,
	}
}

func (u union) withServicesChainHandler(handlers ...memberHandler) *Services {
	defer func() { // prevent panic trace
		if r := recover(); r != nil {
			//audit.NewLogrusWriter().Fatal("error while execute one of handlers in servicesChain ", r)
			audit.Errorf("error while execute one of handlers in servicesChai=%v", r)
		}
	}()

	for _, handler := range handlers {
		handler()
	}

	u.Logger = u.External.Logger
	u.Viper = u.External.Viper
	u.Redis = u.External.Redis
	u.RabbitMQ = u.External.RabbitMQ
	u.Validate = u.External.Validate
	u.Websocket = u.External.Websocket

	return u.Services
}

// runServiceChain service chain handler, calls the service members and assigns the object to the corresponding
// type of services, in case of errors, writes them to an array for subsequent output to health check response.
// Critical error types will be handled in the withServicesChainHandler
func runServiceChain[T members](members ...configurator[T]) {
	for _, m := range members {
		var err error

		switch link := any(m.member).(type) {
		case *ServiceChainMember:
			err = link.setupMember(m.union.Services)

			link.appendMemberToServices(m.union.Services)
		case *services.ServiceChainMember:
			err = link.SetupMember(m.union.External)

			link.AppendMemberToServices(m.union.External)
		}
		if err != nil {
			// critical errors
			var viperServiceError services.ViperServiceError

			if errors.As(err, &viperServiceError) {
				panic(viperServiceError)
			}

			var bunServiceError services.BunServiceError

			if errors.As(err, &bunServiceError) {
				panic(bunServiceError)
			}

			m.union.Warnings = append(m.union.Warnings, err.Error())

			audit.Warn(err)
		}
	}
}
