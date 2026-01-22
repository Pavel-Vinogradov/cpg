package entity

import (
	"encoding/json"
	"time"
)

// EventLog  event_logs table
type EventLog struct {
	tableName struct{} `pg:"event_logs"`

	ID        int32           `pg:"id,pk"`
	MainLogID int32           `pg:"main_log_id"`
	EventName EventNameEnum   `pg:"event_name"`
	EventData json.RawMessage `pg:"event_data,type:jsonb"`
	CreatedAt time.Time       `pg:"created_at"`

	// Relations
	MainLog *MainLog `pg:"fk:main_log_id"`
}
