package config

import (
	"errors"
	"fmt"
	"gitlab.mk-dev.ru/pkg-go/audit"
	"gitlab.mk-dev.ru/pkg-go/services"
	"gitlab.mk-dev.ru/pkg-go/utils"
	"gitlab.mk-dev.ru/service/cpg-service/internal/domain/contracts/provider"
	"gitlab.mk-dev.ru/service/cpg-service/internal/domain/types"
	"gitlab.mk-dev.ru/service/cpg-service/pkg/providers"
)

type (
	// ProviderService
	ProviderService struct {
		*Repositories                        // общий сервис репозиторием
		viper         *services.ViperService // сервис для полуения енвов
		Config        *ProviderConfig
		providers     map[types.Provider]provider.ProviderInterface
	}

	ProviderConfig struct {
		List map[string]ProviderItemConfig `mapstructure:"list"`
	}

	ProviderItemConfig struct {
		Enabled bool           `mapstructure:"enabled"`
		Params  map[string]any `mapstructure:"params"`
	}
)

// NewProviderService - создаем сервис провайдер для работы с внешними источниками
func NewProviderService(v *services.ViperService, config *ProviderConfig) *ServiceChainMember {
	return &ServiceChainMember{serviceConfigurator: &ProviderService{
		viper:  v,
		Config: config,
	}}
}

// Health - проверка жизнидеятельности сервиса
// проверяем провайдеры добавленные в сервис
func (p *ProviderService) Health() error {
	if p.Config.List == nil || len(p.Config.List) == 0 {
		return errors.New("implemented providers count is empty, add min 1 provider")
	}

	return nil
}

// setupMember - создание собственно экземпляра
func (p *ProviderService) setupMember(_ *Services) error {
	p.providers = make(map[types.Provider]provider.ProviderInterface)
	for pName, item := range p.Config.List {
		if item.Enabled {
			pInstance, err := types.FromString(pName)
			if err != nil {
				audit.Errorf("Invalid provider: %s, %v", pName, err)
				continue
			}
			p.providers[pInstance] = p.makeProvider(pInstance, item.Params)
		}
	}
	return nil
}

// GetProvider - тянем нужный нам провайдер
func (p *ProviderService) GetProvider(pType types.Provider) (provider.ProviderInterface, error) {
	if prItem, ok := p.providers[pType]; ok {
		return prItem, nil
	}
	providerItem, _ := pType.ToString()
	return nil, errors.New(fmt.Sprintf("provider instance by: %s not initialized", providerItem))
}

// appendMemberToServices - добавлеине в цепочку сервисов
func (p *ProviderService) appendMemberToServices(s *Services) {
	s.ProviderService = p
}

// makeProvider - собираем инстанс провайдера по конфигу
func (p *ProviderService) makeProvider(provider types.Provider, config map[string]any) provider.ProviderInterface {
	switch provider {
	case types.PROVIDER_CPG:
		var cpgConfig providers.CpgProviderConfig
		err := utils.MapToObj(config, &cpgConfig)
		if err != nil {
			audit.Errorf("Invalid provider configure: %v, %v", provider, err)
			return nil
		}

		return providers.NewCpgProvider(&cpgConfig, provider)
	case types.PROVIDER_SMEV:
		var smevCfg providers.SmevProviderConfig
		err := utils.MapToObj(config, &smevCfg)
		if err != nil {
			audit.Errorf("Invalid provider configure: %v, %v", provider, err)
			return nil
		}

		return providers.NewSmevProviderService(&smevCfg, provider)
	default:
		return nil
	}
}
