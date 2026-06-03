package models

import "time"

type ExceptionEvent struct {
	ID               int64     `json:"id"`
	EventCode        string    `json:"event_code"`
	EventName        string    `json:"event_name"`
	Status           string    `json:"status"`
	EventType        string    `json:"event_type"`
	Severity         string    `json:"severity"`
	EntityType       string    `json:"entity_type"`
	EntityID         int64     `json:"entity_id"`
	TriggerField     string    `json:"trigger_field"`
	TriggerValue     string    `json:"trigger_value"`
	ThresholdValue   float64   `json:"threshold_value"`
	Handler          string    `json:"handler"`
	HandleDeadline   string    `json:"handle_deadline"`
	HandleTime       string    `json:"handle_time"`
	HandleResult     string    `json:"handle_result"`
	ResponsiblePerson string   `json:"responsible_person"`
	RelatedBatchID   int64     `json:"related_batch_id"`
	Remark           string    `json:"remark"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

const (
	ExceptionStatusPending   = "pending"
	ExceptionStatusHandling  = "handling"
	ExceptionStatusResolved  = "resolved"
	ExceptionStatusIgnored   = "ignored"
)

const (
	ExceptionSeverityLow    = "low"
	ExceptionSeverityMedium = "medium"
	ExceptionSeverityHigh   = "high"
)

const (
	EventTypeQuotaOverIssue    = "quota_over_issue"
	EventTypeAccuracyLow       = "accuracy_low"
	EventTypeBatchMixed        = "batch_mixed"
	EventTypeReceiptIncomplete = "receipt_incomplete"
	EventTypeExpiryWarning     = "expiry_warning"
)
