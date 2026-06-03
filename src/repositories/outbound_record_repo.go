package repositories

import (
	"charity-material-service/src/models"
	"database/sql"
	"time"
)

type OutboundRecordRepository struct {
	db *sql.DB
}

func NewOutboundRecordRepository(db *sql.DB) *OutboundRecordRepository {
	return &OutboundRecordRepository{db: db}
}

func (r *OutboundRecordRepository) Create(record *models.OutboundRecord) error {
	now := time.Now()
	record.CreatedAt = now
	record.UpdatedAt = now

	result, err := r.db.Exec(`
		INSERT INTO outbound_records (
			record_code, record_name, status, responsible_person, outbound_date,
			batch_id, package_id, community_id, quantity, receiver_name,
			receiver_phone, destination, related_batch_id, remark, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, record.RecordCode, record.RecordName, record.Status, record.ResponsiblePerson,
		record.OutboundDate, record.BatchID, record.PackageID, record.CommunityID,
		record.Quantity, record.ReceiverName, record.ReceiverPhone, record.Destination,
		record.RelatedBatchID, record.Remark, record.CreatedAt, record.UpdatedAt)

	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	record.ID = id
	return nil
}

func (r *OutboundRecordRepository) GetByID(id int64) (*models.OutboundRecord, error) {
	record := &models.OutboundRecord{}
	err := r.db.QueryRow(`
		SELECT id, record_code, record_name, status, responsible_person, outbound_date,
			batch_id, package_id, community_id, quantity, receiver_name,
			receiver_phone, destination, related_batch_id, remark, created_at, updated_at
		FROM outbound_records WHERE id = ?
	`, id).Scan(&record.ID, &record.RecordCode, &record.RecordName, &record.Status,
		&record.ResponsiblePerson, &record.OutboundDate, &record.BatchID,
		&record.PackageID, &record.CommunityID, &record.Quantity, &record.ReceiverName,
		&record.ReceiverPhone, &record.Destination, &record.RelatedBatchID,
		&record.Remark, &record.CreatedAt, &record.UpdatedAt)

	if err != nil {
		return nil, err
	}
	return record, nil
}

func (r *OutboundRecordRepository) List(status string, batchID int64, page, pageSize int) ([]models.OutboundRecord, int64, error) {
	var records []models.OutboundRecord
	var total int64

	countQuery := "SELECT COUNT(*) FROM outbound_records WHERE 1=1"
	args := []interface{}{}

	if status != "" {
		countQuery += " AND status = ?"
		args = append(args, status)
	}
	if batchID > 0 {
		countQuery += " AND batch_id = ?"
		args = append(args, batchID)
	}

	err := r.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := `SELECT id, record_code, record_name, status, responsible_person, outbound_date,
		batch_id, package_id, community_id, quantity, receiver_name,
		receiver_phone, destination, related_batch_id, remark, created_at, updated_at
		FROM outbound_records WHERE 1=1`

	if status != "" {
		query += " AND status = ?"
	}
	if batchID > 0 {
		query += " AND batch_id = ?"
	}

	query += " ORDER BY created_at DESC LIMIT ? OFFSET ?"
	args = append(args, pageSize, (page-1)*pageSize)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	for rows.Next() {
		record := models.OutboundRecord{}
		err := rows.Scan(&record.ID, &record.RecordCode, &record.RecordName, &record.Status,
			&record.ResponsiblePerson, &record.OutboundDate, &record.BatchID,
			&record.PackageID, &record.CommunityID, &record.Quantity, &record.ReceiverName,
			&record.ReceiverPhone, &record.Destination, &record.RelatedBatchID,
			&record.Remark, &record.CreatedAt, &record.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		records = append(records, record)
	}

	return records, total, nil
}

func (r *OutboundRecordRepository) Update(record *models.OutboundRecord) error {
	record.UpdatedAt = time.Now()
	_, err := r.db.Exec(`
		UPDATE outbound_records SET
			record_name = ?, status = ?, responsible_person = ?, outbound_date = ?,
			batch_id = ?, package_id = ?, community_id = ?, quantity = ?,
			receiver_name = ?, receiver_phone = ?, destination = ?,
			related_batch_id = ?, remark = ?, updated_at = ?
		WHERE id = ?
	`, record.RecordName, record.Status, record.ResponsiblePerson, record.OutboundDate,
		record.BatchID, record.PackageID, record.CommunityID, record.Quantity,
		record.ReceiverName, record.ReceiverPhone, record.Destination,
		record.RelatedBatchID, record.Remark, record.UpdatedAt, record.ID)

	return err
}

func (r *OutboundRecordRepository) UpdateStatus(id int64, status string) error {
	_, err := r.db.Exec("UPDATE outbound_records SET status = ?, updated_at = ? WHERE id = ?", status, time.Now(), id)
	return err
}

func (r *OutboundRecordRepository) Delete(id int64) error {
	_, err := r.db.Exec("DELETE FROM outbound_records WHERE id = ?", id)
	return err
}

func (r *OutboundRecordRepository) GetAll() ([]models.OutboundRecord, error) {
	rows, err := r.db.Query(`
		SELECT id, record_code, record_name, status, responsible_person, outbound_date,
			batch_id, package_id, community_id, quantity, receiver_name,
			receiver_phone, destination, related_batch_id, remark, created_at, updated_at
		FROM outbound_records ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []models.OutboundRecord
	for rows.Next() {
		record := models.OutboundRecord{}
		err := rows.Scan(&record.ID, &record.RecordCode, &record.RecordName, &record.Status,
			&record.ResponsiblePerson, &record.OutboundDate, &record.BatchID,
			&record.PackageID, &record.CommunityID, &record.Quantity, &record.ReceiverName,
			&record.ReceiverPhone, &record.Destination, &record.RelatedBatchID,
			&record.Remark, &record.CreatedAt, &record.UpdatedAt)
		if err != nil {
			return nil, err
		}
		records = append(records, record)
	}
	return records, nil
}
