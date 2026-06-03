package models

import "time"

type OutboundRecord struct {
	ID               int64     `json:"id"`
	RecordCode       string    `json:"record_code"`
	RecordName       string    `json:"record_name"`
	Status           string    `json:"status"`
	ResponsiblePerson string   `json:"responsible_person"`
	OutboundDate     string    `json:"outbound_date"`
	BatchID          int64     `json:"batch_id"`
	PackageID        int64     `json:"package_id"`
	CommunityID      int64     `json:"community_id"`
	Quantity         int       `json:"quantity"`
	ReceiverName     string    `json:"receiver_name"`
	ReceiverPhone    string    `json:"receiver_phone"`
	Destination      string    `json:"destination"`
	RelatedBatchID   int64     `json:"related_batch_id"`
	Remark           string    `json:"remark"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

const (
	OutboundStatusDraft      = "draft"
	OutboundStatusPending    = "pending_review"
	OutboundStatusShipped    = "shipped"
	OutboundStatusDelivered  = "delivered"
	OutboundStatusArchived   = "archived"
	OutboundStatusRejected   = "rejected"
)
