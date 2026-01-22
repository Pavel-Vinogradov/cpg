package config

import (
	"gitlab.mk-dev.ru/pkg-go/services"
	"gitlab.mk-dev.ru/service/cpg-service/internal/interfaces/clients"
)

type (
	ClientService struct {
		*clients.BorrowerClient
	}
)

func NewClientService(viper *services.ViperService) *ServiceChainMember {
	borrowerClient := clients.NewBorrowerClient(viper.GetString("HOST_BORROWER_SRV"))
	return &ServiceChainMember{&ClientService{
		borrowerClient,
	}}
}

func (s *ClientService) setupMember(_ *Services) (err error) {
	return nil
}

func (s *ClientService) appendMemberToServices(services *Services) {
	services.ClientServices = s
}

func (s *ClientService) Health() error {
	return nil
}
