package auth

import (
	"context"
	cpgapiapi "gitlab.mk-dev.ru/go-proto/proto-cpg/pkg/go/cpgapi/auth"
	"gitlab.mk-dev.ru/pkg-go/request"
)

// UseCase - интерфейс, который определяет методы для работы с сервисом auth-provider.
type UseCase interface {
	PublicUseCase  // интерфейс публичных методов юзкейса
	PrivateUseCase // интерфейс приватных методов юзкейса
}

// PublicUseCase - публичные методы работы usecase слоя
type PublicUseCase interface {
	// Init - инициализация авторизации с получением адреса редиректа
	Init(ctx context.Context, query *request.Query) (*cpgapiapi.AuthInitResponse, error)
	// TokenAuth Получение авторизационного токена для дальнейших запросов
	TokenAuth(ctx context.Context, query *request.Query) (*cpgapiapi.AuthTokenResponse, error)
	// TokenRefresh обновление ранее полученного токена
	TokenRefresh(ctx context.Context, query *request.Query) (*cpgapiapi.AuthTokenRefreshResponse, error)
	// Info Получение информации о заемщике из сервиса ЦПГ-ЕСИА
	Info(ctx context.Context, query *request.Query) (*cpgapiapi.UserInfoResponse, error)
}

// PrivateUseCase - приватные/закрытые методы работы usecase слоя
type PrivateUseCase interface {
}
