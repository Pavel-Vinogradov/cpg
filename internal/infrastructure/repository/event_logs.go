package repository

import (
	"context"
	"gitlab.mk-dev.ru/service/cpg-service/internal/config"
	contracts "gitlab.mk-dev.ru/service/cpg-service/internal/domain/contracts/repository"
)

type (
	EventLogRepository struct {
		*config.RepositoryService
	}
)

func NewEventLogRepository(r *config.RepositoryService) contracts.EventLogsReader {
	return &EventLogRepository{RepositoryService: r}
}

func (r *EventLogRepository) GetEventLogs(ctx context.Context) error {
	//TODO implement me
	panic("implement me")
}
