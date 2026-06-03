package schemas

type DifferenceSheetCreateRequest struct {
	SheetCode          string `json:"sheet_code" validate:"required"`
	SheetName          string `json:"sheet_name" validate:"required"`
	ResponsiblePerson  string `json:"responsible_person" validate:"required"`
	ReportDate         string `json:"report_date" validate:"required"`
	VoucherID          int64  `json:"voucher_id" validate:"required"`
	PackageID          int64  `json:"package_id"`
	ExpectedQuantity   int    `json:"expected_quantity" validate:"min=0"`
	ActualQuantity     int    `json:"actual_quantity" validate:"min=0"`
	DifferenceType     string `json:"difference_type" validate:"required,oneof=shortage excess damage wrong"`
	DifferenceReason   string `json:"difference_reason"`
	Handler            string `json:"handler"`
	HandleDeadline     string `json:"handle_deadline"`
	RelatedBatchID     int64  `json:"related_batch_id"`
	Remark             string `json:"remark"`
}

type DifferenceSheetUpdateRequest struct {
	SheetName         string `json:"sheet_name"`
	ResponsiblePerson string `json:"responsible_person"`
	ReportDate        string `json:"report_date"`
	ExpectedQuantity  int    `json:"expected_quantity"`
	ActualQuantity    int    `json:"actual_quantity"`
	DifferenceType    string `json:"difference_type"`
	DifferenceReason  string `json:"difference_reason"`
	Handler           string `json:"handler"`
	HandleDeadline    string `json:"handle_deadline"`
	HandleResult      string `json:"handle_result"`
	RelatedBatchID    int64  `json:"related_batch_id"`
	Remark            string `json:"remark"`
}

type DifferenceSheetListRequest struct {
	PaginationRequest
	Status        string `query:"status"`
	VoucherID     int64  `query:"voucher_id"`
	DifferenceType string `query:"difference_type"`
}

type DifferenceSheetHandleRequest struct {
	HandleResult string `json:"handle_result" validate:"required"`
	Handler      string `json:"handler" validate:"required"`
}
