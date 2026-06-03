package models

import "time"

type RuleConfig struct {
	ID               int64     `json:"id"`
	RuleCode         string    `json:"rule_code"`
	RuleName         string    `json:"rule_name"`
	Status           string    `json:"status"`
	RuleType         string    `json:"rule_type"`
	RuleValue        string    `json:"rule_value"`
	Threshold        float64   `json:"threshold"`
	Description      string    `json:"description"`
	IsEnabled        bool      `json:"is_enabled"`
	ResponsiblePerson string   `json:"responsible_person"`
	Remark           string    `json:"remark"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

const (
	RuleStatusActive   = "active"
	RuleStatusInactive = "inactive"
)

const (
	RuleTypeQuotaOverIssue    = "quota_over_issue"
	RuleTypeAccuracyThreshold = "accuracy_threshold"
	RuleTypeExpiryWarning     = "expiry_warning"
	RuleTypeDemandWeight      = "demand_weight"
)
