// usecase для реализацию бизнес логики сервиса ЦПГ (авторизация и прочее)
package auth

import (
	"context"
	"encoding/json"
	basicstruct "gitlab.mk-dev.ru/go-proto/proto-cpg/pkg/go/basic_struct"
	cpgapiapi "gitlab.mk-dev.ru/go-proto/proto-cpg/pkg/go/cpgapi/auth"
	"gitlab.mk-dev.ru/pkg-go/audit"
	"gitlab.mk-dev.ru/pkg-go/request"
	"gitlab.mk-dev.ru/pkg-go/utils"
	"gitlab.mk-dev.ru/service/cpg-service/internal/config"
	"gitlab.mk-dev.ru/service/cpg-service/internal/domain/models/cpg"
	"gitlab.mk-dev.ru/service/cpg-service/pkg/subscribers/events"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/types/known/timestamppb"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type UseCase struct {
	*config.Repositories
}

func NewUseCases(r *config.Repositories) *UseCase {
	return &UseCase{r}
}

func (u *UseCase) listener() {

}

// Init - инициализация авторизации с получением адреса редиректа
func (u *UseCase) Init(ctx context.Context, query *request.Query) (resp *cpgapiapi.AuthInitResponse, err error) {
	resp = new(cpgapiapi.AuthInitResponse)
	resp.Metadata = &basicstruct.BasicMetadata{
		RequestKey: query.Metadata.RequestKey,
	}
	var clientRequest cpg.AuthInitRequest
	err = utils.MapToObj(query.ParamsFilter.Params, &clientRequest)
	if err != nil {
		audit.Errorf("Error convert init request to client query: %v", err)
		resp.Error = &basicstruct.ErrorMessage{
			Message:     "Error convert init request to client query",
			Trace:       err.Error(),
			Code:        http.StatusBadRequest,
			ServiceName: config.SERVICE_NAME,
		}
		return resp, nil
	}
	expires, _ := strconv.Atoi(clientRequest.Expires)
	result, err := u.Repositories.Auth.InitRequest(ctx, &query.Metadata, &clientRequest)
	if err != nil {
		audit.Errorf("Error init request from repository: %v", err)
		resp.Error = &basicstruct.ErrorMessage{
			Message:     "Error init request from repository",
			Trace:       err.Error(),
			Code:        http.StatusInternalServerError,
			ServiceName: config.SERVICE_NAME,
		}
		return resp, nil
	}
	resp.Result = &cpgapiapi.AuthInitResult{
		BorrowerUuid: clientRequest.BorrowerUuid,
		Expires:      int64(expires),
		Url:          result.Url,
	}

	_ = u.EventDispatcher.Dispatch(&events.ServiceEvent{
		ServiceName: config.SERVICE_NAME,
		RequestType: "init",
		Data: struct {
			Query    *request.Query
			Response *cpgapiapi.AuthInitResponse
		}{
			Query:    query,
			Response: resp,
		},
	})

	return resp, nil
}

// TokenAuth Получение авторизационного токена для дальнейших запросов
func (u *UseCase) TokenAuth(ctx context.Context, query *request.Query) (resp *cpgapiapi.AuthTokenResponse, err error) {
	resp = new(cpgapiapi.AuthTokenResponse)

	var clientRequest cpg.AuthTokenRequest
	err = utils.MapToObj(query.ParamsFilter.Params, &clientRequest)
	if err != nil {
		audit.Errorf("Error convert token request to client query: %v", err)
		return nil, err
	}
	log.Println("Client request", clientRequest)
	result, err := u.Repositories.Auth.AuthTokenRequest(ctx, &query.Metadata, &clientRequest)
	if err != nil {
		audit.Errorf("Error token request from repository: %v", err)
		return nil, err
	}

	createdAt := time.Unix(result.CreatedAt, 0)

	resp.Result = &cpgapiapi.AuthTokenResult{
		AccessToken:  result.AccessToken,
		TokenType:    result.TokenType,
		ExpiresIn:    result.ExpiresIn,
		Expires:      timestamppb.New(createdAt.Add(time.Duration(result.ExpiresIn) * time.Second)),
		RefreshToken: *result.RefreshToken,
		Scopes:       strings.Split(result.Scope, " "),
		CreatedAt:    timestamppb.New(createdAt),
		IdToken:      result.IdToken,
	}

	resp.Metadata = &basicstruct.BasicMetadata{
		RequestKey: query.Metadata.RequestKey,
	}
	audit.Infof("Response token request=%v", result)
	return resp, nil
}

// TokenRefresh обновление ранее полученного токена
func (u *UseCase) TokenRefresh(ctx context.Context, query *request.Query) (resp *cpgapiapi.AuthTokenRefreshResponse, err error) {
	resp = new(cpgapiapi.AuthTokenRefreshResponse)

	var clientRequest cpg.AuthTokenRefreshRequest
	err = utils.MapToObj(query.ParamsFilter.Params, &clientRequest)
	if err != nil {
		audit.Errorf("Error convert token request to client query: %v", err)
		return nil, err
	}
	log.Println("Client request", clientRequest)
	result, err := u.Repositories.Auth.AuthTokenRefreshRequest(ctx, &query.Metadata, &clientRequest)
	if err != nil {
		audit.Errorf("Error token request from repository: %v", err)
		return nil, err
	}

	createdAt := time.Unix(result.CreatedAt, 0)

	resp.Result = &cpgapiapi.AuthTokenResult{
		AccessToken:  result.AccessToken,
		TokenType:    result.TokenType,
		ExpiresIn:    result.ExpiresIn,
		Expires:      timestamppb.New(createdAt.Add(time.Duration(result.ExpiresIn) * time.Second)),
		RefreshToken: *result.RefreshToken,
		Scopes:       strings.Split(result.Scope, " "),
		CreatedAt:    timestamppb.New(createdAt),
		IdToken:      result.IdToken,
	}

	resp.Metadata = &basicstruct.BasicMetadata{
		RequestKey: query.Metadata.RequestKey,
	}
	audit.Infof("Response token request refresh=%v", result)
	return resp, nil
}

// Info Получение информации о заемщике из сервиса ЦПГ-ЕСИА
func (u *UseCase) Info(ctx context.Context, query *request.Query) (resp *cpgapiapi.UserInfoResponse, err error) {
	resp = new(cpgapiapi.UserInfoResponse)
	audit.Infof("Start UserInfo usecase request=%v", query)
	resp.Metadata = &basicstruct.BasicMetadata{
		RequestKey: query.Metadata.RequestKey,
	}
	resp.Error = &basicstruct.ErrorMessage{
		Code: http.StatusOK,
	}

	var clientRequest cpg.UserInfoRequest
	err = utils.MapToObj(query.ParamsFilter.Params, &clientRequest)
	if err != nil {
		audit.Errorf("Error convert userinfo request to client query: %v", err)
		resp.Error.Trace = err.Error()
		resp.Error.Message = "Error convert userinfo request to client query"
		resp.Error.Code = http.StatusInternalServerError
		return resp, nil
	}
	resp.Result = &cpgapiapi.UserInfoResult{
		AccessToken:  clientRequest.AccessToken,
		RefreshToken: clientRequest.RefreshToken,
		UserInfo:     &cpgapiapi.UserInfo{},
	}
	log.Println("Client request", clientRequest)
	result, err := u.Repositories.Auth.UserInfoRequest(ctx, &query.Metadata, &clientRequest)
	if err != nil {
		audit.Errorf("Error token request from repository: %v", err)
		resp.Error.Trace = err.Error()
		resp.Error.Message = "Error token request from repository"
		resp.Error.Code = http.StatusInternalServerError
		return resp, nil
	}

	jsonData, _ := json.Marshal(result)
	log.Println("User info response", string(jsonData))

	var infoData = new(cpgapiapi.UserInfo)
	err = protojson.Unmarshal(jsonData, infoData)
	if err != nil {
		audit.Errorf("error to convert to proto=%v", err)
	}
	resp.Result.UserInfo = infoData

	return resp, nil
}
