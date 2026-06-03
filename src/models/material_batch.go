package models

import "time"

type MaterialBatch struct {
	ID               int64     `json:"id"`
	BatchCode        string    `json:"batch_code"`
	BatchName        string    `json:"batch_name"`
	Status           string    `json:"status"`
	ResponsiblePerson string   `json:"responsible_person"`
	BatchDate        string    `json:"batch_date"`
	TotalQuantity    int       `json:"total_quantity"`
	RemainingQuantity int      `json:"remaining_quantity"`
	ExpiryDate       string    `json:"expiry_date"`
	Source           string    `json:"source"`
	RelatedBatchID   int64     `json:"related_batch_id"`
	Remark           string    `json:"remark"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

const (
	BatchStatusDraft      = "draft"
	BatchStatusPending    = "pending_review"
	BatchStatusConfirmed  = "confirmed"
	BatchStatusArchived   = "archived"
	BatchStatusRejected   = "rejected"
)
