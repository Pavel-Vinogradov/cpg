package config

import (
	"github.com/afex/hystrix-go/hystrix"
)

const (
	CommandAuth            = "auth"
	CommandBorrower        = "borrower"
	CommandBorrowerClient  = "borrowerClient"
	CommandLoan            = "loan"
	CommandLoanApplication = "loanApplication"
)

type (
	CircuitBreakerConfig struct {
		Enabled bool                                 `mapstructure:"enabled"`
		List    map[string]*CircuitBreakerListConfig `mapstructure:"list"`
	}

	CircuitBreakerListConfig struct {
		Timeout                int `mapstructure:"timeout"`
		MaxConcurrentRequests  int `mapstructure:"max_concurrent_requests"`
		RequestVolumeThreshold int `mapstructure:"request_volume_threshold"`
		SleepWindow            int `mapstructure:"sleep_window"`
		ErrorPercentThreshold  int `mapstructure:"error_percent_threshold"`
	}
)

func ConfigureCircuitBreaker(config *CircuitBreakerConfig) {
	if !config.Enabled {
		return
	}

	defaultConfig, ok := config.List["default"]
	if !ok {
		return
	}
	// На текущий момент все конфигрурации одинаковые по всем сервисам
	commandConfig := hystrix.CommandConfig{
		Timeout:                defaultConfig.Timeout * 1000,         // Таймаут в миллисекундах 10 секунд
		MaxConcurrentRequests:  defaultConfig.MaxConcurrentRequests,  // Максимальное количество одновременных запросов
		RequestVolumeThreshold: defaultConfig.RequestVolumeThreshold, // Минимальное количество запросов для расчета статистики
		SleepWindow:            defaultConfig.SleepWindow * 1000,     // Время ожидания перед переходом в Half-Open (5 секунд)
		ErrorPercentThreshold:  defaultConfig.ErrorPercentThreshold,  // Процент ошибок, при котором цепь размыкается
	}
	hystrix.ConfigureCommand(CommandAuth, commandConfig)
	hystrix.ConfigureCommand(CommandBorrower, commandConfig)
	hystrix.ConfigureCommand(CommandBorrowerClient, commandConfig)
}
