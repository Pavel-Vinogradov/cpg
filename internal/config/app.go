package config

import (
	"context"
	"fmt"
	"time"

	"gitlab.mk-dev.ru/pkg-go/audit"
	"gitlab.mk-dev.ru/pkg-go/middlewares"
	"gitlab.mk-dev.ru/pkg-go/services"
	"gitlab.mk-dev.ru/pkg-go/types"
	"gitlab.mk-dev.ru/pkg-go/utils"
	authcontracts "gitlab.mk-dev.ru/service/cpg-service/internal/domain/contracts/auth"
	websocketcontracts "gitlab.mk-dev.ru/service/cpg-service/internal/domain/contracts/websocket"
)

const (
	SERVICE_NAME = "cpg_service"
)

type (
	AppConfig struct {
		Audit              *audit.Config              `mapstructure:"audit"`
		Prometheus         *services.PrometheusConfig `mapstructure:"prometheus"`
		RabbitMQ           *services.RabbitMQConfig   `mapstructure:"rabbitmq"`
		Websocket          *services.WebsocketConfig  `mapstructure:"websocket"`
		Redis              *services.RedisConfig      `mapstructure:"redis"`
		GrpcServer         *GrpcConfig                `mapstructure:"grpc_server"`
		BorrowerGrpcClient *BorrowerGrpcConfig        `mapstructure:"borrower_grpc"`
		CircuitBreaker     *CircuitBreakerConfig      `mapstructure:"circuit_breaker"`
		PostgresConfig     *PostgresConfig            `mapstructure:"postgres"`
		Providers          *ProviderConfig            `mapstructure:"providers"`
	}
	AppService struct {
		Config AppConfig
	}
	UseCases struct {
		Auth      authcontracts.UseCase
		Websocket websocketcontracts.UseCase
	}
	Subscriber interface {
		Subscribe() error
	}
	Scheduler interface {
		ExecuteJob(ctx context.Context, t types.Type, shard string) error
	}

	AppServiceError string

	ConnectionSettings struct {
		Timeout  time.Duration `mapstructure:"timeout"`
		Attempts int           `mapstructure:"attempts"`
	}
	ResponseSettings struct {
		Timeout time.Duration `mapstructure:"timeout"`
	}
	Middlewares struct {
		Cors     middlewares.CorsMiddleware
		Keycloak middlewares.KeycloakMiddleware
	}
)

func NewAppService() *ServiceChainMember {
	return &ServiceChainMember{&AppService{}}
}

func (a *AppService) setupMember(s *Services) (err error) {
	if err = utils.MergeConfig(&a.Config); err != nil {
		return AppServiceError(err.Error())
	}

	return nil
}

func (a *AppService) appendMemberToServices(s *Services) {
	s.App = a
}

func (a *AppService) Health() error {
	return nil
}

func (str AppServiceError) Error() string {
	return fmt.Sprintf("app service error: %s", string(str))
}
