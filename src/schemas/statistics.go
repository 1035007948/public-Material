package schemas

type StatisticsQueryRequest struct {
	StartDate   string `query:"start_date" validate:"required"`
	EndDate     string `query:"end_date" validate:"required"`
	BatchID     int64  `query:"batch_id"`
	CommunityID int64  `query:"community_id"`
	Dimension   string `query:"dimension" validate:"required,oneof=daily batch role"`
	MetricType  string `query:"metric_type" validate:"required,oneof=accuracy_rate completion_rate satisfaction_rate over_issue_rate difference_rate"`
}

type StatisticsResponse struct {
	MetricType  string              `json:"metric_type"`
	Dimension   string              `json:"dimension"`
	TotalValue  float64             `json:"total_value"`
	AvgValue    float64             `json:"avg_value"`
	Items       []StatisticsItem    `json:"items"`
	SourceCount int                 `json:"source_count"`
}

type StatisticsItem struct {
	Key         string  `json:"key"`
	Value       float64 `json:"value"`
	Count       int     `json:"count"`
	SourceIDs   []int64 `json:"source_ids,omitempty"`
}

type AccuracyStatisticsResponse struct {
	TotalSorted      int     `json:"total_sorted"`
	CorrectSorted    int     `json:"correct_sorted"`
	AccuracyRate     float64 `json:"accuracy_rate"`
	ByBatch          []StatisticsItem `json:"by_batch"`
	ByResponsible    []StatisticsItem `json:"by_responsible"`
}

type CompletionStatisticsResponse struct {
	TotalQuota        int     `json:"total_quota"`
	CompletedQuota    int     `json:"completed_quota"`
	CompletionRate    float64 `json:"completion_rate"`
	ByCommunity       []StatisticsItem `json:"by_community"`
	ByDate            []StatisticsItem `json:"by_date"`
}

type SatisfactionStatisticsResponse struct {
	TotalAllocated    int     `json:"total_allocated"`
	TotalReceived     int     `json:"total_received"`
	SatisfactionRate  float64 `json:"satisfaction_rate"`
	ByCommunity       []StatisticsItem `json:"by_community"`
	ByBatch           []StatisticsItem `json:"by_batch"`
}
