package handler

import (
	"context"
	cpgapiapi "gitlab.mk-dev.ru/go-proto/proto-cpg/pkg/go/cpgapi/auth"
	"gitlab.mk-dev.ru/pkg-go/audit"
	"gitlab.mk-dev.ru/pkg-go/request"
	authcontracts "gitlab.mk-dev.ru/service/cpg-service/internal/domain/contracts/auth"
	"gitlab.mk-dev.ru/service/cpg-service/internal/domain/types"
	"gitlab.mk-dev.ru/service/cpg-service/pkg/events"
	"strings"
)

const (
	AuthorizationKey = "Authorization"
)

type AuthHandler struct {
	useCase authcontracts.UseCase
	cpgapiapi.UnimplementedCpgServiceServer
	eventBroker *events.Broker
}

// NewAuthHandler - инстант обработчика GRPC запросов под авторизационные действия
func NewAuthHandler(useCase authcontracts.UseCase, eventBroker *events.Broker) *AuthHandler {
	return &AuthHandler{useCase: useCase, eventBroker: eventBroker}
}

// AuthInit - инициализация авторизации с получением адреса редиректа
func (h *AuthHandler) AuthInit(ctx context.Context, req *cpgapiapi.AuthInitRequest) (response *cpgapiapi.AuthInitResponse, err error) {
	defer audit.Defer()

	query, err := request.BindQuery(
		req,
		request.MetadataRule{
			"requestKey": "required",
		},
		request.ParamsRule{
			"borrowerUid":         "required,uuid4",
			"loanApplicationUuid": "required,uuid4",
			"provider":            "oneof=" + strings.Join(types.GetProviderList(), " "),
			"expires":             "number",
		},
	)

	if err != nil {
		audit.Errorf("error in validation and binding: %v", err)
		return nil, err
	}

	response, err = h.useCase.Init(ctx, query)

	if err != nil {
		audit.Errorf("error usecase init method: %v", err)
		return nil, err
	}

	return response, nil
}

// AuthToken Получение авторизационного токена для дальнейших запросов
func (h *AuthHandler) AuthToken(ctx context.Context, req *cpgapiapi.AuthTokenRequest) (response *cpgapiapi.AuthTokenResponse, err error) {
	defer audit.Defer()

	query, err := request.BindQuery(
		req,
		request.MetadataRule{
			"requestKey": "required",
		},
		request.ParamsRule{
			"borrowerUid":         "required,uuid4",
			"loanApplicationUuid": "required,uuid4",
			"provider":            "oneof=" + strings.Join(types.GetProviderList(), " "),
			"code":                "required,string",
		},
	)

	if err != nil {
		audit.Errorf("error in validation and binding: %v", err)
		return nil, err
	}

	response, err = h.useCase.TokenAuth(ctx, query)

	if err != nil {
		audit.Errorf("error usecase token method: %v", err)
		return nil, err
	}

	return response, nil
}

// AuthTokenRefresh обновление ранее полученного токена
func (h *AuthHandler) AuthTokenRefresh(ctx context.Context, req *cpgapiapi.AuthTokenRefreshRequest) (response *cpgapiapi.AuthTokenRefreshResponse, err error) {
	defer audit.Defer()

	query, err := request.BindQuery(
		req,
		request.MetadataRule{
			"requestKey": "required",
		},
		request.ParamsRule{
			"borrowerUid":         "required,uuid4",
			"loanApplicationUuid": "required,uuid4",
			"provider":            "oneof=" + strings.Join(types.GetProviderList(), " "),
			"refreshToken":        "required,string",
		},
	)

	if err != nil {
		audit.Errorf("error in validation and binding: %v", err)
		return nil, err
	}

	response, err = h.useCase.TokenRefresh(ctx, query)

	if err != nil {
		audit.Errorf("error usecase token method: %v", err)
		return nil, err
	}

	return response, nil
}

// UserInfo Получение информации о заемщике из сервиса ЦПГ-ЕСИА
func (h *AuthHandler) UserInfo(ctx context.Context, req *cpgapiapi.UserInfoRequest) (resp *cpgapiapi.UserInfoResponse, err error) {
	defer audit.Defer()
	resp = new(cpgapiapi.UserInfoResponse)

	audit.Infof("Start UserInfo handler request=%v", req)
	query, err := request.BindQuery(
		req,
		request.MetadataRule{
			"requestKey": "required",
		},
		request.ParamsRule{
			"borrowerUid":         "required,uuid4",
			"loanApplicationUuid": "required,uuid4",
			"provider":            "oneof=" + strings.Join(types.GetProviderList(), " "),
			"accessToken":         "required,string",
			"refreshToken":        "required,string",
		},
	)

	if err != nil {
		audit.Errorf("error in validation and binding: %v", err)
		return nil, err
	}

	response, err := h.useCase.Info(ctx, query)
	if err != nil {
		audit.Errorf("error usecase token method: %v", err)
		return nil, err
	}

	return response, nil
}
