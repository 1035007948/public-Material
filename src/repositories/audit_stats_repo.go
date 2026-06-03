package repositories

import (
	"charity-material-service/src/models"
	"database/sql"
	"time"
)

type AuditLogRepository struct {
	db *sql.DB
}

func NewAuditLogRepository(db *sql.DB) *AuditLogRepository {
	return &AuditLogRepository{db: db}
}

func (r *AuditLogRepository) Create(log *models.AuditLog) error {
	log.CreatedAt = time.Now()

	result, err := r.db.Exec(`
		INSERT INTO audit_logs (
			log_code, action_type, entity_type, entity_id, entity_code,
			operator, operate_time, old_value, new_value, ip_address, user_agent, remark, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, log.LogCode, log.ActionType, log.EntityType, log.EntityID, log.EntityCode,
		log.Operator, log.OperateTime, log.OldValue, log.NewValue,
		log.IPAddress, log.UserAgent, log.Remark, log.CreatedAt)

	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	log.ID = id
	return nil
}

func (r *AuditLogRepository) List(actionType, entityType string, entityID int64, operator, startDate, endDate string, page, pageSize int) ([]models.AuditLog, int64, error) {
	var logs []models.AuditLog
	var total int64

	countQuery := "SELECT COUNT(*) FROM audit_logs WHERE 1=1"
	args := []interface{}{}

	if actionType != "" {
		countQuery += " AND action_type = ?"
		args = append(args, actionType)
	}
	if entityType != "" {
		countQuery += " AND entity_type = ?"
		args = append(args, entityType)
	}
	if entityID > 0 {
		countQuery += " AND entity_id = ?"
		args = append(args, entityID)
	}
	if operator != "" {
		countQuery += " AND operator = ?"
		args = append(args, operator)
	}
	if startDate != "" {
		countQuery += " AND operate_time >= ?"
		args = append(args, startDate)
	}
	if endDate != "" {
		countQuery += " AND operate_time <= ?"
		args = append(args, endDate)
	}

	err := r.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := `SELECT id, log_code, action_type, entity_type, entity_id, entity_code,
		operator, operate_time, old_value, new_value, ip_address, user_agent, remark, created_at
		FROM audit_logs WHERE 1=1`

	if actionType != "" {
		query += " AND action_type = ?"
	}
	if entityType != "" {
		query += " AND entity_type = ?"
	}
	if entityID > 0 {
		query += " AND entity_id = ?"
	}
	if operator != "" {
		query += " AND operator = ?"
	}
	if startDate != "" {
		query += " AND operate_time >= ?"
	}
	if endDate != "" {
		query += " AND operate_time <= ?"
	}

	query += " ORDER BY created_at DESC LIMIT ? OFFSET ?"
	args = append(args, pageSize, (page-1)*pageSize)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	for rows.Next() {
		log := models.AuditLog{}
		err := rows.Scan(&log.ID, &log.LogCode, &log.ActionType, &log.EntityType,
			&log.EntityID, &log.EntityCode, &log.Operator, &log.OperateTime,
			&log.OldValue, &log.NewValue, &log.IPAddress, &log.UserAgent,
			&log.Remark, &log.CreatedAt)
		if err != nil {
			return nil, 0, err
		}
		logs = append(logs, log)
	}

	return logs, total, nil
}

func (r *AuditLogRepository) GetAll() ([]models.AuditLog, error) {
	rows, err := r.db.Query(`
		SELECT id, log_code, action_type, entity_type, entity_id, entity_code,
			operator, operate_time, old_value, new_value, ip_address, user_agent, remark, created_at
		FROM audit_logs ORDER BY created_at DESC LIMIT 1000
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []models.AuditLog
	for rows.Next() {
		log := models.AuditLog{}
		err := rows.Scan(&log.ID, &log.LogCode, &log.ActionType, &log.EntityType,
			&log.EntityID, &log.EntityCode, &log.Operator, &log.OperateTime,
			&log.OldValue, &log.NewValue, &log.IPAddress, &log.UserAgent,
			&log.Remark, &log.CreatedAt)
		if err != nil {
			return nil, err
		}
		logs = append(logs, log)
	}
	return logs, nil
}

type StatisticsSnapshotRepository struct {
	db *sql.DB
}

func NewStatisticsSnapshotRepository(db *sql.DB) *StatisticsSnapshotRepository {
	return &StatisticsSnapshotRepository{db: db}
}

func (r *StatisticsSnapshotRepository) Create(snapshot *models.StatisticsSnapshot) error {
	snapshot.CreatedAt = time.Now()

	result, err := r.db.Exec(`
		INSERT INTO statistics_snapshots (
			snapshot_code, snapshot_type, snapshot_date, batch_id, community_id,
			metric_name, metric_value, dimension, source_count, source_ids, remark, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, snapshot.SnapshotCode, snapshot.SnapshotType, snapshot.SnapshotDate,
		snapshot.BatchID, snapshot.CommunityID, snapshot.MetricName, snapshot.MetricValue,
		snapshot.Dimension, snapshot.SourceCount, snapshot.SourceIDs, snapshot.Remark, snapshot.CreatedAt)

	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	snapshot.ID = id
	return nil
}

func (r *StatisticsSnapshotRepository) GetByTypeAndDate(snapshotType, snapshotDate, metricName string) ([]models.StatisticsSnapshot, error) {
	rows, err := r.db.Query(`
		SELECT id, snapshot_code, snapshot_type, snapshot_date, batch_id, community_id,
			metric_name, metric_value, dimension, source_count, source_ids, remark, created_at
		FROM statistics_snapshots
		WHERE snapshot_type = ? AND snapshot_date = ? AND metric_name = ?
		ORDER BY created_at DESC
	`, snapshotType, snapshotDate, metricName)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var snapshots []models.StatisticsSnapshot
	for rows.Next() {
		s := models.StatisticsSnapshot{}
		err := rows.Scan(&s.ID, &s.SnapshotCode, &s.SnapshotType, &s.SnapshotDate,
			&s.BatchID, &s.CommunityID, &s.MetricName, &s.MetricValue,
			&s.Dimension, &s.SourceCount, &s.SourceIDs, &s.Remark, &s.CreatedAt)
		if err != nil {
			return nil, err
		}
		snapshots = append(snapshots, s)
	}
	return snapshots, nil
}
