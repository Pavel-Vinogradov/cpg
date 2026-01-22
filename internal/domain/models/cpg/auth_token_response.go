package cpg

import (
	"encoding/json"
	"gitlab.mk-dev.ru/pkg-go/audit"
	"gitlab.mk-dev.ru/service/cpg-service/internal/domain/contracts/provider"
)

type AuthTokenResponse struct {
	AccessToken  string  `json:"access_token,omitempty"`
	TokenType    string  `json:"token_type"`
	ExpiresIn    int64   `json:"expires_in"`
	RefreshToken *string `json:"refresh_token,omitempty"`
	Scope        string  `json:"scope,omitempty"`
	CreatedAt    int64   `json:"created_at"` // timestamp
	IdToken      string  `json:"id_token"`
}

func (r *AuthTokenResponse) DecodeData(data []byte) {
	err := json.Unmarshal(data, r)
	if err != nil {
		audit.Errorf("Error to decode data to struct=%v", err)
		return
	}
}

func (r *AuthTokenResponse) GetResponse() provider.ResponseInterface {
	return r
}
