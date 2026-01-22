package config

import (
	pgwrapper "gitlab.mk-dev.ru/pkg-go/go-pg-wrapper/pkg"
	"gitlab.mk-dev.ru/pkg-go/services"
	"gitlab.mk-dev.ru/service/cpg-service/internal/domain/contracts/repository"
	"gitlab.mk-dev.ru/service/cpg-service/pkg/events"
)

type (
	Repositories struct {
		EntityRepository
		DomainService
		Auth            repository.Repository
		Redis           *services.RedisService
		Registry        *RegistryService
		Broker          *BrokerService
		ClientService   *ClientService
		EventDispatcher events.EventDispatcher
	}

	// EntityRepository - структура определяющая работу с выборкой из БД
	EntityRepository struct {
		MainLogs  repository.MainLogsReader
		EventLogs repository.EventLogsReader
		Auth      repository.Repository
	}

	DomainService struct {
		MainLogs  repository.MainLogsWriter
		EventLogs repository.EventLogsWriter
	}

	RepositoryService struct {
		RabbitMQ        *services.RabbitMQService
		Repositories    *Repositories
		DB              *pgwrapper.DBService
		ProviderService *ProviderService
	}
)

func NewRepositoryService(
	rabbit *services.RabbitMQService,
	db *pgwrapper.DBService,
	p *ProviderService,
) *ServiceChainMember {
	return &ServiceChainMember{&RepositoryService{
		RabbitMQ:        rabbit,
		DB:              db,
		ProviderService: p,
	}}
}

func (s *RepositoryService) setupMember(_ *Services) (err error) {
	return nil
}

func (s *RepositoryService) appendMemberToServices(services *Services) {
	services.Repository = s
}

func (s *RepositoryService) Health() error {
	return nil
}
