package providers

import (
	"context"
	"gitlab.mk-dev.ru/service/cpg-service/internal/domain/contracts/provider"
	"gitlab.mk-dev.ru/service/cpg-service/internal/domain/types"
)

type (
	// SmevProviderService - основная структура сервиса
	SmevProviderService struct {
		config *SmevProviderConfig
	}

	// SmevProviderConfig - конфиг сервиса
	SmevProviderConfig struct {
		id           types.Provider
		ClientId     string `json:"client_id" mapstructure:"client_id"`
		ClientSecret string `json:"client_secret" mapstructure:"client_secret"`
	}
)

// NewSmevProviderService - создаем экземпляр провадйера СМЭВ
func NewSmevProviderService(cfg *SmevProviderConfig, id types.Provider) provider.ProviderInterface {
	service := &SmevProviderService{config: cfg}
	service.config.id = id

	return service
}

func (s *SmevProviderService) GetName(ctx context.Context) (string, error) {
	return s.config.id.ToString()
}

func (s *SmevProviderService) GetId(ctx context.Context) (types.Provider, error) {
	return s.config.id, nil
}

func (s *SmevProviderService) GetRedirectAuthUrl(ctx context.Context, borrowerUuid, loanApplicationUuid string, expires string) (provider.ResponseInterface, error) {
	//TODO implement me
	panic("implement me")
}

func (s *SmevProviderService) GetAuthToken(ctx context.Context, code string) (provider.ResponseInterface, error) {
	//TODO implement me
	panic("implement me")
}

// GetAuthTokenRefresh Обновление токена доступа
func (s *SmevProviderService) GetAuthTokenRefresh(ctx context.Context, accessToken string) (response provider.ResponseInterface, err error) {
	//TODO implement me
	panic("implement me")
}

func (s *SmevProviderService) GetUserInfo(ctx context.Context, accessToken string) (provider.ResponseInterface, error) {
	//TODO implement me
	panic("implement me")
}

func (s *SmevProviderService) MakeEndPoint(baseUrl string, path string, queryString *string) string {
	//TODO implement me
	panic("implement me")
}
