package models

import "time"

type SortingList struct {
	ID               int64     `json:"id"`
	ListCode         string    `json:"list_code"`
	ListName         string    `json:"list_name"`
	Status           string    `json:"status"`
	ResponsiblePerson string   `json:"responsible_person"`
	SortingDate      string    `json:"sorting_date"`
	BatchID          int64     `json:"batch_id"`
	TotalPackages    int       `json:"total_packages"`
	SortedPackages   int       `json:"sorted_packages"`
	AccuracyRate     float64   `json:"accuracy_rate"`
	RelatedBatchID   int64     `json:"related_batch_id"`
	Remark           string    `json:"remark"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

const (
	SortingListStatusDraft      = "draft"
	SortingListStatusPending    = "pending_review"
	SortingListStatusSupplement = "pending_supplement"
	SortingListStatusConfirmed  = "confirmed"
	SortingListStatusArchived   = "archived"
	SortingListStatusRejected   = "rejected"
)
