package models

import "time"

type DifferenceSheet struct {
	ID                int64     `json:"id"`
	SheetCode         string    `json:"sheet_code"`
	SheetName         string    `json:"sheet_name"`
	Status            string    `json:"status"`
	ResponsiblePerson string    `json:"responsible_person"`
	ReportDate        string    `json:"report_date"`
	VoucherID         int64     `json:"voucher_id"`
	PackageID         int64     `json:"package_id"`
	ExpectedQuantity  int       `json:"expected_quantity"`
	ActualQuantity    int       `json:"actual_quantity"`
	DifferenceQuantity int      `json:"difference_quantity"`
	DifferenceType    string    `json:"difference_type"`
	DifferenceReason  string    `json:"difference_reason"`
	Handler           string    `json:"handler"`
	HandleDeadline    string    `json:"handle_deadline"`
	HandleResult      string    `json:"handle_result"`
	RelatedBatchID    int64     `json:"related_batch_id"`
	Remark            string    `json:"remark"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

const (
	DifferenceSheetStatusDraft      = "draft"
	DifferenceSheetStatusPending    = "pending_handle"
	DifferenceSheetStatusHandling   = "handling"
	DifferenceSheetStatusResolved   = "resolved"
	DifferenceSheetStatusArchived   = "archived"
)

const (
	DifferenceTypeShortage = "shortage"
	DifferenceTypeExcess   = "excess"
	DifferenceTypeDamage   = "damage"
	DifferenceTypeWrong    = "wrong"
)
