package entity

// ProviderTypeEnum represents the provider type enum
type ProviderTypeEnum string

const (
	ProviderTypeTinkoffID ProviderTypeEnum = "tinkoff_id"
	ProviderTypeGosuslugi ProviderTypeEnum = "gosuslugi"
	ProviderTypeMobileID  ProviderTypeEnum = "mobile_id"
	ProviderTypeCPG       ProviderTypeEnum = "cpg"
	ProviderTypeSMEV      ProviderTypeEnum = "smev"
)

// StatusLogsEnum represents the status logs enum
type StatusLogsEnum string

const (
	StatusInProgress   StatusLogsEnum = "in_progress"
	StatusSuccess      StatusLogsEnum = "success"
	StatusError        StatusLogsEnum = "error"
	StatusClientCancel StatusLogsEnum = "client_cancel"
	StatusSystemCancel StatusLogsEnum = "system_cancel"
)

// EventNameEnum represents the event name enum
type EventNameEnum string

const (
	EventClientCancelProcess EventNameEnum = "client_cancel_process"
	EventDropProviderProcess EventNameEnum = "drop_provider_process"
	EventSuccessAuthProcess  EventNameEnum = "success_auth_process"
	EventSuccessTokenProcess EventNameEnum = "success_token_process"
	EventFullDataProcess     EventNameEnum = "full_data_process"
	EventEnoughDataProcess   EventNameEnum = "enough_data_process"
)
