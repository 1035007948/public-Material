package schemas

type ReceiptVoucherCreateRequest struct {
	VoucherCode        string `json:"voucher_code" validate:"required"`
	VoucherName        string `json:"voucher_name" validate:"required"`
	ResponsiblePerson  string `json:"responsible_person" validate:"required"`
	ReceiptDate        string `json:"receipt_date" validate:"required"`
	PackageID          int64  `json:"package_id" validate:"required"`
	OutboundRecordID   int64  `json:"outbound_record_id"`
	CommunityName      string `json:"community_name" validate:"required"`
	ReceiverName       string `json:"receiver_name" validate:"required"`
	ReceiverIDCard     string `json:"receiver_id_card"`
	ReceivedQuantity   int    `json:"received_quantity" validate:"min=0"`
	ExpectedQuantity   int    `json:"expected_quantity" validate:"min=0"`
	SignatureImage     string `json:"signature_image"`
	RelatedBatchID     int64  `json:"related_batch_id"`
	Remark             string `json:"remark"`
}

type ReceiptVoucherUpdateRequest struct {
	VoucherName       string `json:"voucher_name"`
	ResponsiblePerson string `json:"responsible_person"`
	ReceiptDate       string `json:"receipt_date"`
	ReceiverName      string `json:"receiver_name"`
	ReceiverIDCard    string `json:"receiver_id_card"`
	ReceivedQuantity  int    `json:"received_quantity"`
	ExpectedQuantity  int    `json:"expected_quantity"`
	SignatureImage    string `json:"signature_image"`
	RelatedBatchID    int64  `json:"related_batch_id"`
	Remark            string `json:"remark"`
}

type ReceiptVoucherListRequest struct {
	PaginationRequest
	Status      string `query:"status"`
	PackageID   int64  `query:"package_id"`
	CommunityName string `query:"community_name"`
}
