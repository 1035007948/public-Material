package repositories

import (
	"charity-material-service/src/models"
	"database/sql"
	"time"
)

type MaterialBatchRepository struct {
	db *sql.DB
}

func NewMaterialBatchRepository(db *sql.DB) *MaterialBatchRepository {
	return &MaterialBatchRepository{db: db}
}

func (r *MaterialBatchRepository) Create(batch *models.MaterialBatch) error {
	now := time.Now()
	batch.CreatedAt = now
	batch.UpdatedAt = now

	result, err := r.db.Exec(`
		INSERT INTO material_batches (
			batch_code, batch_name, status, responsible_person, batch_date,
			total_quantity, remaining_quantity, expiry_date, source,
			related_batch_id, remark, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, batch.BatchCode, batch.BatchName, batch.Status, batch.ResponsiblePerson,
		batch.BatchDate, batch.TotalQuantity, batch.RemainingQuantity, batch.ExpiryDate,
		batch.Source, batch.RelatedBatchID, batch.Remark, batch.CreatedAt, batch.UpdatedAt)

	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	batch.ID = id
	return nil
}

func (r *MaterialBatchRepository) GetByID(id int64) (*models.MaterialBatch, error) {
	batch := &models.MaterialBatch{}
	err := r.db.QueryRow(`
		SELECT id, batch_code, batch_name, status, responsible_person, batch_date,
			total_quantity, remaining_quantity, expiry_date, source,
			related_batch_id, remark, created_at, updated_at
		FROM material_batches WHERE id = ?
	`, id).Scan(&batch.ID, &batch.BatchCode, &batch.BatchName, &batch.Status,
		&batch.ResponsiblePerson, &batch.BatchDate, &batch.TotalQuantity,
		&batch.RemainingQuantity, &batch.ExpiryDate, &batch.Source,
		&batch.RelatedBatchID, &batch.Remark, &batch.CreatedAt, &batch.UpdatedAt)

	if err != nil {
		return nil, err
	}
	return batch, nil
}

func (r *MaterialBatchRepository) GetByCode(code string) (*models.MaterialBatch, error) {
	batch := &models.MaterialBatch{}
	err := r.db.QueryRow(`
		SELECT id, batch_code, batch_name, status, responsible_person, batch_date,
			total_quantity, remaining_quantity, expiry_date, source,
			related_batch_id, remark, created_at, updated_at
		FROM material_batches WHERE batch_code = ?
	`, code).Scan(&batch.ID, &batch.BatchCode, &batch.BatchName, &batch.Status,
		&batch.ResponsiblePerson, &batch.BatchDate, &batch.TotalQuantity,
		&batch.RemainingQuantity, &batch.ExpiryDate, &batch.Source,
		&batch.RelatedBatchID, &batch.Remark, &batch.CreatedAt, &batch.UpdatedAt)

	if err != nil {
		return nil, err
	}
	return batch, nil
}

func (r *MaterialBatchRepository) List(status, keyword string, page, pageSize int) ([]models.MaterialBatch, int64, error) {
	var batches []models.MaterialBatch
	var total int64

	countQuery := "SELECT COUNT(*) FROM material_batches WHERE 1=1"
	args := []interface{}{}

	if status != "" {
		countQuery += " AND status = ?"
		args = append(args, status)
	}
	if keyword != "" {
		countQuery += " AND (batch_code LIKE ? OR batch_name LIKE ?)"
		args = append(args, "%"+keyword+"%", "%"+keyword+"%")
	}

	err := r.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := `SELECT id, batch_code, batch_name, status, responsible_person, batch_date,
		total_quantity, remaining_quantity, expiry_date, source,
		related_batch_id, remark, created_at, updated_at
		FROM material_batches WHERE 1=1`

	if status != "" {
		query += " AND status = ?"
	}
	if keyword != "" {
		query += " AND (batch_code LIKE ? OR batch_name LIKE ?)"
	}

	query += " ORDER BY created_at DESC LIMIT ? OFFSET ?"
	args = append(args, pageSize, (page-1)*pageSize)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	for rows.Next() {
		batch := models.MaterialBatch{}
		err := rows.Scan(&batch.ID, &batch.BatchCode, &batch.BatchName, &batch.Status,
			&batch.ResponsiblePerson, &batch.BatchDate, &batch.TotalQuantity,
			&batch.RemainingQuantity, &batch.ExpiryDate, &batch.Source,
			&batch.RelatedBatchID, &batch.Remark, &batch.CreatedAt, &batch.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		batches = append(batches, batch)
	}

	return batches, total, nil
}

func (r *MaterialBatchRepository) Update(batch *models.MaterialBatch) error {
	batch.UpdatedAt = time.Now()
	_, err := r.db.Exec(`
		UPDATE material_batches SET
			batch_name = ?, status = ?, responsible_person = ?, batch_date = ?,
			total_quantity = ?, remaining_quantity = ?, expiry_date = ?, source = ?,
			related_batch_id = ?, remark = ?, updated_at = ?
		WHERE id = ?
	`, batch.BatchName, batch.Status, batch.ResponsiblePerson, batch.BatchDate,
		batch.TotalQuantity, batch.RemainingQuantity, batch.ExpiryDate, batch.Source,
		batch.RelatedBatchID, batch.Remark, batch.UpdatedAt, batch.ID)

	return err
}

func (r *MaterialBatchRepository) UpdateStatus(id int64, status string) error {
	_, err := r.db.Exec("UPDATE material_batches SET status = ?, updated_at = ? WHERE id = ?", status, time.Now(), id)
	return err
}

func (r *MaterialBatchRepository) Delete(id int64) error {
	_, err := r.db.Exec("DELETE FROM material_batches WHERE id = ?", id)
	return err
}

func (r *MaterialBatchRepository) GetAll() ([]models.MaterialBatch, error) {
	rows, err := r.db.Query(`
		SELECT id, batch_code, batch_name, status, responsible_person, batch_date,
			total_quantity, remaining_quantity, expiry_date, source,
			related_batch_id, remark, created_at, updated_at
		FROM material_batches ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var batches []models.MaterialBatch
	for rows.Next() {
		batch := models.MaterialBatch{}
		err := rows.Scan(&batch.ID, &batch.BatchCode, &batch.BatchName, &batch.Status,
			&batch.ResponsiblePerson, &batch.BatchDate, &batch.TotalQuantity,
			&batch.RemainingQuantity, &batch.ExpiryDate, &batch.Source,
			&batch.RelatedBatchID, &batch.Remark, &batch.CreatedAt, &batch.UpdatedAt)
		if err != nil {
			return nil, err
		}
		batches = append(batches, batch)
	}
	return batches, nil
}
