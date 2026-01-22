package repository

import (
	"context"
	"gitlab.mk-dev.ru/pkg-go/request"
	"gitlab.mk-dev.ru/service/cpg-service/internal/config"
	contracts "gitlab.mk-dev.ru/service/cpg-service/internal/domain/contracts/repository"
	"gitlab.mk-dev.ru/service/cpg-service/internal/domain/models/cpg"
	"gitlab.mk-dev.ru/service/cpg-service/internal/domain/types"
	"log"
)

type AuthRepository struct {
	*config.RepositoryService
}

func NewAuthRepository(r *config.RepositoryService) contracts.Repository {
	return &AuthRepository{r}
}

func (r *AuthRepository) GetUserInfo(ctx context.Context, provider types.Provider) error {
	//TODO implement me
	panic("implement me")
}

func (r *AuthRepository) GetProviderList(ctx context.Context) (providers []types.Provider, err error) {
	//TODO implement me
	panic("implement me")
}

func (r *AuthRepository) InitRequest(ctx context.Context, metadata *request.QueryMetadata, query *cpg.AuthInitRequest) (*cpg.AuthInitResponse, error) {
	providerType, err := types.FromString(query.Provider)
	if err != nil {
		return nil, err
	}

	pr, err := r.ProviderService.GetProvider(providerType)
	if err != nil {
		return nil, err
	}

	response, err := pr.GetRedirectAuthUrl(ctx, query.BorrowerUuid, query.LoanApplicationUuid, query.Expires)
	if err != nil {
		return nil, err
	}
	return response.GetResponse().(*cpg.AuthInitResponse), nil
}

func (r *AuthRepository) AuthTokenRequest(ctx context.Context, metadata *request.QueryMetadata, query *cpg.AuthTokenRequest) (*cpg.AuthTokenResponse, error) {
	providerType, err := types.FromString(query.Provider)
	log.Println("Provider type", providerType)
	if err != nil {
		return nil, err
	}

	pr, err := r.ProviderService.GetProvider(providerType)
	log.Println("Provider", pr)
	if err != nil {
		return nil, err
	}

	log.Println("Request token", query)
	response, err := pr.GetAuthToken(ctx, query.Code)
	if err != nil {
		return nil, err
	}

	return response.GetResponse().(*cpg.AuthTokenResponse), nil
}

func (r *AuthRepository) AuthTokenRefreshRequest(ctx context.Context, metadata *request.QueryMetadata, query *cpg.AuthTokenRefreshRequest) (*cpg.AuthTokenResponse, error) {
	providerType, err := types.FromString(query.Provider)
	log.Println("Provider type", providerType)
	if err != nil {
		return nil, err
	}

	pr, err := r.ProviderService.GetProvider(providerType)
	log.Println("Provider", pr)
	if err != nil {
		return nil, err
	}

	log.Println("Request token", query)
	response, err := pr.GetAuthTokenRefresh(ctx, query.RefreshToken)
	if err != nil {
		return nil, err
	}

	return response.GetResponse().(*cpg.AuthTokenResponse), nil
}

func (r *AuthRepository) UserInfoRequest(ctx context.Context, metadata *request.QueryMetadata, query *cpg.UserInfoRequest) (*cpg.UserInfoResponse, error) {
	providerType, err := types.FromString(query.Provider)
	log.Println("Provider type", providerType)
	if err != nil {
		return nil, err
	}

	pr, err := r.ProviderService.GetProvider(providerType)
	log.Println("Provider", pr)
	if err != nil {
		return nil, err
	}

	response, err := pr.GetUserInfo(ctx, query.AccessToken)
	if err != nil {
		return nil, err
	}

	log.Println("Response from userINfo", *response.GetResponse().(*cpg.UserInfoResponse))
	return response.GetResponse().(*cpg.UserInfoResponse), nil
}
