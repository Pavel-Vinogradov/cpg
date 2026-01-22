package entity

import (
	"time"
)

// Permission permissions table
type Permission struct {
	tableName struct{} `pg:"permissions"`

	ID                  int32     `pg:"id,pk"`
	LoanApplicationUUID string    `pg:"loan_application_uuid"`
	BorrowerUUID        string    `pg:"borrower_uuid"`
	ProviderID          int32     `pg:"provider_id"`
	StartAt             time.Time `pg:"start_at"`
	EndAt               time.Time `pg:"end_at"`
	Permission          string    `pg:"permission"`
	Purposes            string    `pg:"purposes"`
	IsActive            *bool     `pg:"is_active"`
	Timestamps
	// Relations
	Provider *Provider `pg:"fk:provider_id"`
}
