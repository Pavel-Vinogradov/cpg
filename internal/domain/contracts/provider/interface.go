package provider

import (
	"context"
	providertype "gitlab.mk-dev.ru/service/cpg-service/internal/domain/types"
)

// ProviderInterface - интерфейс определяющий методы работы с внешним провайдером
type (
	ProviderInterface interface {
		// GetName - получить имя провайдера
		GetName(ctx context.Context) (string, error)
		// GetId - идентификатор провайдера
		GetId(ctx context.Context) (providertype.Provider, error)
		// GetRedirectAuthUrl - получаем ссылку на редирект
		GetRedirectAuthUrl(ctx context.Context, borrowerUuid, loanApplicationUuid string, expires string) (ResponseInterface, error)
		// GetAuthToken - получаем модель токена авторизации
		GetAuthToken(ctx context.Context, code string) (ResponseInterface, error)
		// GetAuthTokenRefresh Обновление токена доступа
		GetAuthTokenRefresh(ctx context.Context, refreshToken string) (ResponseInterface, error)
		// GetUserInfo - получить информацию пользователя
		GetUserInfo(ctx context.Context, accessToken string) (ResponseInterface, error)
		// MakeEndPoint - генерим ручку для запроса к внешнему сервису
		MakeEndPoint(baseUrl string, path string, queryString *string) string
	}

	Endpoint string

	ResponseInterface interface {
		GetResponse() ResponseInterface
		DecodeData(data []byte)
	}
)
