package service

import (
	"context"
	"gitlab.mk-dev.ru/service/cpg-service/internal/config"
	contracts "gitlab.mk-dev.ru/service/cpg-service/internal/domain/contracts/repository"
)

type (
	EventLogsService struct {
		*config.RepositoryService
	}
)

func NewEventLogsService(s *config.RepositoryService) contracts.EventLogsWriter {
	return &EventLogsService{s}
}

func (s *EventLogsService) SaveEventLogs(ctx context.Context) error {
	//TODO implement me
	panic("implement me")
}
