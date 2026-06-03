package schemas

type OutboundRecordCreateRequest struct {
	RecordCode        string `json:"record_code" validate:"required"`
	RecordName        string `json:"record_name" validate:"required"`
	ResponsiblePerson string `json:"responsible_person" validate:"required"`
	OutboundDate      string `json:"outbound_date" validate:"required"`
	BatchID           int64  `json:"batch_id" validate:"required"`
	PackageID         int64  `json:"package_id"`
	CommunityID       int64  `json:"community_id"`
	Quantity          int    `json:"quantity" validate:"min=0"`
	ReceiverName      string `json:"receiver_name"`
	ReceiverPhone     string `json:"receiver_phone"`
	Destination       string `json:"destination"`
	RelatedBatchID    int64  `json:"related_batch_id"`
	Remark            string `json:"remark"`
}

type OutboundRecordUpdateRequest struct {
	RecordName        string `json:"record_name"`
	ResponsiblePerson string `json:"responsible_person"`
	OutboundDate      string `json:"outbound_date"`
	Quantity          int    `json:"quantity"`
	ReceiverName      string `json:"receiver_name"`
	ReceiverPhone     string `json:"receiver_phone"`
	Destination       string `json:"destination"`
	RelatedBatchID    int64  `json:"related_batch_id"`
	Remark            string `json:"remark"`
}

type OutboundRecordListRequest struct {
	PaginationRequest
	Status  string `query:"status"`
	BatchID int64  `query:"batch_id"`
}
