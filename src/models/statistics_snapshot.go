package models

import "time"

type StatisticsSnapshot struct {
	ID            int64     `json:"id"`
	SnapshotCode  string    `json:"snapshot_code"`
	SnapshotType  string    `json:"snapshot_type"`
	SnapshotDate  string    `json:"snapshot_date"`
	BatchID       int64     `json:"batch_id"`
	CommunityID   int64     `json:"community_id"`
	MetricName    string    `json:"metric_name"`
	MetricValue   float64   `json:"metric_value"`
	Dimension     string    `json:"dimension"`
	SourceCount   int       `json:"source_count"`
	SourceIDs     string    `json:"source_ids"`
	Remark        string    `json:"remark"`
	CreatedAt     time.Time `json:"created_at"`
}

const (
	SnapshotTypeDaily   = "daily"
	SnapshotTypeBatch   = "batch"
	SnapshotTypeMonthly = "monthly"
)

const (
	MetricAccuracyRate       = "accuracy_rate"
	MetricCompletionRate     = "completion_rate"
	MetricSatisfactionRate   = "satisfaction_rate"
	MetricOverIssueRate      = "over_issue_rate"
	MetricDifferenceRate     = "difference_rate"
)
