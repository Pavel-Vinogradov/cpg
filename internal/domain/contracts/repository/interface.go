package repository

import (
	"context"
	"gitlab.mk-dev.ru/pkg-go/request"
	"gitlab.mk-dev.ru/service/cpg-service/internal/domain/models/cpg"
	"gitlab.mk-dev.ru/service/cpg-service/internal/domain/types"
)

// Далее идут интерфейсы разделения слоев CQRS
// Repository - интерфейс, который определяет методы для работы с сервисом - нижний слой доступа к данным
type Repository interface {
	Reader
	Writer
}

// Reader - интерфейс определяющий методы выборки данных
type Reader interface {
	GetUserInfo(ctx context.Context, provider types.Provider) error              // получеыние информации пользователя
	GetProviderList(ctx context.Context) (providers []types.Provider, err error) // получаем список провайдеров
}

type Writer interface {
	InitRequest(ctx context.Context, metadata *request.QueryMetadata, query *cpg.AuthInitRequest) (*cpg.AuthInitResponse, error)
	AuthTokenRequest(ctx context.Context, metadata *request.QueryMetadata, query *cpg.AuthTokenRequest) (*cpg.AuthTokenResponse, error)
	AuthTokenRefreshRequest(ctx context.Context, metadata *request.QueryMetadata, query *cpg.AuthTokenRefreshRequest) (*cpg.AuthTokenResponse, error)
	UserInfoRequest(ctx context.Context, metadata *request.QueryMetadata, query *cpg.UserInfoRequest) (*cpg.UserInfoResponse, error)
}

type MainLogsReader interface {
	GetMainLogs(ctx context.Context) error // загтовка для получения запросов ПДА
}

type MainLogsWriter interface {
	SaveMainLogs(ctx context.Context) error // сохранение запросов ПДА
}

type EventLogsReader interface {
	GetEventLogs(ctx context.Context) error // заготовка под выборку записей событий
}

type EventLogsWriter interface {
	SaveEventLogs(ctx context.Context) error // сохранение событий пользователя
}
