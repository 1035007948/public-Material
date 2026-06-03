package repositories

import (
	"charity-material-service/src/models"
	"database/sql"
	"time"
)

type CommunityQuotaRepository struct {
	db *sql.DB
}

func NewCommunityQuotaRepository(db *sql.DB) *CommunityQuotaRepository {
	return &CommunityQuotaRepository{db: db}
}

func (r *CommunityQuotaRepository) Create(quota *models.CommunityQuota) error {
	now := time.Now()
	quota.CreatedAt = now
	quota.UpdatedAt = now

	result, err := r.db.Exec(`
		INSERT INTO community_quotas (
			quota_code, quota_name, status, responsible_person, community_name,
			community_level, batch_id, allocated_quantity, received_quantity,
			demand_level, historical_difference, suggested_quantity, is_over_issued,
			related_batch_id, remark, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, quota.QuotaCode, quota.QuotaName, quota.Status, quota.ResponsiblePerson,
		quota.CommunityName, quota.CommunityLevel, quota.BatchID,
		quota.AllocatedQuantity, quota.ReceivedQuantity, quota.DemandLevel,
		quota.HistoricalDifference, quota.SuggestedQuantity, quota.IsOverIssued,
		quota.RelatedBatchID, quota.Remark, quota.CreatedAt, quota.UpdatedAt)

	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	quota.ID = id
	return nil
}

func (r *CommunityQuotaRepository) GetByID(id int64) (*models.CommunityQuota, error) {
	quota := &models.CommunityQuota{}
	err := r.db.QueryRow(`
		SELECT id, quota_code, quota_name, status, responsible_person, community_name,
			community_level, batch_id, allocated_quantity, received_quantity,
			demand_level, historical_difference, suggested_quantity, is_over_issued,
			related_batch_id, remark, created_at, updated_at
		FROM community_quotas WHERE id = ?
	`, id).Scan(&quota.ID, &quota.QuotaCode, &quota.QuotaName, &quota.Status,
		&quota.ResponsiblePerson, &quota.CommunityName, &quota.CommunityLevel,
		&quota.BatchID, &quota.AllocatedQuantity, &quota.ReceivedQuantity,
		&quota.DemandLevel, &quota.HistoricalDifference, &quota.SuggestedQuantity,
		&quota.IsOverIssued, &quota.RelatedBatchID, &quota.Remark,
		&quota.CreatedAt, &quota.UpdatedAt)

	if err != nil {
		return nil, err
	}
	return quota, nil
}

func (r *CommunityQuotaRepository) List(status, communityLevel string, batchID int64, page, pageSize int) ([]models.CommunityQuota, int64, error) {
	var quotas []models.CommunityQuota
	var total int64

	countQuery := "SELECT COUNT(*) FROM community_quotas WHERE 1=1"
	args := []interface{}{}

	if status != "" {
		countQuery += " AND status = ?"
		args = append(args, status)
	}
	if batchID > 0 {
		countQuery += " AND batch_id = ?"
		args = append(args, batchID)
	}
	if communityLevel != "" {
		countQuery += " AND community_level = ?"
		args = append(args, communityLevel)
	}

	err := r.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := `SELECT id, quota_code, quota_name, status, responsible_person, community_name,
		community_level, batch_id, allocated_quantity, received_quantity,
		demand_level, historical_difference, suggested_quantity, is_over_issued,
		related_batch_id, remark, created_at, updated_at
		FROM community_quotas WHERE 1=1`

	if status != "" {
		query += " AND status = ?"
	}
	if batchID > 0 {
		query += " AND batch_id = ?"
	}
	if communityLevel != "" {
		query += " AND community_level = ?"
	}

	query += " ORDER BY created_at DESC LIMIT ? OFFSET ?"
	args = append(args, pageSize, (page-1)*pageSize)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	for rows.Next() {
		quota := models.CommunityQuota{}
		err := rows.Scan(&quota.ID, &quota.QuotaCode, &quota.QuotaName, &quota.Status,
			&quota.ResponsiblePerson, &quota.CommunityName, &quota.CommunityLevel,
			&quota.BatchID, &quota.AllocatedQuantity, &quota.ReceivedQuantity,
			&quota.DemandLevel, &quota.HistoricalDifference, &quota.SuggestedQuantity,
			&quota.IsOverIssued, &quota.RelatedBatchID, &quota.Remark,
			&quota.CreatedAt, &quota.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		quotas = append(quotas, quota)
	}

	return quotas, total, nil
}

func (r *CommunityQuotaRepository) Update(quota *models.CommunityQuota) error {
	quota.UpdatedAt = time.Now()
	_, err := r.db.Exec(`
		UPDATE community_quotas SET
			quota_name = ?, status = ?, responsible_person = ?, community_name = ?,
			community_level = ?, batch_id = ?, allocated_quantity = ?, received_quantity = ?,
			demand_level = ?, historical_difference = ?, suggested_quantity = ?,
			is_over_issued = ?, related_batch_id = ?, remark = ?, updated_at = ?
		WHERE id = ?
	`, quota.QuotaName, quota.Status, quota.ResponsiblePerson, quota.CommunityName,
		quota.CommunityLevel, quota.BatchID, quota.AllocatedQuantity, quota.ReceivedQuantity,
		quota.DemandLevel, quota.HistoricalDifference, quota.SuggestedQuantity,
		quota.IsOverIssued, quota.RelatedBatchID, quota.Remark, quota.UpdatedAt, quota.ID)

	return err
}

func (r *CommunityQuotaRepository) UpdateStatus(id int64, status string) error {
	_, err := r.db.Exec("UPDATE community_quotas SET status = ?, updated_at = ? WHERE id = ?", status, time.Now(), id)
	return err
}

func (r *CommunityQuotaRepository) Delete(id int64) error {
	_, err := r.db.Exec("DELETE FROM community_quotas WHERE id = ?", id)
	return err
}

func (r *CommunityQuotaRepository) GetAll() ([]models.CommunityQuota, error) {
	rows, err := r.db.Query(`
		SELECT id, quota_code, quota_name, status, responsible_person, community_name,
			community_level, batch_id, allocated_quantity, received_quantity,
			demand_level, historical_difference, suggested_quantity, is_over_issued,
			related_batch_id, remark, created_at, updated_at
		FROM community_quotas ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var quotas []models.CommunityQuota
	for rows.Next() {
		quota := models.CommunityQuota{}
		err := rows.Scan(&quota.ID, &quota.QuotaCode, &quota.QuotaName, &quota.Status,
			&quota.ResponsiblePerson, &quota.CommunityName, &quota.CommunityLevel,
			&quota.BatchID, &quota.AllocatedQuantity, &quota.ReceivedQuantity,
			&quota.DemandLevel, &quota.HistoricalDifference, &quota.SuggestedQuantity,
			&quota.IsOverIssued, &quota.RelatedBatchID, &quota.Remark,
			&quota.CreatedAt, &quota.UpdatedAt)
		if err != nil {
			return nil, err
		}
		quotas = append(quotas, quota)
	}
	return quotas, nil
}

func (r *CommunityQuotaRepository) SumAllocatedQuantityByBatch(batchID int64) (int, error) {
	var sum int
	err := r.db.QueryRow("SELECT COALESCE(SUM(allocated_quantity), 0) FROM community_quotas WHERE batch_id = ?", batchID).Scan(&sum)
	return sum, err
}
