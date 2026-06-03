package schemas

type MaterialPackageCreateRequest struct {
	PackageCode      string  `json:"package_code" validate:"required"`
	PackageName      string  `json:"package_name" validate:"required"`
	ResponsiblePerson string  `json:"responsible_person" validate:"required"`
	PackDate         string  `json:"pack_date" validate:"required"`
	BatchID          int64   `json:"batch_id" validate:"required"`
	SortingListID    int64   `json:"sorting_list_id"`
	CommunityID      int64   `json:"community_id"`
	Quantity         int     `json:"quantity" validate:"min=0"`
	PackageType      string  `json:"package_type"`
	Weight           float64 `json:"weight"`
	IsMixedBatch     bool    `json:"is_mixed_batch"`
	RelatedBatchID   int64   `json:"related_batch_id"`
	Remark           string  `json:"remark"`
}

type MaterialPackageUpdateRequest struct {
	PackageName      string  `json:"package_name"`
	ResponsiblePerson string  `json:"responsible_person"`
	PackDate         string  `json:"pack_date"`
	Quantity         int     `json:"quantity"`
	PackageType      string  `json:"package_type"`
	Weight           float64 `json:"weight"`
	IsMixedBatch     bool    `json:"is_mixed_batch"`
	RelatedBatchID   int64   `json:"related_batch_id"`
	Remark           string  `json:"remark"`
}

type MaterialPackageListRequest struct {
	PaginationRequest
	Status       string `query:"status"`
	BatchID      int64  `query:"batch_id"`
	SortingListID int64 `query:"sorting_list_id"`
	CommunityID  int64  `query:"community_id"`
}

type PackageCalculationRequest struct {
	BatchID       int64 `json:"batch_id" validate:"required"`
	SortingListID int64 `json:"sorting_list_id"`
	CommunityID   int64 `json:"community_id"`
	TargetQuantity int   `json:"target_quantity" validate:"min=1"`
}

type PackageCalculationResponse struct {
	TotalPackages   int     `json:"total_packages"`
	TotalQuantity   int     `json:"total_quantity"`
	TotalWeight     float64 `json:"total_weight"`
	AvgPackageSize  float64 `json:"avg_package_size"`
	MixedBatchCount int     `json:"mixed_batch_count"`
}
