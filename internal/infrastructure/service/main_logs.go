package service

import (
	"context"
	"gitlab.mk-dev.ru/service/cpg-service/internal/config"
	contracts "gitlab.mk-dev.ru/service/cpg-service/internal/domain/contracts/repository"
)

type (
	MainLogsService struct {
		*config.RepositoryService
	}
)

func NewMainLogsService(s *config.RepositoryService) contracts.MainLogsWriter {
	return &MainLogsService{s}
}

func (s *MainLogsService) SaveMainLogs(ctx context.Context) error {
	//TODO implement me
	panic("implement me")
}
