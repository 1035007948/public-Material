package schemas

type GenerateQuotaRequest struct {
	BatchID       int64 `json:"batch_id" validate:"required"`
	AutoAllocate  bool  `json:"auto_allocate"`
	CheckOverIssue bool  `json:"check_over_issue"`
}

type GenerateQuotaResponse struct {
	TotalQuotas      int                `json:"total_quotas"`
	GeneratedQuotas  []GeneratedQuota   `json:"generated_quotas"`
	OverIssueEvents  []OverIssueEvent   `json:"over_issue_events"`
	ValidationErrors []string           `json:"validation_errors"`
}

type GeneratedQuota struct {
	CommunityName     string `json:"community_name"`
	CommunityLevel    string `json:"community_level"`
	SuggestedQuantity int    `json:"suggested_quantity"`
	AllocatedQuantity int    `json:"allocated_quantity"`
	IsOverIssue       bool   `json:"is_over_issue"`
}

type OverIssueEvent struct {
	CommunityName string  `json:"community_name"`
	Requested     int     `json:"requested"`
	Threshold     float64 `json:"threshold"`
	OverAmount    int     `json:"over_amount"`
}

type ArchivePackageRequest struct {
	PackageID  int64  `json:"package_id" validate:"required"`
	Operator   string `json:"operator" validate:"required"`
	SnapshotReason string `json:"snapshot_reason"`
}

type ArchivePackageResponse struct {
	PackageCode   string `json:"package_code"`
	SnapshotCode  string `json:"snapshot_code"`
	ArchivedAt    string `json:"archived_at"`
	OriginalData  string `json:"original_data"`
}

type BatchImportRequest struct {
	EntityType string                   `json:"entity_type" validate:"required"`
	Items      []map[string]interface{} `json:"items" validate:"required,min=1"`
	DryRun     bool                     `json:"dry_run"`
}

type BatchImportResponse struct {
	TotalCount    int                  `json:"total_count"`
	SuccessCount  int                  `json:"success_count"`
	FailCount     int                  `json:"fail_count"`
	Errors        []BatchImportError   `json:"errors"`
	Warnings      []string             `json:"warnings"`
}

type BatchImportError struct {
	RowIndex int    `json:"row_index"`
	Field    string `json:"field"`
	Message  string `json:"message"`
}
