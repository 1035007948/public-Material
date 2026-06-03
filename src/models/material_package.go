package models

import "time"

type MaterialPackage struct {
	ID               int64     `json:"id"`
	PackageCode      string    `json:"package_code"`
	PackageName      string    `json:"package_name"`
	Status           string    `json:"status"`
	ResponsiblePerson string   `json:"responsible_person"`
	PackDate         string    `json:"pack_date"`
	BatchID          int64     `json:"batch_id"`
	SortingListID    int64     `json:"sorting_list_id"`
	CommunityID      int64     `json:"community_id"`
	Quantity         int       `json:"quantity"`
	PackageType      string    `json:"package_type"`
	Weight           float64   `json:"weight"`
	IsMixedBatch     bool      `json:"is_mixed_batch"`
	RelatedBatchID   int64     `json:"related_batch_id"`
	Remark           string    `json:"remark"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

const (
	PackageStatusDraft      = "draft"
	PackageStatusPending    = "pending_review"
	PackageStatusPacked     = "packed"
	PackageStatusShipped    = "shipped"
	PackageStatusReceived   = "received"
	PackageStatusArchived   = "archived"
	PackageStatusRejected   = "rejected"
)
