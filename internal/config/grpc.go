package config

import (
	"errors"
	"fmt"
	"google.golang.org/grpc"

	"gitlab.mk-dev.ru/pkg-go/interceptors"
	"gitlab.mk-dev.ru/pkg-go/services"
)

type (
	GrpcServer struct {
		Config *GrpcConfig
		viper  *services.ViperService
		server *grpc.Server
	}
	GrpcConfig struct {
		ServerPort     int `mapstructure:"port"`
		RestServerPort int `mapstructure:"rest_port"`
		WebSocketPort  int `mapstructure:"websocket_port"`
	}
)

func NewGrpcServer(viper *services.ViperService) *ServiceChainMember {
	return &ServiceChainMember{&GrpcServer{Config: &GrpcConfig{}, viper: viper}}
}

func (s *GrpcServer) Health() error {
	if s.Server() == nil {
		return errors.New("grpc server is nil")
	}

	return nil
}

func (s *GrpcServer) setupMember(services *Services) error {
	s.Config.ServerPort = s.viper.GetInt("GRPC_SERVER_PORT")
	s.Config.RestServerPort = s.viper.GetInt("REST_API_SERVER_PORT")
	s.Config.WebSocketPort = s.viper.GetInt("WEBSOCKET_SERVER_PORT")

	s.server = grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			interceptors.TracingUnaryServerInterceptor(),
			interceptors.IdempotencyKeyUnaryServerInterceptor(),
		),
	)

	return nil
}

func (s *GrpcServer) appendMemberToServices(services *Services) {
	services.GrpcServer = s
}

func (s *GrpcServer) Address() string {
	return fmt.Sprintf(":%d", s.Config.ServerPort)
}

func (s *GrpcServer) ApiGatewayAddress() string {
	return fmt.Sprintf(":%d", s.Config.RestServerPort)
}

func (s *GrpcServer) WebsocketAddress() string {
	return fmt.Sprintf(":%d", s.Config.WebSocketPort)
}

func (s *GrpcServer) Server() *grpc.Server {
	return s.server
}
