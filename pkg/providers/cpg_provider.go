package providers

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
	"gitlab.mk-dev.ru/pkg-go/audit"
	"gitlab.mk-dev.ru/service/cpg-service/internal/domain/contracts/provider"
	"gitlab.mk-dev.ru/service/cpg-service/internal/domain/models/cpg"
	"gitlab.mk-dev.ru/service/cpg-service/internal/domain/types"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

type (
	// CpgProviderService - нистанс сервиса
	CpgProviderService struct {
		config     *CpgProviderConfig
		httpClient *http.Client
	}

	// CpgProviderConfig - полный набор параметров под провайдер
	CpgProviderConfig struct {
		id           types.Provider
		ClientId     string `json:"client_id" mapstructure:"client_id"`
		ClientSecret string `json:"client_secret" mapstructure:"client_secret"`
		RedirectUrl  string `json:"redirect_url" mapstructure:"redirect_url"`
		Expire       int32  `json:"expire" mapstructure:"expire"`
		Actions      string `json:"actions" mapstructure:"actions"`
		SysName      string `json:"sysname" mapstructure:"sysName"`
		Purposes     string `json:"purposes" mapstructure:"purposes"`
		Permissions  string `json:"permissions" mapstructure:"permissions"`
		ResponseType string `json:"response_type" mapstructure:"response_type"`
		Scopes       string `json:"scopes" mapstructure:"scopes"`
		GateUrl      string `json:"gate_url" mapstructure:"gate_url"`
	}
)

const (
	INIT_ENDPOINT     provider.Endpoint = "auth/authorize"
	TOKEN_ENDPOINT    provider.Endpoint = "auth/token"
	USERINFO_ENDPOINT provider.Endpoint = "auth/userinfo"
)

// NewCpgProvider - создаем сервис провайдер ЦПГ через шлюз ЕСИА
func NewCpgProvider(cfg *CpgProviderConfig, provider types.Provider) provider.ProviderInterface {
	service := &CpgProviderService{config: cfg, httpClient: &http.Client{}}
	service.config.id = provider

	return service
}

func (c *CpgProviderService) GetName(ctx context.Context) (string, error) {
	return c.config.id.ToString()
}

func (c *CpgProviderService) GetId(ctx context.Context) (types.Provider, error) {
	return c.config.id, nil
}

func (c *CpgProviderService) GetRedirectAuthUrl(ctx context.Context, borrowerUuid, loanApplicationUuid string, expires string) (response provider.ResponseInterface, err error) {
	expireInt, _ := strconv.Atoi(expires)
	if expireInt == 0 {
		expireInt = int(c.config.Expire)
	}

	redirectParams := url.Values{}
	redirectParams.Set("borrower_uuid", borrowerUuid)
	redirectParams.Set("loan_application_uuid", loanApplicationUuid)
	redirectUrl := fmt.Sprintf("%s?%s", c.config.RedirectUrl, redirectParams.Encode())

	params := url.Values{}
	params.Set("response_type", "code")
	params.Set("provider", "cpg_oauth")
	params.Set("client_id", c.config.ClientId)
	params.Set("redirect_uri", redirectUrl)
	params.Set("scope", c.config.Scopes)
	params.Set("state", uuid.New().String())
	params.Set("nonce", uuid.New().String())
	params.Set("permissions", c.config.Permissions)
	params.Set("sysname", c.config.SysName)
	params.Set("purposes", c.config.Purposes)
	params.Set("actions", c.config.Actions)
	params.Set("expire", strconv.Itoa(expireInt))

	encodedQuery := params.Encode()
	response = new(cpg.AuthInitResponse)
	response.DecodeData([]byte(`{"url": "` + c.MakeEndPoint(c.config.GateUrl, string(INIT_ENDPOINT), &encodedQuery) + `"}`))

	return response, nil
}

func (c *CpgProviderService) GetAuthToken(ctx context.Context, code string) (response provider.ResponseInterface, err error) {
	data := url.Values{}
	data.Set("grant_type", "authorization_code")
	data.Set("code", code)
	data.Set("redirect_uri", c.config.RedirectUrl)
	data.Set("client_id", c.config.ClientId)
	data.Set("client_secret", c.config.ClientSecret)

	req, err := http.NewRequestWithContext(ctx, "POST", c.MakeEndPoint(c.config.GateUrl, string(TOKEN_ENDPOINT), nil), strings.NewReader(data.Encode()))
	if err != nil {
		audit.Errorf("Error creating request: %v", err)
		return nil, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		audit.Errorf("Error sending request: %v", err)
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		audit.Errorf("Error read body response=%v", err)
		return nil, err
	}

	log.Println("Response fromCPG", string(body))

	response = new(cpg.AuthTokenResponse)
	response.DecodeData(body)

	return response, nil
}

// GetAuthTokenRefresh Обновление токена доступа
func (c *CpgProviderService) GetAuthTokenRefresh(ctx context.Context, refreshToken string) (response provider.ResponseInterface, err error) {
	data := url.Values{}
	data.Set("grant_type", "refresh_token")
	data.Set("refresh_token", refreshToken)
	data.Set("redirect_uri", c.config.RedirectUrl)
	data.Set("client_id", c.config.ClientId)
	data.Set("client_secret", c.config.ClientSecret)

	req, err := http.NewRequestWithContext(ctx, "POST", c.MakeEndPoint(c.config.GateUrl, string(TOKEN_ENDPOINT), nil), strings.NewReader(data.Encode()))
	if err != nil {
		audit.Errorf("Error creating request: %v", err)
		return nil, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		audit.Errorf("Error sending request: %v", err)
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		audit.Errorf("Error read body response=%v", err)
		return nil, err
	}

	log.Println("Response fromCPG", string(body))

	response = new(cpg.AuthTokenResponse)
	response.DecodeData(body)

	return response, nil
}

func (c *CpgProviderService) GetUserInfo(ctx context.Context, accessToken string) (response provider.ResponseInterface, err error) {
	req, err := http.NewRequestWithContext(ctx, "POST", c.MakeEndPoint(c.config.GateUrl, string(USERINFO_ENDPOINT), nil), nil)
	if err != nil {
		audit.Errorf("Error creating request: %v", err)
		return nil, err
	}
	req.Header.Add("Authorization", fmt.Sprintf("Bearer %s", accessToken))
	resp, err := c.httpClient.Do(req)
	if err != nil {
		audit.Errorf("Error sending request: %v", err)
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		audit.Errorf("Error read body response=%v", err)
		return nil, err
	}
	response = new(cpg.UserInfoResponse)
	response.DecodeData(body)

	jsonData, _ := json.Marshal(response)
	log.Println("user info data", string(jsonData))
	return response, nil
}

func (c *CpgProviderService) MakeEndPoint(baseUrl string, path string, queryString *string) string {
	if strings.HasSuffix(baseUrl, "/") {
		baseUrl = strings.TrimSuffix(baseUrl, "/")
	}

	if strings.HasPrefix(path, "/") {
		path = strings.TrimPrefix(path, "/")
	}

	queryUrl := fmt.Sprintf("%s/%s", baseUrl, path)
	if queryString != nil {
		queryUrl = fmt.Sprintf("%s/%s?%s", baseUrl, path, *queryString)
	}
	query, err := url.QueryUnescape(queryUrl)
	if err != nil {
		audit.Errorf("Error to unascaoe encoded url string=%v", err)
		return ""
	}

	return query
}
