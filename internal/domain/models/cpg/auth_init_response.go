package cpg

import (
	"encoding/json"
	"gitlab.mk-dev.ru/pkg-go/audit"
	"gitlab.mk-dev.ru/service/cpg-service/internal/domain/contracts/provider"
)

type AuthInitResponse struct {
	Url string `json:"url"`
}

func (r *AuthInitResponse) DecodeData(data []byte) {
	err := json.Unmarshal(data, r)
	if err != nil {
		audit.Errorf("Error to decode data to struct=%v", err)
		return
	}
}

func (r *AuthInitResponse) GetResponse() provider.ResponseInterface {
	return r
}
