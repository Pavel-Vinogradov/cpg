package types

import (
	"errors"
	"fmt"
	pbenum "gitlab.mk-dev.ru/go-proto/proto-cpg/pkg/go/enums"
	"strings"
)

type Provider pbenum.Provider

const (
	PROVIDER_UNDEFINED = Provider(pbenum.Provider_UNDEFINED)
	PROVIDER_CPG       = Provider(pbenum.Provider_CPG)
	PROVIDER_ESIA      = Provider(pbenum.Provider_ESIA)
	PROVIDER_SMEV      = Provider(pbenum.Provider_SMEV)
	PROVIDER_TBANK     = Provider(pbenum.Provider_T_BANK_ID)
)

// GetProviderList - олучаем список провайдеров доступных
func GetProviderList() []string {
	var pList = make([]string, 0, len(pbenum.Provider_name))

	for _, name := range pbenum.Provider_name {
		pList = append(pList, name)
	}

	return pList
}

// FromString - преобразует строку в Provider type
func FromString(s string) (Provider, error) {
	up := strings.ToUpper(s)
	if val, ok := pbenum.Provider_value[up]; ok {
		return Provider(val), nil
	}

	return PROVIDER_UNDEFINED, fmt.Errorf("unknown brand: %s", s)
}

// ToString - Метод возвращает строкове представление енама
func (p Provider) ToString() (string, error) {
	if value, ok := pbenum.Provider_name[int32(p)]; ok {
		return value, nil
	}

	return "", errors.New(fmt.Sprintf("Provider (%d) not found", p))
}
