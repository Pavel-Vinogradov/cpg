package config

import (
	mistakes "errors"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"gitlab.mk-dev.ru/pkg-go/audit"
	"gitlab.mk-dev.ru/pkg-go/interceptors"
	"gitlab.mk-dev.ru/pkg-go/services"
)

type (
	BorrowerGrpcClient struct {
		Config *BorrowerGrpcConfig
		viper  *services.ViperService
		client *grpc.ClientConn
		dial   []grpc.DialOption
	}
	BorrowerGrpcConfig struct {
		Enabled            bool                `mapstructure:"enabled"`
		BrandName          string              `mapstructure:"brand_name"`
		ClientApiDsn       string              `mapstructure:"client_api_dsn"`
		ConnectionSettings *ConnectionSettings `mapstructure:"connection_settings"`
	}
)

func NewBorrowerGrpcClient(viper *services.ViperService, config *BorrowerGrpcConfig) *ServiceChainMember {
	return &ServiceChainMember{&BorrowerGrpcClient{Config: config, viper: viper}}
}

func (g *BorrowerGrpcClient) Health() error {
	if g.client == nil {
		return mistakes.New("no connection to borrower grpc client")
	}

	return nil
}

func (g *BorrowerGrpcClient) setupMember(s *Services) error {
	if g.viper.IsSet("BORROWER_GRPC_ENABLED") {
		g.Config.Enabled = g.viper.GetBool("BORROWER_GRPC_ENABLED")
	}

	if g.viper.IsSet("BRAND_NAME") {
		g.Config.BrandName = g.viper.GetString("BRAND_NAME")
	}

	if g.viper.IsSet("BORROWER_GRPC_CLIENT_API_DSN") {
		g.Config.ClientApiDsn = g.viper.GetString("BORROWER_GRPC_CLIENT_API_DSN")
	}

	g.dial = []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithChainUnaryInterceptor(
			interceptors.TracingUnaryClientInterceptor(),
			interceptors.IdempotencyKeyUnaryClientInterceptor(),
		),
	}

	return nil
}

func (g *BorrowerGrpcClient) appendMemberToServices(s *Services) {
	s.BorrowerGrpcClient = g
}

func (g *BorrowerGrpcClient) Connect() error {
	for i := 0; i <= g.Config.ConnectionSettings.Attempts; i++ {
		client, err := grpc.NewClient(g.Config.ClientApiDsn, g.dial...)
		if err == nil {
			g.client = client

			return nil
		}

		duration := g.GetConnectionTimeout()
		audit.Errorf("reconnect after %s", duration.String())
		time.Sleep(duration)
	}

	return mistakes.New("could not connect to borrower grpc")
}

func (g *BorrowerGrpcClient) GetClient() *grpc.ClientConn {
	if err := g.Health(); err != nil {
		if err = g.Connect(); err != nil {
			return nil // Возвращаем nil, если не удалось восстановить соединение
		}
	}
	return g.client
}

func (g *BorrowerGrpcClient) GetConnectionTimeout() time.Duration {
	timeout := time.Second

	if g.Config != nil && g.Config.ConnectionSettings != nil {
		return max(timeout, g.Config.ConnectionSettings.Timeout)
	}

	return timeout
}
