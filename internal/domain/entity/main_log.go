package entity

import (
	"encoding/json"
	"time"
)

// MainLog  main_logs table
type MainLog struct {
	tableName struct{} `pg:"main_logs"`

	ID                  int32           `pg:"id,pk"`
	LoanApplicationUUID string          `pg:"loan_application_uuid"`
	BorrowerUUID        string          `pg:"borrower_uuid"`
	ProviderID          int32           `pg:"provider_id"`
	Status              StatusLogsEnum  `pg:"status"`
	StartAt             time.Time       `pg:"start_at"`
	EndAt               time.Time       `pg:"end_at"`
	TimeSpent           float64         `pg:"time_spent"`
	Details             json.RawMessage `pg:"details,type:jsonb"`
	Timestamps
	// Relations
	Provider *Provider `pg:"fk:provider_id"`
}
