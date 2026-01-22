package clients

import (
	"errors"
	"fmt"
	"net/url"

	"gitlab.mk-dev.ru/client-go/borrower"
	"gitlab.mk-dev.ru/pkg-go/audit"
)

type (
	BorrowerClient struct {
		client *borrower.Client
	}
)

var (
	borrowerIsEmpty = errors.New("borrower entity is nil")
)

// NewBorrowerClient внешний клиент сервиса borrower-srv
func NewBorrowerClient(baseUrl string) *BorrowerClient {
	realUrl, _ := url.Parse(baseUrl)
	if realUrl.Scheme == "" {
		baseUrl = fmt.Sprintf("http://%s", baseUrl)
	}
	audit.Infof("Borrower client url: %s", baseUrl)
	return &BorrowerClient{
		borrower.NewClient(baseUrl),
	}
}
