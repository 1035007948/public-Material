package models

import "time"

type ReceiptVoucher struct {
	ID                int64     `json:"id"`
	VoucherCode       string    `json:"voucher_code"`
	VoucherName       string    `json:"voucher_name"`
	Status            string    `json:"status"`
	ResponsiblePerson string    `json:"responsible_person"`
	ReceiptDate       string    `json:"receipt_date"`
	PackageID         int64     `json:"package_id"`
	OutboundRecordID  int64     `json:"outbound_record_id"`
	CommunityName     string    `json:"community_name"`
	ReceiverName      string    `json:"receiver_name"`
	ReceiverIDCard    string    `json:"receiver_id_card"`
	ReceivedQuantity  int       `json:"received_quantity"`
	ExpectedQuantity  int       `json:"expected_quantity"`
	DifferenceQuantity int      `json:"difference_quantity"`
	SignatureImage    string    `json:"signature_image"`
	IsComplete        bool      `json:"is_complete"`
	RelatedBatchID    int64     `json:"related_batch_id"`
	Remark            string    `json:"remark"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

const (
	VoucherStatusDraft      = "draft"
	VoucherStatusPending    = "pending_review"
	VoucherStatusSupplement = "pending_supplement"
	VoucherStatusConfirmed  = "confirmed"
	VoucherStatusArchived   = "archived"
	VoucherStatusRejected   = "rejected"
)
