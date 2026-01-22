package cpg

import (
	"encoding/json"
	"gitlab.mk-dev.ru/pkg-go/audit"
	"gitlab.mk-dev.ru/service/cpg-service/internal/domain/contracts/provider"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

type Gender string

const (
	Male   Gender = "M"
	Female Gender = "F"
)

type (
	UserInfo struct {
		AccessToken  string            `json:"accessToken"`
		RefreshToken string            `json:"refreshToken"`
		UserInfo     *UserInfoResponse `json:"userInfo"`
	}

	UserInfoResponse struct {
		Sub  string `json:"sub"`
		Info Info   `json:"info"`
	}

	Info struct {
		Oid                 string           `json:"oid"`
		Uid                 string           `json:"uid"`
		FirstName           string           `json:"firstName"`
		LastName            string           `json:"lastName"`
		MiddleName          *string          `json:"middleName,omitempty"`
		Snils               string           `json:"snils,omitempty"`
		Inn                 string           `json:"inn,omitempty"`
		Gender              *Gender          `json:"gender,omitempty"`
		BirthDate           *string          `json:"birthDate,omitempty"`
		BirthPlace          *string          `json:"birthPlace,omitempty"`
		Email               *string          `json:"email,omitempty"`
		MobilePhone         *string          `json:"mobilePhone,omitempty"`
		RegistrationAddress *Address         `json:"registrationAddress,omitempty"`
		HomeAddress         *Address         `json:"homeAddress,omitempty"`
		TemporaryAddress    *Address         `json:"temporaryAddress,omitempty"`
		Trusted             bool             `json:"trusted"`
		Documents           []*UserDocuments `json:"documents,omitempty"`
		Scope               []string         `json:"scope"`
	}

	Address struct {
		AddressStr string `json:"addressStr"`
		Region     string `json:"region"`
		CountryId  string `json:"countryId"`
		House      string `json:"house"`
		ZipCode    string `json:"zipCode"`
		City       string `json:"city"`
		Street     string `json:"street"`
		FiasCode   string `json:"fiasCode"`
	}

	UserDocuments struct {
		Oid             string `json:"oid"`
		Id              int64  `json:"id"`
		ReceiptDocDate  string `json:"receiptDocDate"`
		ValidateDateDoc string `json:"validateDateDoc"`
		Relevance       string `json:"relevance"`
		Status          string `json:"status"`
		Type            string `json:"type"`
	}
)

func (r *UserInfoResponse) DecodeData(data []byte) {
	err := json.Unmarshal(data, r)
	if err != nil {
		audit.Errorf("Error to decode data to struct=%v", err)
		return
	}
}

func (r *UserInfoResponse) GetResponse() provider.ResponseInterface {
	return r
}

func (r *UserInfoResponse) ToProto(resp proto.Message) {
	data, err := json.Marshal(r)
	if err != nil {
		audit.Errorf("Error marshaling message: %v", err)
		return
	}

	err = protojson.Unmarshal(data, resp)
	if err != nil {
		audit.Errorf("Error marshaling message: %v", err)
		return
	}
}
