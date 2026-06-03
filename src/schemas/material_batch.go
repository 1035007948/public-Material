package schemas

type MaterialBatchCreateRequest struct {
	BatchCode         string `json:"batch_code" validate:"required"`
	BatchName         string `json:"batch_name" validate:"required"`
	ResponsiblePerson string `json:"responsible_person" validate:"required"`
	BatchDate         string `json:"batch_date" validate:"required"`
	TotalQuantity     int    `json:"total_quantity" validate:"min=0"`
	RemainingQuantity int    `json:"remaining_quantity" validate:"min=0"`
	ExpiryDate        string `json:"expiry_date"`
	Source            string `json:"source"`
	RelatedBatchID    int64  `json:"related_batch_id"`
	Remark            string `json:"remark"`
}

type MaterialBatchUpdateRequest struct {
	BatchName         string `json:"batch_name"`
	ResponsiblePerson string `json:"responsible_person"`
	BatchDate         string `json:"batch_date"`
	TotalQuantity     int    `json:"total_quantity"`
	RemainingQuantity int    `json:"remaining_quantity"`
	ExpiryDate        string `json:"expiry_date"`
	Source            string `json:"source"`
	RelatedBatchID    int64  `json:"related_batch_id"`
	Remark            string `json:"remark"`
}

type MaterialBatchListRequest struct {
	PaginationRequest
	Status  string `query:"status"`
	Keyword string `query:"keyword"`
}

type StatusTransitionRequest struct {
	ToStatus string `json:"to_status" validate:"required"`
	Reason   string `json:"reason"`
	Operator string `json:"operator" validate:"required"`
}
