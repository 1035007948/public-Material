package models

import "time"

type CommunityQuota struct {
	ID                 int64     `json:"id"`
	QuotaCode          string    `json:"quota_code"`
	QuotaName          string    `json:"quota_name"`
	Status             string    `json:"status"`
	ResponsiblePerson  string    `json:"responsible_person"`
	CommunityName      string    `json:"community_name"`
	CommunityLevel     string    `json:"community_level"`
	BatchID            int64     `json:"batch_id"`
	AllocatedQuantity  int       `json:"allocated_quantity"`
	ReceivedQuantity   int       `json:"received_quantity"`
	DemandLevel        int       `json:"demand_level"`
	HistoricalDifference float64 `json:"historical_difference"`
	SuggestedQuantity  int       `json:"suggested_quantity"`
	IsOverIssued       bool      `json:"is_over_issued"`
	RelatedBatchID     int64     `json:"related_batch_id"`
	Remark             string    `json:"remark"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

const (
	QuotaStatusDraft      = "draft"
	QuotaStatusPending    = "pending_review"
	QuotaStatusAllocated  = "allocated"
	QuotaStatusCompleted  = "completed"
	QuotaStatusArchived   = "archived"
	QuotaStatusRejected   = "rejected"
)

const (
	CommunityLevelA = "A"
	CommunityLevelB = "B"
	CommunityLevelC = "C"
)
