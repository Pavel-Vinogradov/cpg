package config

import (
	"fmt"

	"github.com/shopspring/decimal"

	"gitlab.mk-dev.ru/pkg-go/expression"
	"gitlab.mk-dev.ru/pkg-go/services"
	"gitlab.mk-dev.ru/pkg-go/types"
)

type (
	RegistryService struct {
		TypeInteger   *expression.Registry[int]
		TypeInteger64 *expression.Registry[int64]
		TypeInteger32 *expression.Registry[int32]
		TypeString    *expression.Registry[string]
		TypeDecimal   *expression.Registry[decimal.Decimal]
		TypeFloat     *expression.Registry[float64]
		TypeMap       *expression.Registry[types.Map]
		TypeBool      *expression.Registry[bool]

		env RegistryEnv
	}
	RegistryEnv          map[string]any
	RegistryServiceError string
)

func NewRegistryService(redis *services.RedisService) *ServiceChainMember {
	s := &RegistryService{
		TypeInteger:   expression.NewRegistry[int](),
		TypeInteger64: expression.NewRegistry[int64](),
		TypeInteger32: expression.NewRegistry[int32](),
		TypeString:    expression.NewRegistry[string](),
		TypeDecimal:   expression.NewRegistry[decimal.Decimal](),
		TypeFloat:     expression.NewRegistry[float64](),
		TypeMap:       expression.NewRegistry[types.Map](),
		TypeBool:      expression.NewRegistry[bool](),
	}
	s.env = map[string]any{
		"Redis": redis.Client,
	}

	return &ServiceChainMember{s}
}

func (e RegistryServiceError) Error() string {
	return fmt.Sprintf("registry service error: %s", string(e))
}

func (s *RegistryService) setupMember(_ *Services) (err error) {
	return nil
}

func (s *RegistryService) appendMemberToServices(services *Services) {
	services.Registry = s
}

func (s *RegistryService) Health() error {
	return nil
}
