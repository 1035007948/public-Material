package schemas

type CommunityQuotaCreateRequest struct {
	QuotaCode          string  `json:"quota_code" validate:"required"`
	QuotaName          string  `json:"quota_name" validate:"required"`
	ResponsiblePerson  string  `json:"responsible_person" validate:"required"`
	CommunityName      string  `json:"community_name" validate:"required"`
	CommunityLevel     string  `json:"community_level" validate:"required,oneof=A B C"`
	BatchID            int64   `json:"batch_id" validate:"required"`
	AllocatedQuantity  int     `json:"allocated_quantity" validate:"min=0"`
	ReceivedQuantity   int     `json:"received_quantity" validate:"min=0"`
	DemandLevel        int     `json:"demand_level" validate:"min=1,max=5"`
	HistoricalDifference float64 `json:"historical_difference"`
	RelatedBatchID     int64   `json:"related_batch_id"`
	Remark             string  `json:"remark"`
}

type CommunityQuotaUpdateRequest struct {
	QuotaName          string  `json:"quota_name"`
	ResponsiblePerson  string  `json:"responsible_person"`
	CommunityName      string  `json:"community_name"`
	CommunityLevel     string  `json:"community_level"`
	AllocatedQuantity  int     `json:"allocated_quantity"`
	ReceivedQuantity   int     `json:"received_quantity"`
	DemandLevel        int     `json:"demand_level"`
	HistoricalDifference float64 `json:"historical_difference"`
	RelatedBatchID     int64   `json:"related_batch_id"`
	Remark             string  `json:"remark"`
}

type CommunityQuotaListRequest struct {
	PaginationRequest
	Status      string `query:"status"`
	BatchID     int64  `query:"batch_id"`
	CommunityLevel string `query:"community_level"`
}

type QuotaSuggestionRequest struct {
	CommunityID         int64   `json:"community_id" validate:"required"`
	BatchID             int64   `json:"batch_id" validate:"required"`
	DemandLevel         int     `json:"demand_level" validate:"min=1,max=5"`
	AvailableStock      int     `json:"available_stock" validate:"min=0"`
	HistoricalDifference float64 `json:"historical_difference"`
	ExpiryDays          int     `json:"expiry_days"`
}

type QuotaSuggestionResponse struct {
	SuggestedQuantity int      `json:"suggested_quantity"`
	Reasons           []string `json:"reasons"`
	Adjustments       []string `json:"adjustments"`
	IsOverIssue       bool     `json:"is_over_issue"`
	OverIssueAmount   int      `json:"over_issue_amount"`
}

type QuotaOverIssueCheckRequest struct {
	QuotaID           int64 `json:"quota_id" validate:"required"`
	RequestedQuantity int   `json:"requested_quantity" validate:"min=1"`
}

type QuotaOverIssueCheckResponse struct {
	IsOverIssue     bool    `json:"is_over_issue"`
	CurrentAllocated int    `json:"current_allocated"`
	RequestedQuantity int   `json:"requested_quantity"`
	Threshold       float64 `json:"threshold"`
	OverIssueAmount int     `json:"over_issue_amount"`
	ShouldQueue     bool    `json:"should_queue"`
}
