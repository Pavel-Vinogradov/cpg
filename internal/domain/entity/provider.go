package entity

// Provider providers table
type Provider struct {
	tableName struct{} `pg:"providers"`

	ID           int32            `pg:"id,pk"`
	IsActive     *bool            `pg:"is_active"`
	ProviderCode ProviderTypeEnum `pg:"provider_code"`
	ProviderName *string          `pg:"provider_name"`
	Priority     int              `pg:"priority"`
	Timestamps
}
