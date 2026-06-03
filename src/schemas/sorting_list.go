package schemas

type SortingListCreateRequest struct {
	ListCode         string `json:"list_code" validate:"required"`
	ListName         string `json:"list_name" validate:"required"`
	ResponsiblePerson string `json:"responsible_person" validate:"required"`
	SortingDate      string `json:"sorting_date" validate:"required"`
	BatchID          int64  `json:"batch_id" validate:"required"`
	TotalPackages    int    `json:"total_packages" validate:"min=0"`
	SortedPackages   int    `json:"sorted_packages" validate:"min=0"`
	RelatedBatchID   int64  `json:"related_batch_id"`
	Remark           string `json:"remark"`
}

type SortingListUpdateRequest struct {
	ListName         string `json:"list_name"`
	ResponsiblePerson string `json:"responsible_person"`
	SortingDate      string `json:"sorting_date"`
	TotalPackages    int    `json:"total_packages"`
	SortedPackages   int    `json:"sorted_packages"`
	RelatedBatchID   int64  `json:"related_batch_id"`
	Remark           string `json:"remark"`
}

type SortingListListRequest struct {
	PaginationRequest
	Status  string `query:"status"`
	BatchID int64  `query:"batch_id"`
}

type SortingListImportRequest struct {
	ListCode         string `json:"list_code" validate:"required"`
	ListName         string `json:"list_name" validate:"required"`
	ResponsiblePerson string `json:"responsible_person" validate:"required"`
	SortingDate      string `json:"sorting_date" validate:"required"`
	BatchID          int64  `json:"batch_id" validate:"required"`
	TotalPackages    int    `json:"total_packages"`
	Items            []SortingListImportItem `json:"items"`
}

type SortingListImportItem struct {
	PackageCode string `json:"package_code"`
	Quantity    int    `json:"quantity"`
}

type SortingListPreCheckRequest struct {
	ListCode    string `json:"list_code" validate:"required"`
	BatchID     int64  `json:"batch_id" validate:"required"`
	TotalCount  int    `json:"total_count"`
}

type SortingListPreCheckResponse struct {
	IsValid        bool     `json:"is_valid"`
	Errors         []string `json:"errors"`
	Warnings       []string `json:"warnings"`
	MissingFields  []string `json:"missing_fields"`
	CanSaveAsDraft bool     `json:"can_save_as_draft"`
}
