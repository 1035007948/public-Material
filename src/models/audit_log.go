package models

import "time"

type AuditLog struct {
	ID          int64     `json:"id"`
	LogCode     string    `json:"log_code"`
	ActionType  string    `json:"action_type"`
	EntityType  string    `json:"entity_type"`
	EntityID    int64     `json:"entity_id"`
	EntityCode  string    `json:"entity_code"`
	Operator    string    `json:"operator"`
	OperateTime string    `json:"operate_time"`
	OldValue    string    `json:"old_value"`
	NewValue    string    `json:"new_value"`
	IPAddress   string    `json:"ip_address"`
	UserAgent   string    `json:"user_agent"`
	Remark      string    `json:"remark"`
	CreatedAt   time.Time `json:"created_at"`
}

const (
	ActionTypeCreate   = "create"
	ActionTypeUpdate   = "update"
	ActionTypeDelete   = "delete"
	ActionTypeStatus   = "status_change"
	ActionTypeImport   = "import"
	ActionTypeExport   = "export"
	ActionTypeCalculate = "calculate"
)
