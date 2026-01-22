package repository

import (
	"context"
	"gitlab.mk-dev.ru/service/cpg-service/internal/config"
	contracts "gitlab.mk-dev.ru/service/cpg-service/internal/domain/contracts/repository"
)

type MainLogRepository struct {
	*config.RepositoryService
}

func NewMainLogRepository(r *config.RepositoryService) contracts.MainLogsReader {
	return &MainLogRepository{r}
}

func (r *MainLogRepository) GetMainLogs(ctx context.Context) error {
	//TODO implement me
	panic("implement me")
}
